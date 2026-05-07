.PHONY: all proto build run test clean

APP_NAME := mixclaw-sandbox
PROTO_DIR := proto
GEN_DIR := gen

all: proto build

proto:
	@echo "编译 Protobuf 文件..."
	@if not exist $(GEN_DIR) mkdir $(GEN_DIR)
	protoc --go_out=$(GEN_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(GEN_DIR) --go-grpc_opt=paths=source_relative \
		-I $(PROTO_DIR) $(PROTO_DIR)/sandbox.proto

proto-linux:
	@echo "编译 Protobuf 文件 (Linux)..."
	@mkdir -p $(GEN_DIR)
	protoc --go_out=$(GEN_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(GEN_DIR) --go-grpc_opt=paths=source_relative \
		-I $(PROTO_DIR) $(PROTO_DIR)/sandbox.proto

build: proto
	@echo "构建应用..."
	go build -o bin/$(APP_NAME).exe .

build-linux: proto-linux
	@echo "构建 Linux 应用..."
	GOOS=linux GOARCH=amd64 go build -o bin/$(APP_NAME) .

run: build
	@echo "启动服务..."
	./bin/$(APP_NAME).exe config.yaml

dev:
	@echo "开发模式启动..."
	go run . config.yaml

test:
	@echo "运行测试..."
	go test -v ./...

clean:
	@echo "清理构建产物..."
	@if exist bin rmdir /s /q bin
	@if exist $(GEN_DIR) rmdir /s /q $(GEN_DIR)

deps:
	@echo "安装依赖..."
	go mod tidy
	go mod download

docker-build:
	@echo "构建 Docker 镜像..."
	docker build -t $(APP_NAME):latest .

docker-run:
	@echo "启动 Docker 容器..."
	docker run -d --name $(APP_NAME) \
		-p 50051:50051 \
		-p 8080:8080 \
		-v /var/run/docker.sock:/var/run/docker.sock \
		$(APP_NAME):latest
