package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"

	pb "github.com/mixclaw/sandbox/gen"
	"github.com/mixclaw/sandbox/pkg/config"
	"github.com/mixclaw/sandbox/services/sandbox"
	"google.golang.org/grpc"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("[Sandbox] 核心服务启动...")

	configPath := "config.yaml"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	config.SetGlobalConfig(cfg)

	log.Printf("[Sandbox] 配置加载成功: gRPC=%d, HTTP=%d", cfg.Server.GRPCPort, cfg.Server.HTTPPort)

	templateManager := sandbox.NewTemplateManager(cfg)
	containerManager, err := sandbox.NewContainerManager(cfg, templateManager)
	if err != nil {
		log.Fatalf("创建容器管理器失败: %v", err)
	}

	sessionManager := sandbox.NewSessionManager(cfg)
	monitorManager := sandbox.NewMonitorManager(cfg)

	pool := sandbox.NewContainerPool(cfg, containerManager, templateManager, sessionManager, monitorManager)

	ctx := context.Background()

	log.Printf("[Sandbox] 开始预热容器池，初始大小: %d", cfg.Pool.InitialSize)
	if err := pool.Preheat(ctx); err != nil {
		log.Printf("[Sandbox] 容器预热失败: %v", err)
	} else {
		log.Printf("[Sandbox] 容器预热完成")
	}

	agentAdapter := sandbox.NewAgentAdapter(cfg, pool)

	handler := sandbox.NewSandboxHandler(pool, containerManager, sessionManager, templateManager, monitorManager, cfg)
	router := sandbox.NewRouter(handler, pool, sessionManager, agentAdapter, monitorManager, containerManager, cfg)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Server.GRPCPort))
	if err != nil {
		log.Fatalf("监听端口失败: %v", err)
	}

	grpcServer := grpc.NewServer(
		grpc.MaxRecvMsgSize(cfg.Grpc.MaxRecvMsgSize),
		grpc.MaxSendMsgSize(cfg.Grpc.MaxSendMsgSize),
	)

	pb.RegisterSandboxServiceServer(grpcServer, handler)

	go func() {
		log.Printf("[Sandbox] gRPC 服务启动在端口 %d", cfg.Server.GRPCPort)
		if err := grpcServer.Serve(lis); err != nil {
			log.Printf("[Sandbox] gRPC 服务停止: %v", err)
		}
	}()

	mux := http.NewServeMux()
	router.SetupRoutes(mux)

	log.Printf("[Sandbox] HTTP 服务启动在端口 %d", cfg.Server.HTTPPort)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", cfg.Server.HTTPPort), mux); err != nil {
		log.Fatalf("HTTP 服务启动失败: %v", err)
	}
}
