// Package sandbox 提供沙箱服务的核心实现，包括容器生命周期管理、容器池管理、
// 会话管理、代码执行、文件操作等功能。
//
// 架构设计：
//   - ContainerManager: 负责单个容器的创建、销毁、命令执行等底层操作
//   - ContainerPool: 管理容器池，实现 L1/L2/L3 三级缓存策略
//   - SessionManager: 管理用户会话，支持会话隔离和过期清理
//   - TemplateManager: 管理不同编程语言的执行模板
//   - MonitorManager: 提供 Prometheus 指标收集和监控
//
// 并发安全：
//   - ContainerManager 的方法不修改共享状态，可安全并发调用
//   - ContainerPool 使用 sync.RWMutex 保护内部状态
//   - SessionManager 使用 sync.RWMutex 保护会话数据
package sandbox

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	pb "github.com/mixclaw/sandbox/gen"
	"github.com/mixclaw/sandbox/pkg/config"
	"github.com/mixclaw/sandbox/pkg/model"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/client"
)

// ContainerManager 容器生命周期管理器，负责与 Docker API 交互。
//
// 职责：
//   - 创建、启动、停止、销毁容器
//   - 在容器内执行命令
//   - 文件读写操作
//   - 容器状态检查
//
// 并发安全：所有方法不修改共享状态，可安全并发调用。
type ContainerManager struct {
	cli      *client.Client   // Docker API 客户端
	cfg      *config.Config   // 全局配置
	template *TemplateManager // 语言模板管理器
}

// NewContainerManager 创建容器管理器实例。
//
// 参数说明：
//   - cfg: 全局配置对象，包含 Docker 连接参数和安全策略
//   - tm: 语言模板管理器，用于获取不同语言的执行配置
//
// 返回值：
//   - *ContainerManager: 容器管理器实例
//   - error: 连接 Docker 失败时返回错误
//
// 初始化流程：
//  1. 创建 Docker API 客户端（自动协商 API 版本）
//  2. 发送 Ping 请求验证连接
//  3. 返回管理器实例
func NewContainerManager(cfg *config.Config, tm *TemplateManager) (*ContainerManager, error) {
	// Step 1: 创建 Docker 客户端
	// 使用 FromEnv 从环境变量读取配置，WithAPIVersionNegotiation 自动协商版本
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("创建 Docker 客户端失败: %w", err)
	}

	// Step 2: 验证 Docker 连接
	// 设置 5 秒超时，避免长时间阻塞
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = cli.Ping(ctx)
	if err != nil {
		return nil, fmt.Errorf("Docker 连接失败: %w", err)
	}

	log.Println("[ContainerManager] Docker 连接成功")

	return &ContainerManager{
		cli:      cli,
		cfg:      cfg,
		template: tm,
	}, nil
}

// GetDockerClient 获取底层 Docker 客户端。
//
// 用途：供其他需要直接操作 Docker API 的模块使用。
//
// 返回值：Docker 客户端实例，可用于高级操作如事件监听、镜像管理等。
//
// 注意：调用者需自行处理客户端的生命周期，不要关闭此客户端。
func (cm *ContainerManager) GetDockerClient() *client.Client {
	return cm.cli
}

// CreateContainer 创建并启动一个新的沙箱容器。
//
// 参数说明：
//   - ctx: 上下文，用于控制超时和取消
//   - inst: 容器实例模型，包含沙箱 ID、语言、环境变量等信息
//
// 返回值：
//   - error: 创建失败时返回错误
//
// 创建流程：
//  1. 根据语言获取执行模板（镜像、命令等）
//  2. 创建宿主机临时目录用于文件交换
//  3. 构建容器配置（资源限制、安全策略、标签等）
//  4. 调用 Docker API 创建容器
//  5. 启动容器并更新实例状态
//
// 安全策略：
//   - CPU 限制：由 cfg.Security.MaxCPUPerContainer 控制
//   - 内存限制：由 cfg.Security.MaxMemoryMB 控制
//   - 网络隔离：cfg.Security.NetworkDisabled 为 true 时禁用网络
//   - Seccomp：可选的安全配置文件
//
// 并发安全：此方法不修改共享状态，可安全并发调用。
func (cm *ContainerManager) CreateContainer(ctx context.Context, inst *model.ContainerInstance) error {
	// Step 1: 获取语言模板
	tmpl, ok := cm.template.GetTemplate(inst.Language)
	if !ok {
		return fmt.Errorf("不支持的语言: %s", inst.Language)
	}

	// Step 2: 创建临时目录
	// 路径格式：/tmp/mixclaw/{sandbox_id}
	tempDir := filepath.Join(os.TempDir(), "mixclaw", inst.SandboxID)
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return fmt.Errorf("创建临时目录失败: %w", err)
	}

	// Step 3: 构建环境变量列表
	envList := make([]string, 0, len(inst.EnvVars))
	for k, v := range inst.EnvVars {
		envList = append(envList, fmt.Sprintf("%s=%s", k, v))
	}

	// Step 4: 构建容器配置
	// 标签用于容器识别和管理，便于后续清理和监控
	containerConfig := &container.Config{
		Image:      tmpl.Image,
		Env:        envList,
		WorkingDir: cm.cfg.Docker.WorkDir,
		Tty:        false,
		OpenStdin:  false,
		Labels: map[string]string{
			"mixclaw.sandbox.id":   inst.SandboxID,
			"mixclaw.sandbox.lang": inst.Language,
			"mixclaw.sandbox.pool": fmt.Sprintf("L%d", inst.PoolLevel),
			"mixclaw.managed":      "true",
		},
	}

	// Step 5: 构建主机配置
	// 包含资源限制、挂载点、安全策略等
	hostConfig := &container.HostConfig{
		Resources: container.Resources{
			// NanoCPUs: CPU 核心数 * 1e9（纳秒级精度）
			NanoCPUs: int64(cm.cfg.Security.MaxCPUPerContainer) * 1e9,
			// Memory: 内存限制（字节）
			Memory: int64(cm.cfg.Security.MaxMemoryMB) * 1024 * 1024,
		},
		Mounts: []mount.Mount{
			{
				Type:   mount.TypeBind,
				Source: tempDir,
				Target: cm.cfg.Docker.WorkDir,
			},
		},
	}

	// Step 6: 应用安全策略
	// 网络隔离：禁用容器网络访问
	if cm.cfg.Security.NetworkDisabled {
		hostConfig.NetworkMode = container.NetworkMode("none")
	}

	// Seccomp 安全配置文件
	if cm.cfg.Security.SeccompProfile != "" {
		hostConfig.SecurityOpt = []string{"seccomp=" + cm.cfg.Security.SeccompProfile}
	}

	// Step 7: 创建容器
	// 容器名称格式：mixclaw-sb-{sandbox_id}
	name := fmt.Sprintf("%s-%s", cm.cfg.Docker.ContainerPrefix, inst.SandboxID)

	resp, err := cm.cli.ContainerCreate(ctx, containerConfig, hostConfig, nil, nil, name)
	if err != nil {
		return fmt.Errorf("创建容器失败: %w", err)
	}

	inst.ContainerID = resp.ID
	inst.SetState(model.ContainerStateCreating)

	// Step 8: 启动容器
	// 如果启动失败，清理已创建的容器
	if err := cm.cli.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		cm.cli.ContainerRemove(ctx, resp.ID, container.RemoveOptions{Force: true})
		return fmt.Errorf("启动容器失败: %w", err)
	}

	// Step 9: 更新实例状态
	inst.SetState(model.ContainerStateHotPool)
	inst.CreatedAt = time.Now()
	inst.LastActiveAt = time.Now()

	log.Printf("[ContainerManager] 容器创建成功: sandbox=%s container=%s image=%s",
		inst.SandboxID, resp.ID[:12], tmpl.Image)

	return nil
}

// StopContainer 停止正在运行的容器。
//
// 参数说明：
//   - ctx: 上下文，用于控制超时
//   - containerID: Docker 容器 ID
//
// 返回值：
//   - error: 停止失败时返回错误
//
// 停止策略：
//   - 发送 SIGTERM 信号
//   - 等待 10 秒让容器优雅退出
//   - 超时后发送 SIGKILL 强制终止
//
// 并发安全：此方法不修改共享状态，可安全并发调用。
func (cm *ContainerManager) StopContainer(ctx context.Context, containerID string) error {
	timeout := 10
	err := cm.cli.ContainerStop(ctx, containerID, container.StopOptions{Timeout: &timeout})
	if err != nil {
		return fmt.Errorf("停止容器失败: %w", err)
	}
	log.Printf("[ContainerManager] 容器已停止: %s", containerID[:12])
	return nil
}

// RemoveContainer 从 Docker 中移除容器。
//
// 参数说明：
//   - ctx: 上下文
//   - containerID: Docker 容器 ID
//
// 返回值：
//   - error: 移除失败时返回错误
//
// 移除策略：
//   - Force: 强制移除，即使容器正在运行
//   - RemoveVolumes: 同时移除关联的匿名卷
//
// 注意：此操作不可逆，容器数据将永久丢失。
//
// 并发安全：此方法不修改共享状态，可安全并发调用。
func (cm *ContainerManager) RemoveContainer(ctx context.Context, containerID string) error {
	err := cm.cli.ContainerRemove(ctx, containerID, container.RemoveOptions{
		Force:         true,
		RemoveVolumes: true,
	})
	if err != nil {
		return fmt.Errorf("移除容器失败: %w", err)
	}
	log.Printf("[ContainerManager] 容器已移除: %s", containerID[:12])
	return nil
}

// DestroyContainer 完整销毁容器，包括停止、移除和清理临时文件。
//
// 参数说明：
//   - ctx: 上下文
//   - inst: 容器实例模型
//
// 返回值：
//   - error: 销毁过程中的错误（部分失败也会继续执行）
//
// 销毁流程：
//  1. 停止容器（忽略错误，容器可能已停止）
//  2. 移除容器（忽略错误，容器可能已被移除）
//  3. 清理宿主机临时目录
//  4. 更新实例状态为 Destroyed
//
// 并发安全：此方法不修改共享状态，可安全并发调用。
func (cm *ContainerManager) DestroyContainer(ctx context.Context, inst *model.ContainerInstance) error {
	if inst.ContainerID == "" {
		return nil
	}

	// Step 1: 停止容器（忽略错误）
	_ = cm.StopContainer(ctx, inst.ContainerID)

	// Step 2: 移除容器（忽略错误）
	_ = cm.RemoveContainer(ctx, inst.ContainerID)

	// Step 3: 清理临时目录
	tempDir := filepath.Join(os.TempDir(), "mixclaw", inst.SandboxID)
	os.RemoveAll(tempDir)

	// Step 4: 更新状态
	now := time.Now()
	inst.DestroyedAt = &now
	inst.SetState(model.ContainerStateDestroyed)

	log.Printf("[ContainerManager] 容器已销毁: sandbox=%s", inst.SandboxID)
	return nil
}

// ExecInContainer 在容器内执行命令并等待完成。
//
// 参数说明：
//   - ctx: 上下文，用于控制执行超时
//   - containerID: Docker 容器 ID
//   - cmd: 要执行的命令及参数
//
// 返回值：
//   - stdout: 标准输出内容
//   - stderr: 标准错误内容
//   - exitCode: 命令退出码（0 表示成功）
//   - error: 执行过程中的错误
//
// 执行流程：
//  1. 创建执行实例（exec instance）
//  2. 附加到执行实例的输入输出流
//  3. 读取所有输出
//  4. 检查执行状态获取退出码
//
// 注意：此方法会阻塞直到命令执行完成，长时间运行的命令应使用 ExecInContainerStream。
//
// 并发安全：此方法不修改共享状态，可安全并发调用。
func (cm *ContainerManager) ExecInContainer(ctx context.Context, containerID string, cmd []string) (string, string, int, error) {
	// Step 1: 创建执行配置
	execConfig := types.ExecConfig{
		AttachStdout: true,
		AttachStderr: true,
		Cmd:          cmd,
		WorkingDir:   cm.cfg.Docker.WorkDir,
	}

	// Step 2: 创建执行实例
	execResp, err := cm.cli.ContainerExecCreate(ctx, containerID, execConfig)
	if err != nil {
		return "", "", -1, fmt.Errorf("创建执行实例失败: %w", err)
	}

	// Step 3: 附加到执行实例
	attachResp, err := cm.cli.ContainerExecAttach(ctx, execResp.ID, types.ExecStartCheck{})
	if err != nil {
		return "", "", -1, fmt.Errorf("附加执行实例失败: %w", err)
	}
	defer attachResp.Close()

	// Step 4: 读取输出
	output, err := io.ReadAll(attachResp.Reader)
	if err != nil {
		return "", "", -1, fmt.Errorf("读取执行输出失败: %w", err)
	}

	// Step 5: 获取退出码
	inspectCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	inspectResp, err := cm.cli.ContainerExecInspect(inspectCtx, execResp.ID)
	if err != nil {
		return string(output), "", 0, nil
	}

	return string(output), "", inspectResp.ExitCode, nil
}

// ExecInContainerStream 在容器内执行命令并返回流式连接。
//
// 参数说明：
//   - ctx: 上下文
//   - containerID: Docker 容器 ID
//   - cmd: 要执行的命令及参数
//
// 返回值：
//   - HijackedResponse: 劫持的 HTTP 连接，可用于读写流式数据
//   - execID: 执行实例 ID，用于后续检查状态
//   - error: 创建失败时的错误
//
// 用途：适用于需要实时输出或长时间运行的命令。
// 调用者负责关闭返回的连接。
//
// 并发安全：此方法不修改共享状态，可安全并发调用。
func (cm *ContainerManager) ExecInContainerStream(ctx context.Context, containerID string, cmd []string) (types.HijackedResponse, string, error) {
	execConfig := types.ExecConfig{
		AttachStdout: true,
		AttachStderr: true,
		Cmd:          cmd,
		WorkingDir:   cm.cfg.Docker.WorkDir,
	}

	execResp, err := cm.cli.ContainerExecCreate(ctx, containerID, execConfig)
	if err != nil {
		return types.HijackedResponse{}, "", fmt.Errorf("创建执行实例失败: %w", err)
	}

	attachResp, err := cm.cli.ContainerExecAttach(ctx, execResp.ID, types.ExecStartCheck{})
	if err != nil {
		return types.HijackedResponse{}, "", fmt.Errorf("附加执行实例失败: %w", err)
	}

	return attachResp, execResp.ID, nil
}

// WriteFileToContainer 写入文件到容器指定路径。
//
// 参数说明：
//   - ctx: 上下文
//   - containerID: Docker 容器 ID
//   - filePath: 容器内的目标文件路径
//   - content: 文件内容
//
// 返回值：
//   - error: 写入失败时返回错误
//
// 实现方式：
//  1. 在宿主机创建临时文件
//  2. 在容器内创建目标目录
//  3. 使用 cp 命令将文件复制到容器
//
// 注意：此方法通过临时文件中转，不适合大文件写入。
//
// 并发安全：此方法不修改共享状态，可安全并发调用。
func (cm *ContainerManager) WriteFileToContainer(ctx context.Context, containerID string, filePath string, content []byte) error {
	// Step 1: 创建临时文件
	tempFile := filepath.Join(os.TempDir(), "mixclaw", "upload", filepath.Base(filePath))
	if err := os.MkdirAll(filepath.Dir(tempFile), 0755); err != nil {
		return fmt.Errorf("创建临时文件目录失败: %w", err)
	}

	if err := os.WriteFile(tempFile, content, 0644); err != nil {
		return fmt.Errorf("写入临时文件失败: %w", err)
	}
	defer os.Remove(tempFile)

	// Step 2: 在容器内创建目录
	cmd := []string{"cp", "/tmp/upload/" + filepath.Base(filePath), filePath}
	_, _, exitCode, err := cm.ExecInContainer(ctx, containerID,
		[]string{"mkdir", "-p", filepath.Dir(filePath)})
	if err != nil || exitCode != 0 {
		return fmt.Errorf("创建容器目录失败: %w", err)
	}

	// Step 3: 复制文件到容器
	_, _, exitCode, err = cm.ExecInContainer(ctx, containerID, cmd)
	if err != nil || exitCode != 0 {
		return fmt.Errorf("复制文件到容器失败: %w", err)
	}

	return nil
}

// ReadFileFromContainer 从容器读取文件内容。
//
// 参数说明：
//   - ctx: 上下文
//   - containerID: Docker 容器 ID
//   - filePath: 容器内的文件路径
//
// 返回值：
//   - []byte: 文件内容
//   - error: 读取失败时返回错误
//
// 实现方式：使用 cat 命令读取文件内容。
//
// 并发安全：此方法不修改共享状态，可安全并发调用。
func (cm *ContainerManager) ReadFileFromContainer(ctx context.Context, containerID string, filePath string) ([]byte, error) {
	stdout, _, exitCode, err := cm.ExecInContainer(ctx, containerID,
		[]string{"cat", filePath})
	if err != nil {
		return nil, fmt.Errorf("读取容器文件失败: %w", err)
	}
	if exitCode != 0 {
		return nil, fmt.Errorf("文件不存在或无法读取: %s", filePath)
	}
	return []byte(stdout), nil
}

// ListDirInContainer 列出容器内的目录内容。
//
// 参数说明：
//   - ctx: 上下文
//   - containerID: Docker 容器 ID
//   - dirPath: 容器内的目录路径
//   - recursive: 是否递归列出子目录
//
// 返回值：
//   - []*pb.FileInfo: 文件信息列表
//   - error: 列出失败时返回错误
//
// 实现方式：
//   - 非递归：使用 ls -la 命令
//   - 递归：使用 find 命令（最大深度 3 层）
//
// 并发安全：此方法不修改共享状态，可安全并发调用。
func (cm *ContainerManager) ListDirInContainer(ctx context.Context, containerID string, dirPath string, recursive bool) ([]*pb.FileInfo, error) {
	// 构建命令
	cmd := []string{"ls", "-la", dirPath}
	if recursive {
		cmd = []string{"find", dirPath, "-maxdepth", "3", "-ls"}
	}

	stdout, _, exitCode, err := cm.ExecInContainer(ctx, containerID, cmd)
	if err != nil {
		return nil, fmt.Errorf("列出目录失败: %w", err)
	}
	if exitCode != 0 {
		return nil, fmt.Errorf("目录不存在或无法访问: %s", dirPath)
	}

	// 解析输出
	var files []*pb.FileInfo
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "total") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 9 {
			continue
		}

		isDir := strings.HasPrefix(parts[0], "d")
		name := parts[len(parts)-1]
		if name == "." || name == ".." {
			continue
		}

		files = append(files, &pb.FileInfo{
			Name:  name,
			Path:  filepath.Join(dirPath, name),
			IsDir: isDir,
		})
	}

	return files, nil
}

// IsContainerRunning 检查容器是否正在运行。
//
// 参数说明：
//   - ctx: 上下文
//   - containerID: Docker 容器 ID
//
// 返回值：
//   - bool: true 表示容器正在运行，false 表示已停止或不存在
//
// 并发安全：此方法不修改共享状态，可安全并发调用。
func (cm *ContainerManager) IsContainerRunning(ctx context.Context, containerID string) bool {
	resp, err := cm.cli.ContainerInspect(ctx, containerID)
	if err != nil {
		return false
	}
	return resp.State.Running
}

// Close 关闭 Docker 客户端连接。
//
// 返回值：关闭过程中的错误。
//
// 用途：在服务关闭时调用，释放资源。
func (cm *ContainerManager) Close() error {
	if cm.cli != nil {
		return cm.cli.Close()
	}
	return nil
}
