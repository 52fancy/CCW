GO ?= go
NPM ?= npm
VERSION ?= 1.0.0
EXE := $(shell $(GO) env GOEXE)
BIN := bin/ccw$(EXE)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: all web build build-go run clean

all: build

# 构建前端（输出到 web/dist，供 go:embed 打包）
web:
	cd web && $(NPM) install && $(NPM) run build

# 完整构建：前端 + 单二进制
build: web build-go

# 仅编译 Go 二进制（复用已有 web/dist）
build-go:
	@test -d web/dist || (echo "缺少 web/dist，请先执行 make web"; exit 1)
	@mkdir -p bin
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN) .

# 本地运行（复用已构建的前端）
run: build-go
	./$(BIN)

clean:
	rm -rf bin web/dist
