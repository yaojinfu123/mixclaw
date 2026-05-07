package gen

// 此文件由 proto/sandbox.proto 手动生成
// 当 protoc 可用时，请运行: make proto 重新生成

import (
	context "context"

	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

// SandboxServiceServer 沙箱服务接口（16个 gRPC 接口）
type SandboxServiceServer interface {
	CreateSandbox(context.Context, *CreateSandboxRequest) (*CreateSandboxResponse, error)
	GetSandboxStatus(context.Context, *GetSandboxStatusRequest) (*GetSandboxStatusResponse, error)
	ListSandboxes(context.Context, *ListSandboxesRequest) (*ListSandboxesResponse, error)
	DestroySandbox(context.Context, *DestroySandboxRequest) (*DestroySandboxResponse, error)
	ExecuteCode(*ExecuteCodeRequest, SandboxService_ExecuteCodeServer) error
	GetExecutionResult(context.Context, *GetExecutionResultRequest) (*GetExecutionResultResponse, error)
	ReadFile(context.Context, *ReadFileRequest) (*ReadFileResponse, error)
	WriteFile(context.Context, *WriteFileRequest) (*WriteFileResponse, error)
	ListFiles(context.Context, *ListFilesRequest) (*ListFilesResponse, error)
	UploadFile(SandboxService_UploadFileServer) error
	DownloadFile(*DownloadFileRequest, SandboxService_DownloadFileServer) error
	InstallPackage(*InstallPackageRequest, SandboxService_InstallPackageServer) error
	SetEnvVars(context.Context, *SetEnvVarsRequest) (*SetEnvVarsResponse, error)
	RunBash(*RunBashRequest, SandboxService_RunBashServer) error
	HealthCheck(context.Context, *HealthCheckRequest) (*HealthCheckResponse, error)
}

// UnimplementedSandboxServiceServer 未实现的服务端（用于向前兼容）
type UnimplementedSandboxServiceServer struct{}

func (UnimplementedSandboxServiceServer) CreateSandbox(context.Context, *CreateSandboxRequest) (*CreateSandboxResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method CreateSandbox not implemented")
}
func (UnimplementedSandboxServiceServer) GetSandboxStatus(context.Context, *GetSandboxStatusRequest) (*GetSandboxStatusResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method GetSandboxStatus not implemented")
}
func (UnimplementedSandboxServiceServer) ListSandboxes(context.Context, *ListSandboxesRequest) (*ListSandboxesResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method ListSandboxes not implemented")
}
func (UnimplementedSandboxServiceServer) DestroySandbox(context.Context, *DestroySandboxRequest) (*DestroySandboxResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method DestroySandbox not implemented")
}
func (UnimplementedSandboxServiceServer) ExecuteCode(*ExecuteCodeRequest, SandboxService_ExecuteCodeServer) error {
	return status.Error(codes.Unimplemented, "method ExecuteCode not implemented")
}
func (UnimplementedSandboxServiceServer) GetExecutionResult(context.Context, *GetExecutionResultRequest) (*GetExecutionResultResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method GetExecutionResult not implemented")
}
func (UnimplementedSandboxServiceServer) ReadFile(context.Context, *ReadFileRequest) (*ReadFileResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method ReadFile not implemented")
}
func (UnimplementedSandboxServiceServer) WriteFile(context.Context, *WriteFileRequest) (*WriteFileResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method WriteFile not implemented")
}
func (UnimplementedSandboxServiceServer) ListFiles(context.Context, *ListFilesRequest) (*ListFilesResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method ListFiles not implemented")
}
func (UnimplementedSandboxServiceServer) UploadFile(SandboxService_UploadFileServer) error {
	return status.Error(codes.Unimplemented, "method UploadFile not implemented")
}
func (UnimplementedSandboxServiceServer) DownloadFile(*DownloadFileRequest, SandboxService_DownloadFileServer) error {
	return status.Error(codes.Unimplemented, "method DownloadFile not implemented")
}
func (UnimplementedSandboxServiceServer) InstallPackage(*InstallPackageRequest, SandboxService_InstallPackageServer) error {
	return status.Error(codes.Unimplemented, "method InstallPackage not implemented")
}
func (UnimplementedSandboxServiceServer) SetEnvVars(context.Context, *SetEnvVarsRequest) (*SetEnvVarsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method SetEnvVars not implemented")
}
func (UnimplementedSandboxServiceServer) RunBash(*RunBashRequest, SandboxService_RunBashServer) error {
	return status.Error(codes.Unimplemented, "method RunBash not implemented")
}
func (UnimplementedSandboxServiceServer) HealthCheck(context.Context, *HealthCheckRequest) (*HealthCheckResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method HealthCheck not implemented")
}

// RegisterSandboxServiceServer 注册沙箱服务
func RegisterSandboxServiceServer(s grpc.ServiceRegistrar, srv SandboxServiceServer) {
	s.RegisterService(&SandboxService_ServiceDesc, srv)
}

// ========== 流式接口类型定义 ==========

// SandboxService_ExecuteCodeServer ExecuteCode 服务端流
type SandboxService_ExecuteCodeServer interface {
	Send(*ExecuteCodeResponse) error
	grpc.ServerStream
}

// SandboxService_UploadFileServer UploadFile 客户端流
type SandboxService_UploadFileServer interface {
	SendAndClose(*UploadFileResponse) error
	Recv() (*UploadFileRequest, error)
	grpc.ServerStream
}

// SandboxService_DownloadFileServer DownloadFile 服务端流
type SandboxService_DownloadFileServer interface {
	Send(*DownloadFileResponse) error
	grpc.ServerStream
}

// SandboxService_InstallPackageServer InstallPackage 服务端流
type SandboxService_InstallPackageServer interface {
	Send(*InstallPackageResponse) error
	grpc.ServerStream
}

// SandboxService_RunBashServer RunBash 服务端流
type SandboxService_RunBashServer interface {
	Send(*RunBashResponse) error
	grpc.ServerStream
}

// ========== 客户端接口 ==========

// SandboxServiceClient 沙箱服务客户端接口
type SandboxServiceClient interface {
	CreateSandbox(ctx context.Context, in *CreateSandboxRequest, opts ...grpc.CallOption) (*CreateSandboxResponse, error)
	GetSandboxStatus(ctx context.Context, in *GetSandboxStatusRequest, opts ...grpc.CallOption) (*GetSandboxStatusResponse, error)
	ListSandboxes(ctx context.Context, in *ListSandboxesRequest, opts ...grpc.CallOption) (*ListSandboxesResponse, error)
	DestroySandbox(ctx context.Context, in *DestroySandboxRequest, opts ...grpc.CallOption) (*DestroySandboxResponse, error)
	ExecuteCode(ctx context.Context, in *ExecuteCodeRequest, opts ...grpc.CallOption) (SandboxService_ExecuteCodeClient, error)
	GetExecutionResult(ctx context.Context, in *GetExecutionResultRequest, opts ...grpc.CallOption) (*GetExecutionResultResponse, error)
	ReadFile(ctx context.Context, in *ReadFileRequest, opts ...grpc.CallOption) (*ReadFileResponse, error)
	WriteFile(ctx context.Context, in *WriteFileRequest, opts ...grpc.CallOption) (*WriteFileResponse, error)
	ListFiles(ctx context.Context, in *ListFilesRequest, opts ...grpc.CallOption) (*ListFilesResponse, error)
	UploadFile(ctx context.Context, opts ...grpc.CallOption) (SandboxService_UploadFileClient, error)
	DownloadFile(ctx context.Context, in *DownloadFileRequest, opts ...grpc.CallOption) (SandboxService_DownloadFileClient, error)
	InstallPackage(ctx context.Context, in *InstallPackageRequest, opts ...grpc.CallOption) (SandboxService_InstallPackageClient, error)
	SetEnvVars(ctx context.Context, in *SetEnvVarsRequest, opts ...grpc.CallOption) (*SetEnvVarsResponse, error)
	RunBash(ctx context.Context, in *RunBashRequest, opts ...grpc.CallOption) (SandboxService_RunBashClient, error)
	HealthCheck(ctx context.Context, in *HealthCheckRequest, opts ...grpc.CallOption) (*HealthCheckResponse, error)
}

type sandboxServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewSandboxServiceClient(cc grpc.ClientConnInterface) SandboxServiceClient {
	return &sandboxServiceClient{cc}
}

func (c *sandboxServiceClient) CreateSandbox(ctx context.Context, in *CreateSandboxRequest, opts ...grpc.CallOption) (*CreateSandboxResponse, error) {
	out := new(CreateSandboxResponse)
	err := c.cc.Invoke(ctx, "/sandbox.SandboxService/CreateSandbox", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *sandboxServiceClient) GetSandboxStatus(ctx context.Context, in *GetSandboxStatusRequest, opts ...grpc.CallOption) (*GetSandboxStatusResponse, error) {
	out := new(GetSandboxStatusResponse)
	err := c.cc.Invoke(ctx, "/sandbox.SandboxService/GetSandboxStatus", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *sandboxServiceClient) ListSandboxes(ctx context.Context, in *ListSandboxesRequest, opts ...grpc.CallOption) (*ListSandboxesResponse, error) {
	out := new(ListSandboxesResponse)
	err := c.cc.Invoke(ctx, "/sandbox.SandboxService/ListSandboxes", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *sandboxServiceClient) DestroySandbox(ctx context.Context, in *DestroySandboxRequest, opts ...grpc.CallOption) (*DestroySandboxResponse, error) {
	out := new(DestroySandboxResponse)
	err := c.cc.Invoke(ctx, "/sandbox.SandboxService/DestroySandbox", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *sandboxServiceClient) ExecuteCode(ctx context.Context, in *ExecuteCodeRequest, opts ...grpc.CallOption) (SandboxService_ExecuteCodeClient, error) {
	stream, err := c.cc.NewStream(ctx, &SandboxService_ServiceDesc.Streams[0], "/sandbox.SandboxService/ExecuteCode", opts...)
	if err != nil {
		return nil, err
	}
	x := &sandboxServiceExecuteCodeClient{stream}
	if err := x.SendMsg(in); err != nil {
		return nil, err
	}
	return x, nil
}

type SandboxService_ExecuteCodeClient interface {
	Recv() (*ExecuteCodeResponse, error)
	grpc.ClientStream
}

type sandboxServiceExecuteCodeClient struct {
	grpc.ClientStream
}

func (x *sandboxServiceExecuteCodeClient) Recv() (*ExecuteCodeResponse, error) {
	m := new(ExecuteCodeResponse)
	if err := x.RecvMsg(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (c *sandboxServiceClient) GetExecutionResult(ctx context.Context, in *GetExecutionResultRequest, opts ...grpc.CallOption) (*GetExecutionResultResponse, error) {
	out := new(GetExecutionResultResponse)
	err := c.cc.Invoke(ctx, "/sandbox.SandboxService/GetExecutionResult", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *sandboxServiceClient) ReadFile(ctx context.Context, in *ReadFileRequest, opts ...grpc.CallOption) (*ReadFileResponse, error) {
	out := new(ReadFileResponse)
	err := c.cc.Invoke(ctx, "/sandbox.SandboxService/ReadFile", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *sandboxServiceClient) WriteFile(ctx context.Context, in *WriteFileRequest, opts ...grpc.CallOption) (*WriteFileResponse, error) {
	out := new(WriteFileResponse)
	err := c.cc.Invoke(ctx, "/sandbox.SandboxService/WriteFile", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *sandboxServiceClient) ListFiles(ctx context.Context, in *ListFilesRequest, opts ...grpc.CallOption) (*ListFilesResponse, error) {
	out := new(ListFilesResponse)
	err := c.cc.Invoke(ctx, "/sandbox.SandboxService/ListFiles", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *sandboxServiceClient) UploadFile(ctx context.Context, opts ...grpc.CallOption) (SandboxService_UploadFileClient, error) {
	stream, err := c.cc.NewStream(ctx, &SandboxService_ServiceDesc.Streams[1], "/sandbox.SandboxService/UploadFile", opts...)
	if err != nil {
		return nil, err
	}
	return &sandboxServiceUploadFileClient{stream}, nil
}

type SandboxService_UploadFileClient interface {
	Send(*UploadFileRequest) error
	CloseAndRecv() (*UploadFileResponse, error)
	grpc.ClientStream
}

type sandboxServiceUploadFileClient struct {
	grpc.ClientStream
}

func (x *sandboxServiceUploadFileClient) Send(m *UploadFileRequest) error {
	return x.SendMsg(m)
}

func (x *sandboxServiceUploadFileClient) CloseAndRecv() (*UploadFileResponse, error) {
	if err := x.CloseSend(); err != nil {
		return nil, err
	}
	m := new(UploadFileResponse)
	if err := x.RecvMsg(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (c *sandboxServiceClient) DownloadFile(ctx context.Context, in *DownloadFileRequest, opts ...grpc.CallOption) (SandboxService_DownloadFileClient, error) {
	stream, err := c.cc.NewStream(ctx, &SandboxService_ServiceDesc.Streams[2], "/sandbox.SandboxService/DownloadFile", opts...)
	if err != nil {
		return nil, err
	}
	x := &sandboxServiceDownloadFileClient{stream}
	if err := x.SendMsg(in); err != nil {
		return nil, err
	}
	return x, nil
}

type SandboxService_DownloadFileClient interface {
	Recv() (*DownloadFileResponse, error)
	grpc.ClientStream
}

type sandboxServiceDownloadFileClient struct {
	grpc.ClientStream
}

func (x *sandboxServiceDownloadFileClient) Recv() (*DownloadFileResponse, error) {
	m := new(DownloadFileResponse)
	if err := x.RecvMsg(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (c *sandboxServiceClient) InstallPackage(ctx context.Context, in *InstallPackageRequest, opts ...grpc.CallOption) (SandboxService_InstallPackageClient, error) {
	stream, err := c.cc.NewStream(ctx, &SandboxService_ServiceDesc.Streams[3], "/sandbox.SandboxService/InstallPackage", opts...)
	if err != nil {
		return nil, err
	}
	x := &sandboxServiceInstallPackageClient{stream}
	if err := x.SendMsg(in); err != nil {
		return nil, err
	}
	return x, nil
}

type SandboxService_InstallPackageClient interface {
	Recv() (*InstallPackageResponse, error)
	grpc.ClientStream
}

type sandboxServiceInstallPackageClient struct {
	grpc.ClientStream
}

func (x *sandboxServiceInstallPackageClient) Recv() (*InstallPackageResponse, error) {
	m := new(InstallPackageResponse)
	if err := x.RecvMsg(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (c *sandboxServiceClient) SetEnvVars(ctx context.Context, in *SetEnvVarsRequest, opts ...grpc.CallOption) (*SetEnvVarsResponse, error) {
	out := new(SetEnvVarsResponse)
	err := c.cc.Invoke(ctx, "/sandbox.SandboxService/SetEnvVars", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *sandboxServiceClient) RunBash(ctx context.Context, in *RunBashRequest, opts ...grpc.CallOption) (SandboxService_RunBashClient, error) {
	stream, err := c.cc.NewStream(ctx, &SandboxService_ServiceDesc.Streams[4], "/sandbox.SandboxService/RunBash", opts...)
	if err != nil {
		return nil, err
	}
	x := &sandboxServiceRunBashClient{stream}
	if err := x.SendMsg(in); err != nil {
		return nil, err
	}
	return x, nil
}

type SandboxService_RunBashClient interface {
	Recv() (*RunBashResponse, error)
	grpc.ClientStream
}

type sandboxServiceRunBashClient struct {
	grpc.ClientStream
}

func (x *sandboxServiceRunBashClient) Recv() (*RunBashResponse, error) {
	m := new(RunBashResponse)
	if err := x.RecvMsg(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (c *sandboxServiceClient) HealthCheck(ctx context.Context, in *HealthCheckRequest, opts ...grpc.CallOption) (*HealthCheckResponse, error) {
	out := new(HealthCheckResponse)
	err := c.cc.Invoke(ctx, "/sandbox.SandboxService/HealthCheck", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ========== 服务描述符 ==========

var SandboxService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "sandbox.SandboxService",
	HandlerType: (*SandboxServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "CreateSandbox", Handler: _SandboxService_CreateSandbox_Handler},
		{MethodName: "GetSandboxStatus", Handler: _SandboxService_GetSandboxStatus_Handler},
		{MethodName: "ListSandboxes", Handler: _SandboxService_ListSandboxes_Handler},
		{MethodName: "DestroySandbox", Handler: _SandboxService_DestroySandbox_Handler},
		{MethodName: "GetExecutionResult", Handler: _SandboxService_GetExecutionResult_Handler},
		{MethodName: "ReadFile", Handler: _SandboxService_ReadFile_Handler},
		{MethodName: "WriteFile", Handler: _SandboxService_WriteFile_Handler},
		{MethodName: "ListFiles", Handler: _SandboxService_ListFiles_Handler},
		{MethodName: "SetEnvVars", Handler: _SandboxService_SetEnvVars_Handler},
		{MethodName: "HealthCheck", Handler: _SandboxService_HealthCheck_Handler},
	},
	Streams: []grpc.StreamDesc{
		{StreamName: "ExecuteCode", ServerStreams: true, ClientStreams: false},
		{StreamName: "UploadFile", ServerStreams: false, ClientStreams: true},
		{StreamName: "DownloadFile", ServerStreams: true, ClientStreams: false},
		{StreamName: "InstallPackage", ServerStreams: true, ClientStreams: false},
		{StreamName: "RunBash", ServerStreams: true, ClientStreams: false},
	},
	Metadata: "sandbox.proto",
}

// Handler 函数占位（由 gRPC 框架调用）
func _SandboxService_CreateSandbox_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CreateSandboxRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/sandbox.SandboxService/CreateSandbox"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SandboxServiceServer).CreateSandbox(ctx, req.(*CreateSandboxRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SandboxService_GetSandboxStatus_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetSandboxStatusRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/sandbox.SandboxService/GetSandboxStatus"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SandboxServiceServer).GetSandboxStatus(ctx, req.(*GetSandboxStatusRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SandboxService_ListSandboxes_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ListSandboxesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/sandbox.SandboxService/ListSandboxes"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SandboxServiceServer).ListSandboxes(ctx, req.(*ListSandboxesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SandboxService_DestroySandbox_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DestroySandboxRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/sandbox.SandboxService/DestroySandbox"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SandboxServiceServer).DestroySandbox(ctx, req.(*DestroySandboxRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SandboxService_GetExecutionResult_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetExecutionResultRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/sandbox.SandboxService/GetExecutionResult"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SandboxServiceServer).GetExecutionResult(ctx, req.(*GetExecutionResultRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SandboxService_ReadFile_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ReadFileRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/sandbox.SandboxService/ReadFile"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SandboxServiceServer).ReadFile(ctx, req.(*ReadFileRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SandboxService_WriteFile_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(WriteFileRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/sandbox.SandboxService/WriteFile"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SandboxServiceServer).WriteFile(ctx, req.(*WriteFileRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SandboxService_ListFiles_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ListFilesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/sandbox.SandboxService/ListFiles"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SandboxServiceServer).ListFiles(ctx, req.(*ListFilesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SandboxService_SetEnvVars_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SetEnvVarsRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/sandbox.SandboxService/SetEnvVars"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SandboxServiceServer).SetEnvVars(ctx, req.(*SetEnvVarsRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SandboxService_HealthCheck_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(HealthCheckRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/sandbox.SandboxService/HealthCheck"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SandboxServiceServer).HealthCheck(ctx, req.(*HealthCheckRequest))
	}
	return interceptor(ctx, in, info, handler)
}
