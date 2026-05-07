package sandbox

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	pb "github.com/mixclaw/sandbox/gen"
	"github.com/mixclaw/sandbox/pkg/config"
	"github.com/mixclaw/sandbox/pkg/model"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SandboxHandler gRPC 服务处理器，实现 SandboxServiceServer 接口。
//
// 职责：
//   - 处理 gRPC 请求并调用相应的管理器
//   - 实现沙箱的创建、销毁、状态查询
//   - 实现代码执行、文件操作、包管理等功能
//   - 提供流式传输支持（大文件上传下载、实时输出）
//
// 并发安全：Handler 本身不保存请求相关的状态，可安全并发处理多个请求。
// executions 字段用于追踪执行任务，但当前实现未完全使用。
type SandboxHandler struct {
	pb.UnimplementedSandboxServiceServer

	pool       *ContainerPool                  // 容器池管理器
	container  *ContainerManager               // 容器操作管理器
	session    *SessionManager                 // 会话管理器
	template   *TemplateManager                // 语言模板管理器
	monitor    *MonitorManager                 // 监控管理器
	cfg        *config.Config                  // 全局配置
	executions map[string]*model.ExecutionTask // 执行任务追踪（预留）
}

// NewSandboxHandler 创建 gRPC 服务处理器实例。
//
// 参数说明：
//   - pool: 容器池管理器，用于获取和释放容器
//   - cm: 容器操作管理器，用于执行命令和文件操作
//   - sm: 会话管理器，用于会话隔离
//   - tm: 语言模板管理器，用于获取语言配置
//   - mm: 监控管理器，用于记录指标
//   - cfg: 全局配置
//
// 返回值：gRPC 服务处理器实例。
func NewSandboxHandler(pool *ContainerPool, cm *ContainerManager, sm *SessionManager, tm *TemplateManager, mm *MonitorManager, cfg *config.Config) *SandboxHandler {
	return &SandboxHandler{
		pool:       pool,
		container:  cm,
		session:    sm,
		template:   tm,
		monitor:    mm,
		cfg:        cfg,
		executions: make(map[string]*model.ExecutionTask),
	}
}

// languageToString 将 protobuf 语言枚举转换为字符串。
//
// 参数说明：
//   - lang: protobuf 语言枚举值
//
// 返回值：语言字符串（如 "python", "javascript"）。
//
// 默认值：未知语言返回 "python"。
func languageToString(lang pb.Language) string {
	switch lang {
	case pb.Language_LANGUAGE_PYTHON:
		return "python"
	case pb.Language_LANGUAGE_JAVASCRIPT:
		return "javascript"
	case pb.Language_LANGUAGE_GO:
		return "go"
	case pb.Language_LANGUAGE_JAVA:
		return "java"
	case pb.Language_LANGUAGE_BASH:
		return "bash"
	case pb.Language_LANGUAGE_RUST:
		return "rust"
	case pb.Language_LANGUAGE_CPP:
		return "cpp"
	case pb.Language_LANGUAGE_RUBY:
		return "ruby"
	default:
		return "python"
	}
}

// CreateSandbox 创建新的沙箱环境。
//
// 参数说明：
//   - ctx: 上下文
//   - req: 创建请求，包含语言类型
//
// 返回值：
//   - *pb.CreateSandboxResponse: 包含沙箱 ID 和状态
//   - error: 创建失败时返回 gRPC 错误
//
// 创建流程：
//  1. 解析语言类型
//  2. 从容器池获取可用容器
//  3. 返回沙箱 ID
//
// 并发安全：此方法可安全并发调用。
func (h *SandboxHandler) CreateSandbox(ctx context.Context, req *pb.CreateSandboxRequest) (*pb.CreateSandboxResponse, error) {
	lang := languageToString(req.Language)

	// 从容器池获取容器
	inst, err := h.pool.Acquire(ctx, lang, "")
	if err != nil {
		return nil, status.Errorf(codes.Internal, "创建沙箱失败: %v", err)
	}

	log.Printf("[Handler] 创建沙箱成功: sandbox=%s lang=%s", inst.SandboxID, lang)

	return &pb.CreateSandboxResponse{
		SandboxId: inst.SandboxID,
		Status:    pb.SandboxStatus_SANDBOX_STATUS_RUNNING,
	}, nil
}

// GetSandboxStatus 获取沙箱的当前状态。
//
// 参数说明：
//   - ctx: 上下文
//   - req: 状态查询请求，包含沙箱 ID
//
// 返回值：
//   - *pb.GetSandboxStatusResponse: 包含沙箱状态、容器 ID、创建时间等
//   - error: 沙箱不存在时返回 NotFound 错误
//
// 并发安全：此方法可安全并发调用。
func (h *SandboxHandler) GetSandboxStatus(ctx context.Context, req *pb.GetSandboxStatusRequest) (*pb.GetSandboxStatusResponse, error) {
	inst, ok := h.pool.GetSandbox(req.SandboxId)
	if !ok {
		return nil, status.Errorf(codes.NotFound, "沙箱不存在")
	}

	return &pb.GetSandboxStatusResponse{
		SandboxId:   inst.SandboxID,
		Status:      containerStateToProto(inst.GetState()),
		ContainerId: inst.ContainerID,
		CreatedAt:   inst.CreatedAt.Unix(),
	}, nil
}

// ListSandboxes 列出所有沙箱，支持按状态和语言过滤。
//
// 参数说明：
//   - ctx: 上下文
//   - req: 列表请求，包含过滤条件
//
// 返回值：
//   - *pb.ListSandboxesResponse: 包含沙箱列表和总数
//   - error: 查询失败时返回错误
//
// 并发安全：此方法可安全并发调用。
func (h *SandboxHandler) ListSandboxes(ctx context.Context, req *pb.ListSandboxesRequest) (*pb.ListSandboxesResponse, error) {
	// 解析过滤条件
	filterStatus := model.ContainerState("")
	if req.FilterStatus != pb.SandboxStatus_SANDBOX_STATUS_UNSPECIFIED {
		filterStatus = protoToContainerState(req.FilterStatus)
	}

	filterLang := ""
	if req.FilterLanguage != pb.Language_LANGUAGE_UNSPECIFIED {
		filterLang = languageToString(req.FilterLanguage)
	}

	// 查询沙箱列表
	instances := h.pool.ListSandboxes(filterStatus, filterLang)
	sandboxes := make([]*pb.GetSandboxStatusResponse, 0, len(instances))

	for _, inst := range instances {
		sandboxes = append(sandboxes, &pb.GetSandboxStatusResponse{
			SandboxId:   inst.SandboxID,
			Status:      containerStateToProto(inst.GetState()),
			ContainerId: inst.ContainerID,
			CreatedAt:   inst.CreatedAt.Unix(),
		})
	}

	return &pb.ListSandboxesResponse{
		Sandboxes:  sandboxes,
		TotalCount: int32(len(sandboxes)),
	}, nil
}

// DestroySandbox 销毁指定的沙箱。
//
// 参数说明：
//   - ctx: 上下文
//   - req: 销毁请求，包含沙箱 ID
//
// 返回值：
//   - *pb.DestroySandboxResponse: 包含沙箱 ID 和成功标志
//   - error: 销毁失败时返回错误
//
// 注意：此操作不可逆，沙箱内的所有数据将永久丢失。
//
// 并发安全：此方法可安全并发调用。
func (h *SandboxHandler) DestroySandbox(ctx context.Context, req *pb.DestroySandboxRequest) (*pb.DestroySandboxResponse, error) {
	if err := h.pool.Destroy(ctx, req.SandboxId); err != nil {
		return nil, status.Errorf(codes.Internal, "销毁沙箱失败: %v", err)
	}

	log.Printf("[Handler] 销毁沙箱: %s", req.SandboxId)
	return &pb.DestroySandboxResponse{SandboxId: req.SandboxId, Success: true}, nil
}

// ExecuteCode 在沙箱中执行代码。
//
// 参数说明：
//   - req: 执行请求，包含沙箱 ID、语言、代码、超时时间
//   - stream: 服务端流，用于返回执行输出
//
// 返回值：执行失败时返回错误。
//
// 执行流程：
//  1. 验证沙箱存在
//  2. 获取语言模板
//  3. 将代码写入容器
//  4. 执行代码
//  5. 流式返回输出
//
// 超时控制：
//   - 默认使用配置中的 ExecutionTimeout
//   - 可通过请求中的 TimeoutSec 覆盖
//
// 并发安全：此方法可安全并发调用。
func (h *SandboxHandler) ExecuteCode(req *pb.ExecuteCodeRequest, stream pb.SandboxService_ExecuteCodeServer) error {
	// Step 1: 验证沙箱存在
	inst, ok := h.pool.GetSandbox(req.SandboxId)
	if !ok {
		return status.Errorf(codes.NotFound, "沙箱不存在")
	}

	// Step 2: 获取语言模板
	lang := languageToString(req.Language)
	tmpl, ok := h.template.GetTemplate(lang)
	if !ok {
		return status.Errorf(codes.InvalidArgument, "不支持的语言: %s", lang)
	}

	// Step 3: 设置超时
	timeout := h.cfg.Security.ExecutionTimeout
	if req.TimeoutSec > 0 {
		timeout = int(req.TimeoutSec)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	// Step 4: 写入代码文件
	tempFile := h.cfg.Docker.WorkDir + "/code" + tmpl.FileExtension
	writeCmd := []string{"sh", "-c", fmt.Sprintf("echo '%s' > %s", req.Code, tempFile)}
	_, _, exitCode, err := h.container.ExecInContainer(ctx, inst.ContainerID, writeCmd)
	if err != nil || exitCode != 0 {
		return status.Errorf(codes.Internal, "写入代码文件失败: %v", err)
	}

	// Step 5: 执行代码
	stdout, stderr, exitCode, err := h.container.ExecInContainer(ctx, inst.ContainerID, tmpl.RunCommand)
	if err != nil {
		return status.Errorf(codes.Internal, "执行失败: %v", err)
	}

	// Step 6: 流式返回输出
	stream.Send(&pb.ExecuteCodeResponse{
		StreamType: pb.StreamType_STREAM_TYPE_STDOUT,
		Data:       []byte(stdout),
	})

	if stderr != "" {
		stream.Send(&pb.ExecuteCodeResponse{
			StreamType: pb.StreamType_STREAM_TYPE_STDERR,
			Data:       []byte(stderr),
		})
	}

	return nil
}

// GetExecutionResult 获取执行结果（预留接口）。
//
// 参数说明：
//   - ctx: 上下文
//   - req: 结果查询请求
//
// 返回值：
//   - *pb.GetExecutionResultResponse: 执行结果
//   - error: 查询失败时返回错误
//
// 注意：当前实现为占位符，返回固定消息。
func (h *SandboxHandler) GetExecutionResult(ctx context.Context, req *pb.GetExecutionResultRequest) (*pb.GetExecutionResultResponse, error) {
	return &pb.GetExecutionResultResponse{
		Error: "执行结果查询功能",
	}, nil
}

// ReadFile 从沙箱中读取文件内容。
//
// 参数说明：
//   - ctx: 上下文
//   - req: 读取请求，包含沙箱 ID 和文件路径
//
// 返回值：
//   - *pb.ReadFileResponse: 包含文件路径和内容
//   - error: 读取失败时返回错误
//
// 并发安全：此方法可安全并发调用。
func (h *SandboxHandler) ReadFile(ctx context.Context, req *pb.ReadFileRequest) (*pb.ReadFileResponse, error) {
	inst, ok := h.pool.GetSandbox(req.SandboxId)
	if !ok {
		return nil, status.Errorf(codes.NotFound, "沙箱不存在")
	}

	content, err := h.container.ReadFileFromContainer(ctx, inst.ContainerID, req.FilePath)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "读取文件失败: %v", err)
	}

	return &pb.ReadFileResponse{
		FilePath: req.FilePath,
		Content:  content,
	}, nil
}

// WriteFile 向沙箱写入文件。
//
// 参数说明：
//   - ctx: 上下文
//   - req: 写入请求，包含沙箱 ID、文件路径和内容
//
// 返回值：
//   - *pb.WriteFileResponse: 包含文件路径和写入字节数
//   - error: 写入失败时返回错误
//
// 并发安全：此方法可安全并发调用。
func (h *SandboxHandler) WriteFile(ctx context.Context, req *pb.WriteFileRequest) (*pb.WriteFileResponse, error) {
	inst, ok := h.pool.GetSandbox(req.SandboxId)
	if !ok {
		return nil, status.Errorf(codes.NotFound, "沙箱不存在")
	}

	if err := h.container.WriteFileToContainer(ctx, inst.ContainerID, req.FilePath, req.Content); err != nil {
		return nil, status.Errorf(codes.Internal, "写入文件失败: %v", err)
	}

	return &pb.WriteFileResponse{FilePath: req.FilePath, BytesWritten: int64(len(req.Content))}, nil
}

// ListFiles 列出沙箱中的目录内容。
//
// 参数说明：
//   - ctx: 上下文
//   - req: 列表请求，包含沙箱 ID 和目录路径
//
// 返回值：
//   - *pb.ListFilesResponse: 包含文件列表
//   - error: 列出失败时返回错误
//
// 并发安全：此方法可安全并发调用。
func (h *SandboxHandler) ListFiles(ctx context.Context, req *pb.ListFilesRequest) (*pb.ListFilesResponse, error) {
	inst, ok := h.pool.GetSandbox(req.SandboxId)
	if !ok {
		return nil, status.Errorf(codes.NotFound, "沙箱不存在")
	}

	files, err := h.container.ListDirInContainer(ctx, inst.ContainerID, req.DirPath, false)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "列出目录失败: %v", err)
	}

	return &pb.ListFilesResponse{Files: files, DirPath: req.DirPath}, nil
}

// UploadFile 上传文件到沙箱（流式）。
//
// 参数说明：
//   - stream: 客户端流，接收文件块
//
// 返回值：上传失败时返回错误。
//
// 上传流程：
//  1. 接收所有文件块
//  2. 合并文件内容
//  3. 写入到容器
//  4. 返回上传结果
//
// 注意：支持大文件上传，文件块通过流传输。
//
// 并发安全：此方法可安全并发调用。
func (h *SandboxHandler) UploadFile(stream pb.SandboxService_UploadFileServer) error {
	var req *pb.UploadFileRequest
	content := make([]byte, 0)

	// Step 1: 接收所有文件块
	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return status.Errorf(codes.Internal, "接收文件失败: %v", err)
		}

		// 保存第一个消息的元数据
		if req == nil {
			req = &pb.UploadFileRequest{
				SandboxId: msg.SandboxId,
				FilePath:  msg.FilePath,
			}
		}
		content = append(content, msg.Chunk...)
	}

	// Step 2: 验证沙箱存在
	inst, ok := h.pool.GetSandbox(req.SandboxId)
	if !ok {
		return status.Errorf(codes.NotFound, "沙箱不存在")
	}

	// Step 3: 写入文件
	if err := h.container.WriteFileToContainer(context.Background(), inst.ContainerID, req.FilePath, content); err != nil {
		return status.Errorf(codes.Internal, "上传文件失败: %v", err)
	}

	// Step 4: 返回结果
	return stream.SendAndClose(&pb.UploadFileResponse{FilePath: req.FilePath, TotalBytes: int64(len(content))})
}

// DownloadFile 从沙箱下载文件（流式）。
//
// 参数说明：
//   - req: 下载请求，包含沙箱 ID 和文件路径
//   - stream: 服务端流，发送文件块
//
// 返回值：下载失败时返回错误。
//
// 下载流程：
//  1. 从容器读取文件内容
//  2. 分块发送（每块 1MB）
//
// 注意：支持大文件下载，通过流传输避免内存溢出。
//
// 并发安全：此方法可安全并发调用。
func (h *SandboxHandler) DownloadFile(req *pb.DownloadFileRequest, stream pb.SandboxService_DownloadFileServer) error {
	inst, ok := h.pool.GetSandbox(req.SandboxId)
	if !ok {
		return status.Errorf(codes.NotFound, "沙箱不存在")
	}

	// Step 1: 读取文件内容
	content, err := h.container.ReadFileFromContainer(context.Background(), inst.ContainerID, req.FilePath)
	if err != nil {
		return status.Errorf(codes.Internal, "读取文件失败: %v", err)
	}

	// Step 2: 分块发送
	chunkSize := 1024 * 1024 // 1MB
	for i := 0; i < len(content); i += chunkSize {
		end := i + chunkSize
		if end > len(content) {
			end = len(content)
		}
		if err := stream.Send(&pb.DownloadFileResponse{Chunk: content[i:end]}); err != nil {
			return status.Errorf(codes.Internal, "发送文件失败: %v", err)
		}
	}

	return nil
}

// InstallPackage 在沙箱中安装依赖包。
//
// 参数说明：
//   - req: 安装请求，包含沙箱 ID、语言、包名
//   - stream: 服务端流，返回安装输出
//
// 返回值：安装失败时返回错误。
//
// 支持的包管理器：
//   - Python: pip
//   - JavaScript: npm
//   - Go: go get
//   - Ruby: gem
//
// 并发安全：此方法可安全并发调用。
func (h *SandboxHandler) InstallPackage(req *pb.InstallPackageRequest, stream pb.SandboxService_InstallPackageServer) error {
	inst, ok := h.pool.GetSandbox(req.SandboxId)
	if !ok {
		return status.Errorf(codes.NotFound, "沙箱不存在")
	}

	// Step 1: 获取语言模板
	lang := languageToString(req.Language)
	tmpl, ok := h.template.GetTemplate(lang)
	if !ok {
		return status.Errorf(codes.InvalidArgument, "不支持的语言: %s", lang)
	}

	// Step 2: 检查是否支持包管理
	if tmpl.InstallCmd == "" {
		return status.Errorf(codes.Unimplemented, "该语言不支持包管理")
	}

	// Step 3: 执行安装命令
	cmd := []string{"sh", "-c", fmt.Sprintf("%s %s", tmpl.InstallCmd, req.PackageName)}
	stdout, stderr, exitCode, err := h.container.ExecInContainer(stream.Context(), inst.ContainerID, cmd)

	if err != nil {
		return stream.Send(&pb.InstallPackageResponse{
			Success: false,
			Error:   fmt.Sprintf("执行失败: %v", err),
		})
	}

	// Step 4: 检查安装结果
	if exitCode != 0 {
		return stream.Send(&pb.InstallPackageResponse{
			Success: false,
			Error:   fmt.Sprintf("安装失败 (exit code %d): %s", exitCode, stderr),
		})
	}

	return stream.Send(&pb.InstallPackageResponse{
		Success: true,
		Data:    []byte(stdout),
	})
}

// SetEnvVars 设置沙箱的环境变量。
//
// 参数说明：
//   - ctx: 上下文
//   - req: 设置请求，包含沙箱 ID 和环境变量
//
// 返回值：
//   - *pb.SetEnvVarsResponse: 设置结果
//   - error: 设置失败时返回错误
//
// 注意：当前实现为占位符，仅验证沙箱存在。
func (h *SandboxHandler) SetEnvVars(ctx context.Context, req *pb.SetEnvVarsRequest) (*pb.SetEnvVarsResponse, error) {
	_, ok := h.pool.GetSandbox(req.SandboxId)
	if !ok {
		return nil, status.Errorf(codes.NotFound, "沙箱不存在")
	}

	return &pb.SetEnvVarsResponse{Success: true}, nil
}

// RunBash 在沙箱中执行 Bash 命令。
//
// 参数说明：
//   - req: 执行请求，包含沙箱 ID 和命令
//   - stream: 服务端流，返回命令输出
//
// 返回值：执行失败时返回错误。
//
// 安全提示：此方法允许执行任意 Shell 命令，应在安全隔离的容器中运行。
//
// 并发安全：此方法可安全并发调用。
func (h *SandboxHandler) RunBash(req *pb.RunBashRequest, stream pb.SandboxService_RunBashServer) error {
	inst, ok := h.pool.GetSandbox(req.SandboxId)
	if !ok {
		return status.Errorf(codes.NotFound, "沙箱不存在")
	}

	// 执行命令
	cmd := []string{"bash", "-c", req.Command}
	stdout, stderr, exitCode, err := h.container.ExecInContainer(context.Background(), inst.ContainerID, cmd)
	if err != nil {
		return status.Errorf(codes.Internal, "执行失败: %v", err)
	}

	// 合并输出
	output := stdout
	if stderr != "" {
		output += "\n" + stderr
	}

	// 返回结果
	stream.Send(&pb.RunBashResponse{
		StreamType: pb.StreamType_STREAM_TYPE_STDOUT,
		Data:       []byte(output),
		ExitCode:   int32(exitCode),
	})

	return nil
}

// HealthCheck 健康检查接口。
//
// 参数说明：
//   - ctx: 上下文
//   - req: 健康检查请求
//
// 返回值：
//   - *pb.HealthCheckResponse: 服务状态
//   - error: 服务不可用时返回错误
//
// 用途：供负载均衡器或监控系统检查服务健康状态。
func (h *SandboxHandler) HealthCheck(ctx context.Context, req *pb.HealthCheckRequest) (*pb.HealthCheckResponse, error) {
	return &pb.HealthCheckResponse{
		Status: pb.HealthCheckResponse_SERVING,
	}, nil
}

// containerStateToProto 将容器状态转换为 protobuf 枚举。
//
// 参数说明：
//   - state: 内部容器状态
//
// 返回值：protobuf 状态枚举。
func containerStateToProto(state model.ContainerState) pb.SandboxStatus {
	switch state {
	case model.ContainerStateHotPool:
		return pb.SandboxStatus_SANDBOX_STATUS_IDLE
	case model.ContainerStateRunning:
		return pb.SandboxStatus_SANDBOX_STATUS_RUNNING
	case model.ContainerStateIdle:
		return pb.SandboxStatus_SANDBOX_STATUS_IDLE
	case model.ContainerStateCooling:
		return pb.SandboxStatus_SANDBOX_STATUS_COOLING
	case model.ContainerStateDestroyed:
		return pb.SandboxStatus_SANDBOX_STATUS_DESTROYED
	default:
		return pb.SandboxStatus_SANDBOX_STATUS_UNSPECIFIED
	}
}

// protoToContainerState 将 protobuf 枚举转换为容器状态。
//
// 参数说明：
//   - status: protobuf 状态枚举
//
// 返回值：内部容器状态。
func protoToContainerState(status pb.SandboxStatus) model.ContainerState {
	switch status {
	case pb.SandboxStatus_SANDBOX_STATUS_RUNNING:
		return model.ContainerStateRunning
	case pb.SandboxStatus_SANDBOX_STATUS_IDLE:
		return model.ContainerStateIdle
	case pb.SandboxStatus_SANDBOX_STATUS_COOLING:
		return model.ContainerStateCooling
	case pb.SandboxStatus_SANDBOX_STATUS_DESTROYED:
		return model.ContainerStateDestroyed
	default:
		return ""
	}
}
