package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

const CookieName = "ccw_session"
const sessionTTL = 7 * 24 * time.Hour
const pbkdf2Iter = 120000

// ErrInvalidCredentials 表示用户名或密码错误。
var ErrInvalidCredentials = errors.New("invalid credentials")

// ErrAlreadySetup 表示管理员账号已经初始化过。
var ErrAlreadySetup = errors.New("管理员账号已初始化，不能重复设置")

// AuthService 负责管理员账号、密码摘要与登录会话。
type AuthService struct {
	store *Store
	mu    sync.Mutex // 串行化首次初始化，避免并发创建多个管理员
}

func NewAuth(store *Store) *AuthService {
	return &AuthService{store: store}
}

// HashPassword 生成 PBKDF2-SHA256 摘要：pbkdf2$iter$salt$hash。
func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, pbkdf2Iter, 32)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("pbkdf2$%d$%s$%s", pbkdf2Iter, base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}

// VerifyPassword 校验密码是否与摘要匹配（常量时间比较）。
func VerifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2" {
		return false
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || iter <= 0 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, iter, len(want))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(got, want) == 1
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// NeedsSetup 表示尚未创建任何管理员账号，首次访问需要进入初始化页面。
func (s *AuthService) NeedsSetup() bool {
	n, err := s.store.CountUsers()
	return err == nil && n == 0
}

// Setup 在没有任何用户时创建管理员账号，并直接签发会话令牌（初始化后即登录）。
// 已有账号时返回 ErrAlreadySetup。
func (s *AuthService) Setup(username, password string) (string, User, error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return "", User{}, errors.New("用户名不能为空")
	}
	if len([]rune(username)) > 64 {
		return "", User{}, errors.New("用户名不能超过 64 个字符")
	}
	for _, r := range username {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return "", User{}, errors.New("用户名不能包含空白或控制字符")
		}
	}
	if len(password) < 8 {
		return "", User{}, errors.New("密码至少 8 位")
	}
	if len(password) > 256 {
		return "", User{}, errors.New("密码不能超过 256 位")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	n, err := s.store.CountUsers()
	if err != nil {
		return "", User{}, err
	}
	if n > 0 {
		return "", User{}, ErrAlreadySetup
	}
	hash, err := HashPassword(password)
	if err != nil {
		return "", User{}, err
	}
	u, err := s.store.CreateUser(username, hash)
	if err != nil {
		return "", User{}, err
	}
	token, err := s.issueSession(u.ID)
	if err != nil {
		return "", User{}, err
	}
	return token, u, nil
}

// Login 校验并签发会话令牌（Cookie 里保存原文，库中只存 SHA-256）。
func (s *AuthService) Login(username, password string) (string, User, error) {
	u, err := s.store.GetUserByName(username)
	if err != nil {
		// 统一错误，避免枚举用户名；做一次假的校验以保持耗时一致。
		_ = VerifyPassword(password, "pbkdf2$1$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA")
		return "", User{}, ErrInvalidCredentials
	}
	if !VerifyPassword(password, u.PasswordHash) {
		return "", User{}, ErrInvalidCredentials
	}
	token, err := s.issueSession(u.ID)
	if err != nil {
		return "", User{}, err
	}
	return token, u, nil
}

// issueSession 为指定用户生成随机令牌并落库（只存 SHA-256）。
func (s *AuthService) issueSession(userID int64) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw)
	expires := time.Now().Add(sessionTTL).UnixMilli()
	if err := s.store.CreateAuthSession(hashToken(token), userID, expires); err != nil {
		return "", err
	}
	return token, nil
}

// Authenticate 校验令牌并返回用户。
func (s *AuthService) Authenticate(token string) (User, bool) {
	if token == "" {
		return User{}, false
	}
	userID, expires, ok := s.store.GetAuthSession(hashToken(token))
	if !ok || expires < time.Now().UnixMilli() {
		return User{}, false
	}
	u, err := s.store.GetUserByID(userID)
	if err != nil {
		return User{}, false
	}
	return u, true
}

func (s *AuthService) Logout(token string) {
	if token != "" {
		_ = s.store.DeleteAuthSession(hashToken(token))
	}
}

// ChangePassword 校验旧密码后更新，并使该用户其它会话全部失效。
func (s *AuthService) ChangePassword(userID int64, current, next string) error {
	u, err := s.store.GetUserByID(userID)
	if err != nil {
		return err
	}
	if !VerifyPassword(current, u.PasswordHash) {
		return ErrInvalidCredentials
	}
	if len(next) < 8 {
		return errors.New("新密码至少 8 位")
	}
	hash, err := HashPassword(next)
	if err != nil {
		return err
	}
	if err := s.store.UpdatePassword(userID, hash); err != nil {
		return err
	}
	_ = s.store.DeleteSessionsForUser(userID)
	return nil
}
