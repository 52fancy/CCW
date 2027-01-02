package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// runGit 执行 git 命令（不经 shell），返回 stdout / stderr。
func runGit(cwd string, args ...string) (string, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	full := append([]string{"-C", cwd, "-c", "core.quotepath=false"}, args...)
	cmd := exec.CommandContext(ctx, "git", full...)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	return out.String(), errb.String(), err
}

func fail(stdout, stderr string, err error) error {
	msg := strings.TrimSpace(stderr)
	if msg == "" {
		msg = strings.TrimSpace(stdout)
	}
	if msg == "" && err != nil {
		msg = err.Error()
	}
	return errors.New(msg)
}

// Available 报告 git / gh / glab 是否可用。
func gitAvailable(cwd string) map[string]any {
	res := map[string]any{"git": false, "gh": false, "glab": false, "isRepo": false, "root": ""}
	if _, err := exec.LookPath("git"); err == nil {
		res["git"] = true
	}
	if _, err := exec.LookPath("gh"); err == nil {
		res["gh"] = true
	}
	if _, err := exec.LookPath("glab"); err == nil {
		res["glab"] = true
	}
	if out, _, err := runGit(cwd, "rev-parse", "--show-toplevel"); err == nil {
		res["isRepo"] = true
		res["root"] = strings.TrimSpace(out)
	}
	return res
}

// FileStatus 是一个改动文件。
type FileStatus struct {
	Path   string   `json:"path"`
	Orig   string   `json:"orig,omitempty"`
	X      string   `json:"x"`
	Y      string   `json:"y"`
	Groups []string `json:"groups"` // conflict | staged | changes
}

// StatusResult 是工作区状态。
type StatusResult struct {
	IsRepo   bool         `json:"isRepo"`
	Root     string       `json:"root"`
	Branch   string       `json:"branch"`
	Detached bool         `json:"detached"`
	Upstream string       `json:"upstream"`
	Ahead    int          `json:"ahead"`
	Behind   int          `json:"behind"`
	Files    []FileStatus `json:"files"`
}

func parseBranchHeader(h string) (branch, upstream string, ahead, behind int, detached bool) {
	// 例：## main...origin/main [ahead 1, behind 2] / ## HEAD (no branch) / ## main
	rest := strings.TrimPrefix(h, "## ")
	if strings.HasPrefix(rest, "HEAD (no branch)") {
		return "HEAD", "", 0, 0, true
	}
	if i := strings.Index(rest, "..."); i >= 0 {
		branch = rest[:i]
		rest = rest[i+3:]
		if j := strings.Index(rest, " ["); j >= 0 {
			upstream = rest[:j]
			meta := strings.TrimSuffix(rest[j+2:], "]")
			for _, part := range strings.Split(meta, ",") {
				part = strings.TrimSpace(part)
				if strings.HasPrefix(part, "ahead ") {
					ahead, _ = strconv.Atoi(strings.TrimPrefix(part, "ahead "))
				}
				if strings.HasPrefix(part, "behind ") {
					behind, _ = strconv.Atoi(strings.TrimPrefix(part, "behind "))
				}
			}
		} else {
			upstream = rest
		}
		return branch, upstream, ahead, behind, false
	}
	return strings.TrimSpace(rest), "", 0, 0, false
}

// Status 读取工作区状态。
func gitStatus(cwd string) (StatusResult, error) {
	res := StatusResult{Files: []FileStatus{}}
	out, stderr, err := runGit(cwd, "--literal-pathspecs", "status", "--porcelain=v1", "-z", "--branch", "--untracked-files=normal")
	if err != nil {
		return StatusResult{IsRepo: false, Files: []FileStatus{}}, nil
	}
	_ = stderr
	res.IsRepo = true
	if top, _, err := runGit(cwd, "rev-parse", "--show-toplevel"); err == nil {
		res.Root = strings.TrimSpace(top)
	}
	parts := strings.Split(out, "\x00")
	for i := 0; i < len(parts); i++ {
		p := parts[i]
		if p == "" {
			continue
		}
		if strings.HasPrefix(p, "## ") {
			res.Branch, res.Upstream, res.Ahead, res.Behind, res.Detached = parseBranchHeader(p)
			continue
		}
		if len(p) < 4 {
			continue
		}
		x, y := p[0:1], p[1:2]
		path := p[3:]
		orig := ""
		if x == "R" || x == "C" || y == "R" || y == "C" {
			if i+1 < len(parts) {
				orig = parts[i+1]
				i++
			}
		}
		fs := FileStatus{Path: path, Orig: orig, X: x, Y: y, Groups: []string{}}
		conflict := x == "U" || y == "U" || (x == "A" && y == "A") || (x == "D" && y == "D")
		if conflict {
			fs.Groups = append(fs.Groups, "conflict")
		} else {
			if x != " " && x != "?" {
				fs.Groups = append(fs.Groups, "staged")
			}
			if (y != " " && y != "?") || x == "?" {
				fs.Groups = append(fs.Groups, "changes")
			}
		}
		res.Files = append(res.Files, fs)
	}
	return res, nil
}

// gitDiff 返回单个文件的 unified diff（staged 为真看已暂存）。
func gitDiff(cwd, path string, staged bool) (string, error) {
	args := []string{"--literal-pathspecs", "--no-pager", "diff", "--no-color"}
	if staged {
		args = append(args, "--cached")
	}
	args = append(args, "--", path)
	out, stderr, err := runGit(cwd, args...)
	if err != nil {
		return "", fail(out, stderr, err)
	}
	if out == "" && !staged {
		// 未跟踪文件：用 --no-index 造一份 /dev/null 的 diff（Windows 用空文件路径不行，直接展示全文）。
		full := filepath.Join(cwd, path)
		if data, e := os.ReadFile(full); e == nil && len(data) < 400000 {
			lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
			var b strings.Builder
			b.WriteString("diff --git a/" + path + " b/" + path + "\nnew file\n--- /dev/null\n+++ b/" + path + "\n")
			b.WriteString(fmt.Sprintf("@@ -0,0 +1,%d @@\n", len(lines)))
			for _, l := range lines {
				b.WriteString("+" + l + "\n")
			}
			return b.String(), nil
		}
	}
	return out, nil
}

// gitStage 暂存文件。
func gitStage(cwd string, paths []string) error {
	args := append([]string{"--literal-pathspecs", "add", "--"}, paths...)
	out, stderr, err := runGit(cwd, args...)
	if err != nil {
		return fail(out, stderr, err)
	}
	return nil
}

// gitUnstage 取消暂存。
func gitUnstage(cwd string, paths []string) error {
	args := append([]string{"--literal-pathspecs", "reset", "-q", "HEAD", "--"}, paths...)
	out, stderr, err := runGit(cwd, args...)
	if err == nil {
		return nil
	}
	// 尚无提交（unborn HEAD）时用 rm --cached。
	args2 := append([]string{"--literal-pathspecs", "rm", "--cached", "-q", "-r", "--"}, paths...)
	if _, stderr2, err2 := runGit(cwd, args2...); err2 != nil {
		return fmt.Errorf("%v / %s", fail(out, stderr, err), strings.TrimSpace(stderr2))
	}
	return nil
}

// gitDiscard 丢弃工作区改动（已跟踪文件 checkout；未跟踪文件删除）。
func gitDiscard(cwd string, paths []string) error {
	args := append([]string{"--literal-pathspecs", "checkout", "--"}, paths...)
	if out, stderr, err := runGit(cwd, args...); err != nil {
		// 未跟踪：删除文件（限制在工作区内）
		for _, p := range paths {
			full := filepath.Join(cwd, p)
			rel, e := filepath.Rel(cwd, full)
			if e != nil || strings.HasPrefix(rel, "..") {
				return fail(out, stderr, err)
			}
			_ = os.Remove(full)
		}
		return nil
	}
	return nil
}

// gitCommit 提交已暂存内容；返回提交哈希。
func gitCommit(cwd, message string) (string, error) {
	if strings.TrimSpace(message) == "" {
		return "", errors.New("提交说明不能为空")
	}
	out, stderr, err := runGit(cwd, "commit", "-m", message)
	if err != nil {
		return "", fail(out, stderr, err)
	}
	sha, _, _ := runGit(cwd, "rev-parse", "HEAD")
	return strings.TrimSpace(sha), nil
}

// Branch 是一个本地分支。
type Branch struct {
	Name     string `json:"name"`
	Current  bool   `json:"current"`
	Upstream string `json:"upstream,omitempty"`
	SHA      string `json:"sha"`
}

// gitBranches 列出本地分支。
func gitBranches(cwd string) ([]Branch, error) {
	out, stderr, err := runGit(cwd, "for-each-ref", "--format=%(refname:short)%1f%(objectname:short)%1f%(upstream:short)%1f%(HEAD)", "refs/heads")
	if err != nil {
		return nil, fail(out, stderr, err)
	}
	list := []Branch{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		f := strings.Split(line, "\x1f")
		if len(f) < 4 {
			continue
		}
		list = append(list, Branch{Name: strings.TrimSpace(f[0]), SHA: strings.TrimSpace(f[1]), Upstream: strings.TrimSpace(f[2]), Current: strings.TrimSpace(f[3]) == "*"})
	}
	return list, nil
}

// gitCheckout 切换本地分支。
func gitCheckout(cwd, branch string) error {
	if branch == "" || strings.ContainsAny(branch, " \t\n\x00;|&$") {
		return errors.New("非法分支名")
	}
	if _, _, err := runGit(cwd, "--literal-pathspecs", "switch", "--", branch); err == nil {
		return nil
	}
	out, stderr, err := runGit(cwd, "checkout", branch)
	if err != nil {
		return fail(out, stderr, err)
	}
	return nil
}

// CommitNode 是提交图中的一行。
type CommitNode struct {
	Hash    string   `json:"hash"`
	Parents []string `json:"parents"`
	Author  string   `json:"author"`
	Time    int64    `json:"time"`
	Subject string   `json:"subject"`
	Refs    []string `json:"refs"`
}

// gitLog 返回提交历史（拓扑序，含父节点供前端分泳道）。
func gitLog(cwd string, limit int) ([]CommitNode, error) {
	if limit <= 0 || limit > 300 {
		limit = 80
	}
	out, stderr, err := runGit(cwd, "log", "--topo-order", "-n", strconv.Itoa(limit),
		"--format=%H%x1f%P%x1f%an%x1f%at%x1f%s%x1f%D")
	if err != nil {
		if strings.Contains(stderr, "does not have any commits yet") {
			return []CommitNode{}, nil
		}
		return nil, fail(out, stderr, err)
	}
	list := []CommitNode{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		f := strings.Split(line, "\x1f")
		if len(f) < 6 {
			continue
		}
		t, _ := strconv.ParseInt(f[3], 10, 64)
		refs := []string{}
		for _, r := range strings.Split(f[5], ",") {
			r = strings.TrimSpace(r)
			if r != "" {
				refs = append(refs, strings.TrimPrefix(strings.TrimPrefix(r, "HEAD -> "), "tag: "))
			}
		}
		node := CommitNode{Hash: f[0], Author: f[2], Time: t, Subject: f[4], Refs: refs, Parents: []string{}}
		if strings.TrimSpace(f[1]) != "" {
			node.Parents = strings.Fields(f[1])
		}
		list = append(list, node)
	}
	return list, nil
}

// CommitDetail 是单次提交的详情与差异。
type CommitDetail struct {
	Hash    string `json:"hash"`
	Message string `json:"message"`
	Diff    string `json:"diff"`
}

func gitCommitShow(cwd, hash string) (CommitDetail, error) {
	if hash == "" || strings.ContainsAny(hash, " \t\n;|&$") || strings.HasPrefix(hash, "-") {
		return CommitDetail{}, errors.New("非法提交哈希")
	}
	msg, _, _ := runGit(cwd, "show", "-s", "--format=%B", hash)
	diff, stderr, err := runGit(cwd, "--no-pager", "show", "--format=", "--no-color", hash)
	if err != nil {
		return CommitDetail{}, fail("", stderr, err)
	}
	return CommitDetail{Hash: hash, Message: strings.TrimSpace(msg), Diff: diff}, nil
}

// Worktree 是一条工作树记录。
type Worktree struct {
	Path    string `json:"path"`
	Branch  string `json:"branch"`
	Head    string `json:"head"`
	Main    bool   `json:"main"`
	Managed bool   `json:"managed"`
}

// gitWorktrees 列出全部工作树。
func gitWorktrees(cwd string) ([]Worktree, error) {
	out, stderr, err := runGit(cwd, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, fail(out, stderr, err)
	}
	top, _, _ := runGit(cwd, "rev-parse", "--show-toplevel")
	root := strings.TrimSpace(top)
	list := []Worktree{}
	var cur *Worktree
	flush := func() {
		if cur != nil && cur.Path != "" {
			cur.Main = len(list) == 0
			abs, _ := filepath.Abs(cur.Path)
			cur.Managed = strings.HasPrefix(filepath.ToSlash(abs), filepath.ToSlash(filepath.Join(root, ".claude", "worktrees")))
			list = append(list, *cur)
		}
	}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "worktree "):
			flush()
			cur = &Worktree{Path: strings.TrimPrefix(line, "worktree ")}
		case strings.HasPrefix(line, "branch ") && cur != nil:
			cur.Branch = strings.TrimPrefix(strings.TrimPrefix(line, "branch "), "refs/heads/")
		case strings.HasPrefix(line, "HEAD ") && cur != nil:
			cur.Head = strings.TrimPrefix(line, "HEAD ")
		}
	}
	flush()
	return list, nil
}

func validWorktreeName(name string) bool {
	if name == "" || len(name) > 48 {
		return false
	}
	for _, r := range name {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

// gitAddWorktree 在 .claude/worktrees/<name> 创建托管工作树，分支 ccw/<name>。
func gitAddWorktree(cwd, name string) (Worktree, error) {
	if !validWorktreeName(name) {
		return Worktree{}, errors.New("工作树名只能包含字母、数字、- 和 _")
	}
	top, _, _ := runGit(cwd, "rev-parse", "--show-toplevel")
	root := strings.TrimSpace(top)
	if root == "" {
		return Worktree{}, errors.New("不是 git 仓库")
	}
	dir := filepath.Join(root, ".claude", "worktrees", name)
	if _, err := os.Stat(dir); err == nil {
		return Worktree{}, errors.New("该工作树目录已存在")
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return Worktree{}, err
	}
	branch := "ccw/" + name
	out, stderr, err := runGit(cwd, "worktree", "add", "-b", branch, dir)
	if err != nil {
		return Worktree{}, fail(out, stderr, err)
	}
	return Worktree{Path: dir, Branch: branch, Managed: true}, nil
}

// gitRemoveWorktree 移除托管工作树（只允许 .claude/worktrees 下的目录）。
func gitRemoveWorktree(cwd, path string) error {
	top, _, _ := runGit(cwd, "rev-parse", "--show-toplevel")
	root := strings.TrimSpace(top)
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	base := filepath.Join(root, ".claude", "worktrees")
	rel, err := filepath.Rel(base, abs)
	if err != nil || strings.HasPrefix(rel, "..") || rel == "." {
		return errors.New("只能移除 .claude/worktrees 下的托管工作树")
	}
	out, stderr, err := runGit(cwd, "worktree", "remove", abs)
	if err != nil {
		return fail(out, stderr, err)
	}
	return nil
}

// runGH 执行 gh 命令（不经过 shell），返回 stdout。
func runGH(cwd string, timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "gh", args...)
	cmd.Dir = cwd
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", errors.New(msg)
	}
	return stdout.String(), nil
}

// prJSON 解析 gh 的 json 输出。
func prJSON(cwd string, args ...string) (json.RawMessage, error) {
	text, err := runGH(cwd, 40*time.Second, args...)
	if err != nil {
		return nil, err
	}
	raw := bytes.TrimSpace([]byte(text))
	if !json.Valid(raw) {
		return nil, errors.New("gh 输出不是合法 JSON")
	}
	return json.RawMessage(raw), nil
}

// gitPRList 列出当前仓库的开放 PR（gh）。gh 不可用时返回 available=false。
func gitPRList(cwd string) map[string]any {
	if _, err := exec.LookPath("gh"); err != nil {
		return map[string]any{"available": false, "reason": "未安装 gh CLI", "items": []any{}}
	}
	raw, err := prJSON(cwd, "pr", "list", "--json", "number,title,state,headRefName,baseRefName,url,author,updatedAt,isDraft", "--limit", "30")
	if err != nil {
		return map[string]any{"available": true, "error": err.Error(), "items": []any{}}
	}
	var items []map[string]any
	_ = json.Unmarshal(raw, &items)
	if items == nil {
		items = []map[string]any{}
	}
	return map[string]any{"available": true, "items": items}
}

// gitPRView 查看单个 PR 详情与 diff。
func gitPRView(cwd string, number int) (map[string]any, error) {
	if _, err := exec.LookPath("gh"); err != nil {
		return nil, errors.New("未安装 gh CLI")
	}
	raw, err := prJSON(cwd, "pr", "view", strconv.Itoa(number), "--json", "number,title,body,state,headRefName,baseRefName,author,additions,deletions,files,url,mergeable,reviewDecision,headRefOid")
	if err != nil {
		return nil, err
	}
	var detail map[string]any
	if err := json.Unmarshal(raw, &detail); err != nil {
		return nil, err
	}
	if diff, err := runGH(cwd, 40*time.Second, "pr", "diff", strconv.Itoa(number)); err == nil {
		detail["diff"] = diff
	}
	return detail, nil
}

// gitPRReview 提交评审：event = approve | request_changes | comment。
func gitPRReview(cwd string, number int, event, body string, headSHA string) error {
	if _, err := exec.LookPath("gh"); err != nil {
		return errors.New("未安装 gh CLI")
	}
	if number <= 0 {
		return errors.New("无效的 PR 编号")
	}
	if headSHA == "" {
		return errors.New("缺少 head SHA，无法确认评审对象")
	}
	flag := "--comment"
	switch event {
	case "approve":
		flag = "--approve"
	case "request_changes":
		flag = "--request-changes"
	}
	args := []string{"pr", "review", strconv.Itoa(number), flag}
	if strings.TrimSpace(body) != "" {
		args = append(args, "--body", body)
	}
	_, err := runGH(cwd, 40*time.Second, args...)
	return err
}

// gitPRMerge 合并 PR（只允许 --match-head-commit 匹配当前 head，绝不强推）。
func gitPRMerge(cwd string, number int, method, headSHA string) error {
	if _, err := exec.LookPath("gh"); err != nil {
		return errors.New("未安装 gh CLI")
	}
	if number <= 0 || headSHA == "" {
		return errors.New("缺少 PR 编号或 head SHA")
	}
	flag := "--merge"
	switch method {
	case "squash":
		flag = "--squash"
	case "rebase":
		flag = "--rebase"
	}
	_, err := runGH(cwd, 60*time.Second, "pr", "merge", strconv.Itoa(number), flag, "--match-head-commit", headSHA)
	return err
}
