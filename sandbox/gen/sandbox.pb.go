package gen

// 此文件由 proto/sandbox.proto 手动生成
// 当 protoc 可用时，请运行: make proto 重新生成

import (
	"fmt"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	reflect "reflect"
	sync "sync"
)

// ========== 枚举类型 ==========

type SandboxStatus int32

const (
	SandboxStatus_SANDBOX_STATUS_UNSPECIFIED SandboxStatus = 0
	SandboxStatus_SANDBOX_STATUS_CREATING    SandboxStatus = 1
	SandboxStatus_SANDBOX_STATUS_RUNNING     SandboxStatus = 2
	SandboxStatus_SANDBOX_STATUS_IDLE        SandboxStatus = 3
	SandboxStatus_SANDBOX_STATUS_COOLING     SandboxStatus = 4
	SandboxStatus_SANDBOX_STATUS_DESTROYED   SandboxStatus = 5
	SandboxStatus_SANDBOX_STATUS_ERROR       SandboxStatus = 6
)

func (x SandboxStatus) Enum() *SandboxStatus {
	p := new(SandboxStatus)
	*p = x
	return p
}

func (SandboxStatus) Descriptor() protoreflect.EnumDescriptor { return nil }
func (x SandboxStatus) Number() protoreflect.EnumNumber       { return protoreflect.EnumNumber(x) }
func (SandboxStatus) EnumDescriptor() ([]byte, []int)         { return nil, nil }

type ExecutionStatus int32

const (
	ExecutionStatus_EXECUTION_STATUS_UNSPECIFIED ExecutionStatus = 0
	ExecutionStatus_EXECUTION_STATUS_PENDING     ExecutionStatus = 1
	ExecutionStatus_EXECUTION_STATUS_RUNNING     ExecutionStatus = 2
	ExecutionStatus_EXECUTION_STATUS_COMPLETED   ExecutionStatus = 3
	ExecutionStatus_EXECUTION_STATUS_FAILED      ExecutionStatus = 4
	ExecutionStatus_EXECUTION_STATUS_TIMEOUT     ExecutionStatus = 5
)

func (x ExecutionStatus) Enum() *ExecutionStatus {
	p := new(ExecutionStatus)
	*p = x
	return p
}

func (ExecutionStatus) Descriptor() protoreflect.EnumDescriptor { return nil }
func (x ExecutionStatus) Number() protoreflect.EnumNumber       { return protoreflect.EnumNumber(x) }
func (ExecutionStatus) EnumDescriptor() ([]byte, []int)         { return nil, nil }

type Language int32

const (
	Language_LANGUAGE_UNSPECIFIED Language = 0
	Language_LANGUAGE_PYTHON      Language = 1
	Language_LANGUAGE_JAVASCRIPT  Language = 2
	Language_LANGUAGE_TYPESCRIPT  Language = 3
	Language_LANGUAGE_GO          Language = 4
	Language_LANGUAGE_JAVA        Language = 5
	Language_LANGUAGE_RUST        Language = 6
	Language_LANGUAGE_CPP         Language = 7
	Language_LANGUAGE_PHP         Language = 8
	Language_LANGUAGE_RUBY        Language = 9
	Language_LANGUAGE_BASH        Language = 10
)

func (x Language) Enum() *Language {
	p := new(Language)
	*p = x
	return p
}

func (Language) Descriptor() protoreflect.EnumDescriptor { return nil }
func (x Language) Number() protoreflect.EnumNumber       { return protoreflect.EnumNumber(x) }
func (Language) EnumDescriptor() ([]byte, []int)         { return nil, nil }

type StreamType int32

const (
	StreamType_STREAM_TYPE_UNSPECIFIED StreamType = 0
	StreamType_STREAM_TYPE_STDOUT     StreamType = 1
	StreamType_STREAM_TYPE_STDERR     StreamType = 2
	StreamType_STREAM_TYPE_PROGRESS   StreamType = 3
	StreamType_STREAM_TYPE_ERROR      StreamType = 4
)

func (x StreamType) Enum() *StreamType {
	p := new(StreamType)
	*p = x
	return p
}

func (StreamType) Descriptor() protoreflect.EnumDescriptor { return nil }
func (x StreamType) Number() protoreflect.EnumNumber       { return protoreflect.EnumNumber(x) }
func (StreamType) EnumDescriptor() ([]byte, []int)         { return nil, nil }

// ========== 消息类型 ==========

type ResourceLimits struct {
	state         protoimpl.MessageState
	CpuLimit      int64  `protobuf:"varint,1,opt,name=cpu_limit,json=cpuLimit,proto3" json:"cpu_limit,omitempty"`
	MemoryLimitMb int64  `protobuf:"varint,2,opt,name=memory_limit_mb,json=memoryLimitMb,proto3" json:"memory_limit_mb,omitempty"`
	DiskLimitMb   int64  `protobuf:"varint,3,opt,name=disk_limit_mb,json=diskLimitMb,proto3" json:"disk_limit_mb,omitempty"`
	ExecutionTimeoutSec int64 `protobuf:"varint,4,opt,name=execution_timeout_sec,json=executionTimeoutSec,proto3" json:"execution_timeout_sec,omitempty"`
	NetworkDisabled bool  `protobuf:"varint,5,opt,name=network_disabled,json=networkDisabled,proto3" json:"network_disabled,omitempty"`
}

func (x *ResourceLimits) Reset()         { *x = ResourceLimits{} }
func (x *ResourceLimits) String() string { return fmt.Sprintf("%+v", *x) }
func (*ResourceLimits) ProtoMessage()    {}
func (x *ResourceLimits) GetCpuLimit() int64 {
	if x != nil { return x.CpuLimit }
	return 0
}
func (x *ResourceLimits) GetMemoryLimitMb() int64 {
	if x != nil { return x.MemoryLimitMb }
	return 0
}
func (x *ResourceLimits) GetDiskLimitMb() int64 {
	if x != nil { return x.DiskLimitMb }
	return 0
}
func (x *ResourceLimits) GetExecutionTimeoutSec() int64 {
	if x != nil { return x.ExecutionTimeoutSec }
	return 0
}
func (x *ResourceLimits) GetNetworkDisabled() bool {
	if x != nil { return x.NetworkDisabled }
	return false
}

type CreateSandboxRequest struct {
	state         protoimpl.MessageState
	Language      Language            `protobuf:"varint,1,opt,name=language,proto3,enum=sandbox.Language" json:"language,omitempty"`
	EnvVars       map[string]string   `protobuf:"bytes,2,rep,name=env_vars,json=envVars,proto3" json:"env_vars,omitempty" protobuf_key:"bytes,1,opt,name=key,proto3" protobuf_val:"bytes,2,opt,name=value,proto3"`
	ResourceLimits *ResourceLimits    `protobuf:"bytes,3,opt,name=resource_limits,json=resourceLimits,proto3" json:"resource_limits,omitempty"`
	SessionId     string              `protobuf:"bytes,4,opt,name=session_id,json=sessionId,proto3" json:"session_id,omitempty"`
	Metadata      map[string]string   `protobuf:"bytes,5,rep,name=metadata,proto3" json:"metadata,omitempty" protobuf_key:"bytes,1,opt,name=key,proto3" protobuf_val:"bytes,2,opt,name=value,proto3"`
}

func (x *CreateSandboxRequest) Reset()         { *x = CreateSandboxRequest{} }
func (x *CreateSandboxRequest) String() string { return fmt.Sprintf("%+v", *x) }
func (*CreateSandboxRequest) ProtoMessage()    {}
func (x *CreateSandboxRequest) GetLanguage() Language {
	if x != nil { return x.Language }
	return Language_LANGUAGE_UNSPECIFIED
}
func (x *CreateSandboxRequest) GetEnvVars() map[string]string {
	if x != nil { return x.EnvVars }
	return nil
}
func (x *CreateSandboxRequest) GetResourceLimits() *ResourceLimits {
	if x != nil { return x.ResourceLimits }
	return nil
}
func (x *CreateSandboxRequest) GetSessionId() string {
	if x != nil { return x.SessionId }
	return ""
}
func (x *CreateSandboxRequest) GetMetadata() map[string]string {
	if x != nil { return x.Metadata }
	return nil
}

type CreateSandboxResponse struct {
	state        protoimpl.MessageState
	SandboxId    string        `protobuf:"bytes,1,opt,name=sandbox_id,json=sandboxId,proto3" json:"sandbox_id,omitempty"`
	Status       SandboxStatus `protobuf:"varint,2,opt,name=status,proto3,enum=sandbox.SandboxStatus" json:"status,omitempty"`
	ContainerId  string        `protobuf:"bytes,3,opt,name=container_id,json=containerId,proto3" json:"container_id,omitempty"`
	CreatedAt    int64         `protobuf:"varint,4,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
	Error        string        `protobuf:"bytes,5,opt,name=error,proto3" json:"error,omitempty"`
}

func (x *CreateSandboxResponse) Reset()         { *x = CreateSandboxResponse{} }
func (x *CreateSandboxResponse) String() string { return fmt.Sprintf("%+v", *x) }
func (*CreateSandboxResponse) ProtoMessage()    {}
func (x *CreateSandboxResponse) GetSandboxId() string {
	if x != nil { return x.SandboxId }
	return ""
}
func (x *CreateSandboxResponse) GetStatus() SandboxStatus {
	if x != nil { return x.Status }
	return SandboxStatus_SANDBOX_STATUS_UNSPECIFIED
}
func (x *CreateSandboxResponse) GetContainerId() string {
	if x != nil { return x.ContainerId }
	return ""
}
func (x *CreateSandboxResponse) GetCreatedAt() int64 {
	if x != nil { return x.CreatedAt }
	return 0
}
func (x *CreateSandboxResponse) GetError() string {
	if x != nil { return x.Error }
	return ""
}

type GetSandboxStatusRequest struct {
	state     protoimpl.MessageState
	SandboxId string `protobuf:"bytes,1,opt,name=sandbox_id,json=sandboxId,proto3" json:"sandbox_id,omitempty"`
}

func (x *GetSandboxStatusRequest) Reset()         { *x = GetSandboxStatusRequest{} }
func (x *GetSandboxStatusRequest) String() string { return fmt.Sprintf("%+v", *x) }
func (*GetSandboxStatusRequest) ProtoMessage()    {}
func (x *GetSandboxStatusRequest) GetSandboxId() string {
	if x != nil { return x.SandboxId }
	return ""
}

type GetSandboxStatusResponse struct {
	state         protoimpl.MessageState
	SandboxId     string            `protobuf:"bytes,1,opt,name=sandbox_id,json=sandboxId,proto3" json:"sandbox_id,omitempty"`
	Status        SandboxStatus     `protobuf:"varint,2,opt,name=status,proto3,enum=sandbox.SandboxStatus" json:"status,omitempty"`
	Language      Language          `protobuf:"varint,3,opt,name=language,proto3,enum=sandbox.Language" json:"language,omitempty"`
	ResourceLimits *ResourceLimits  `protobuf:"bytes,4,opt,name=resource_limits,json=resourceLimits,proto3" json:"resource_limits,omitempty"`
	CreatedAt     int64             `protobuf:"varint,5,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
	LastActiveAt  int64             `protobuf:"varint,6,opt,name=last_active_at,json=lastActiveAt,proto3" json:"last_active_at,omitempty"`
	ContainerId   string            `protobuf:"bytes,7,opt,name=container_id,json=containerId,proto3" json:"container_id,omitempty"`
	SessionId     string            `protobuf:"bytes,8,opt,name=session_id,json=sessionId,proto3" json:"session_id,omitempty"`
	Metadata      map[string]string `protobuf:"bytes,9,rep,name=metadata,proto3" json:"metadata,omitempty"`
}

func (x *GetSandboxStatusResponse) Reset()         { *x = GetSandboxStatusResponse{} }
func (x *GetSandboxStatusResponse) String() string { return fmt.Sprintf("%+v", *x) }
func (*GetSandboxStatusResponse) ProtoMessage()    {}
func (x *GetSandboxStatusResponse) GetSandboxId() string {
	if x != nil { return x.SandboxId }
	return ""
}
func (x *GetSandboxStatusResponse) GetStatus() SandboxStatus {
	if x != nil { return x.Status }
	return SandboxStatus_SANDBOX_STATUS_UNSPECIFIED
}
func (x *GetSandboxStatusResponse) GetLanguage() Language {
	if x != nil { return x.Language }
	return Language_LANGUAGE_UNSPECIFIED
}
func (x *GetSandboxStatusResponse) GetResourceLimits() *ResourceLimits {
	if x != nil { return x.ResourceLimits }
	return nil
}
func (x *GetSandboxStatusResponse) GetCreatedAt() int64 {
	if x != nil { return x.CreatedAt }
	return 0
}
func (x *GetSandboxStatusResponse) GetLastActiveAt() int64 {
	if x != nil { return x.LastActiveAt }
	return 0
}
func (x *GetSandboxStatusResponse) GetContainerId() string {
	if x != nil { return x.ContainerId }
	return ""
}
func (x *GetSandboxStatusResponse) GetSessionId() string {
	if x != nil { return x.SessionId }
	return ""
}
func (x *GetSandboxStatusResponse) GetMetadata() map[string]string {
	if x != nil { return x.Metadata }
	return nil
}

type ListSandboxesRequest struct {
	state         protoimpl.MessageState
	FilterStatus  SandboxStatus `protobuf:"varint,1,opt,name=filter_status,json=filterStatus,proto3,enum=sandbox.SandboxStatus" json:"filter_status,omitempty"`
	FilterLanguage Language     `protobuf:"varint,2,opt,name=filter_language,json=filterLanguage,proto3,enum=sandbox.Language" json:"filter_language,omitempty"`
	PageSize      int32         `protobuf:"varint,3,opt,name=page_size,json=pageSize,proto3" json:"page_size,omitempty"`
	PageToken     string        `protobuf:"bytes,4,opt,name=page_token,json=pageToken,proto3" json:"page_token,omitempty"`
}

func (x *ListSandboxesRequest) Reset()         { *x = ListSandboxesRequest{} }
func (x *ListSandboxesRequest) String() string { return fmt.Sprintf("%+v", *x) }
func (*ListSandboxesRequest) ProtoMessage()    {}
func (x *ListSandboxesRequest) GetFilterStatus() SandboxStatus {
	if x != nil { return x.FilterStatus }
	return SandboxStatus_SANDBOX_STATUS_UNSPECIFIED
}
func (x *ListSandboxesRequest) GetFilterLanguage() Language {
	if x != nil { return x.FilterLanguage }
	return Language_LANGUAGE_UNSPECIFIED
}
func (x *ListSandboxesRequest) GetPageSize() int32 {
	if x != nil { return x.PageSize }
	return 0
}
func (x *ListSandboxesRequest) GetPageToken() string {
	if x != nil { return x.PageToken }
	return ""
}

type ListSandboxesResponse struct {
	state          protoimpl.MessageState
	Sandboxes      []*GetSandboxStatusResponse `protobuf:"bytes,1,rep,name=sandboxes,proto3" json:"sandboxes,omitempty"`
	TotalCount     int32                       `protobuf:"varint,2,opt,name=total_count,json=totalCount,proto3" json:"total_count,omitempty"`
	NextPageToken  string                      `protobuf:"bytes,3,opt,name=next_page_token,json=nextPageToken,proto3" json:"next_page_token,omitempty"`
}

func (x *ListSandboxesResponse) Reset()         { *x = ListSandboxesResponse{} }
func (x *ListSandboxesResponse) String() string { return fmt.Sprintf("%+v", *x) }
func (*ListSandboxesResponse) ProtoMessage()    {}
func (x *ListSandboxesResponse) GetSandboxes() []*GetSandboxStatusResponse {
	if x != nil { return x.Sandboxes }
	return nil
}
func (x *ListSandboxesResponse) GetTotalCount() int32 {
	if x != nil { return x.TotalCount }
	return 0
}
func (x *ListSandboxesResponse) GetNextPageToken() string {
	if x != nil { return x.NextPageToken }
	return ""
}

type DestroySandboxRequest struct {
	state     protoimpl.MessageState
	SandboxId string `protobuf:"bytes,1,opt,name=sandbox_id,json=sandboxId,proto3" json:"sandbox_id,omitempty"`
	Force     bool   `protobuf:"varint,2,opt,name=force,proto3" json:"force,omitempty"`
}

func (x *DestroySandboxRequest) Reset()         { *x = DestroySandboxRequest{} }
func (x *DestroySandboxRequest) String() string { return fmt.Sprintf("%+v", *x) }
func (*DestroySandboxRequest) ProtoMessage()    {}
func (x *DestroySandboxRequest) GetSandboxId() string {
	if x != nil { return x.SandboxId }
	return ""
}
func (x *DestroySandboxRequest) GetForce() bool {
	if x != nil { return x.Force }
	return false
}

type DestroySandboxResponse struct {
	state     protoimpl.MessageState
	SandboxId string `protobuf:"bytes,1,opt,name=sandbox_id,json=sandboxId,proto3" json:"sandbox_id,omitempty"`
	Success   bool   `protobuf:"varint,2,opt,name=success,proto3" json:"success,omitempty"`
	Error     string `protobuf:"bytes,3,opt,name=error,proto3" json:"error,omitempty"`
}

func (x *DestroySandboxResponse) Reset()         { *x = DestroySandboxResponse{} }
func (x *DestroySandboxResponse) String() string { return fmt.Sprintf("%+v", *x) }
func (*DestroySandboxResponse) ProtoMessage()    {}
func (x *DestroySandboxResponse) GetSandboxId() string {
	if x != nil { return x.SandboxId }
	return ""
}
func (x *DestroySandboxResponse) GetSuccess() bool {
	if x != nil { return x.Success }
	return false
}
func (x *DestroySandboxResponse) GetError() string {
	if x != nil { return x.Error }
	return ""
}

type ExecuteCodeRequest struct {
	state      protoimpl.MessageState
	SandboxId  string   `protobuf:"bytes,1,opt,name=sandbox_id,json=sandboxId,proto3" json:"sandbox_id,omitempty"`
	Code       string   `protobuf:"bytes,2,opt,name=code,proto3" json:"code,omitempty"`
	Language   Language `protobuf:"varint,3,opt,name=language,proto3,enum=sandbox.Language" json:"language,omitempty"`
	TimeoutSec int64    `protobuf:"varint,4,opt,name=timeout_sec,json=timeoutSec,proto3" json:"timeout_sec,omitempty"`
	SessionId  string   `protobuf:"bytes,5,opt,name=session_id,json=sessionId,proto3" json:"session_id,omitempty"`
}

func (x *ExecuteCodeRequest) Reset()         { *x = ExecuteCodeRequest{} }
func (x *ExecuteCodeRequest) String() string { return fmt.Sprintf("%+v", *x) }
func (*ExecuteCodeRequest) ProtoMessage()    {}
func (x *ExecuteCodeRequest) GetSandboxId() string {
	if x != nil { return x.SandboxId }
	return ""
}
func (x *ExecuteCodeRequest) GetCode() string {
	if x != nil { return x.Code }
	return ""
}
func (x *ExecuteCodeRequest) GetLanguage() Language {
	if x != nil { return x.Language }
	return Language_LANGUAGE_UNSPECIFIED
}
func (x *ExecuteCodeRequest) GetTimeoutSec() int64 {
	if x != nil { return x.TimeoutSec }
	return 0
}
func (x *ExecuteCodeRequest) GetSessionId() string {
	if x != nil { return x.SessionId }
	return ""
}

type ExecuteCodeResponse struct {
	state           protoimpl.MessageState
	StreamType      StreamType      `protobuf:"varint,1,opt,name=stream_type,json=streamType,proto3,enum=sandbox.StreamType" json:"stream_type,omitempty"`
	Data            []byte          `protobuf:"bytes,2,opt,name=data,proto3" json:"data,omitempty"`
	Status          ExecutionStatus `protobuf:"varint,3,opt,name=status,proto3,enum=sandbox.ExecutionStatus" json:"status,omitempty"`
	ExitCode        int32           `protobuf:"varint,4,opt,name=exit_code,json=exitCode,proto3" json:"exit_code,omitempty"`
	ExecutionTimeMs int64           `protobuf:"varint,5,opt,name=execution_time_ms,json=executionTimeMs,proto3" json:"execution_time_ms,omitempty"`
	Error           string          `protobuf:"bytes,6,opt,name=error,proto3" json:"error,omitempty"`
}

func (x *ExecuteCodeResponse) Reset()         { *x = ExecuteCodeResponse{} }
func (x *ExecuteCodeResponse) String() string { return fmt.Sprintf("%+v", *x) }
func (*ExecuteCodeResponse) ProtoMessage()    {}
func (x *ExecuteCodeResponse) GetStreamType() StreamType {
	if x != nil { return x.StreamType }
	return StreamType_STREAM_TYPE_UNSPECIFIED
}
func (x *ExecuteCodeResponse) GetData() []byte {
	if x != nil { return x.Data }
	return nil
}
func (x *ExecuteCodeResponse) GetStatus() ExecutionStatus {
	if x != nil { return x.Status }
	return ExecutionStatus_EXECUTION_STATUS_UNSPECIFIED
}
func (x *ExecuteCodeResponse) GetExitCode() int32 {
	if x != nil { return x.ExitCode }
	return 0
}
func (x *ExecuteCodeResponse) GetExecutionTimeMs() int64 {
	if x != nil { return x.ExecutionTimeMs }
	return 0
}
func (x *ExecuteCodeResponse) GetError() string {
	if x != nil { return x.Error }
	return ""
}

type GetExecutionResultRequest struct {
	state        protoimpl.MessageState
	ExecutionId  string `protobuf:"bytes,1,opt,name=execution_id,json=executionId,proto3" json:"execution_id,omitempty"`
	SandboxId    string `protobuf:"bytes,2,opt,name=sandbox_id,json=sandboxId,proto3" json:"sandbox_id,omitempty"`
}

func (x *GetExecutionResultRequest) Reset()         { *x = GetExecutionResultRequest{} }
func (x *GetExecutionResultRequest) String() string { return fmt.Sprintf("%+v", *x) }
func (*GetExecutionResultRequest) ProtoMessage()    {}
func (x *GetExecutionResultRequest) GetExecutionId() string {
	if x != nil { return x.ExecutionId }
	return ""
}
func (x *GetExecutionResultRequest) GetSandboxId() string {
	if x != nil { return x.SandboxId }
	return ""
}

type ExecutionResult struct {
	state           protoimpl.MessageState
	ExecutionId     string          `protobuf:"bytes,1,opt,name=execution_id,json=executionId,proto3" json:"execution_id,omitempty"`
	SandboxId       string          `protobuf:"bytes,2,opt,name=sandbox_id,json=sandboxId,proto3" json:"sandbox_id,omitempty"`
	Status          ExecutionStatus `protobuf:"varint,3,opt,name=status,proto3,enum=sandbox.ExecutionStatus" json:"status,omitempty"`
	ExitCode        int32           `protobuf:"varint,4,opt,name=exit_code,json=exitCode,proto3" json:"exit_code,omitempty"`
	Stdout          string          `protobuf:"bytes,5,opt,name=stdout,proto3" json:"stdout,omitempty"`
	Stderr          string          `protobuf:"bytes,6,opt,name=stderr,proto3" json:"stderr,omitempty"`
	ExecutionTimeMs int64           `protobuf:"varint,7,opt,name=execution_time_ms,json=executionTimeMs,proto3" json:"execution_time_ms,omitempty"`
	CreatedAt       int64           `protobuf:"varint,8,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
	CompletedAt     int64           `protobuf:"varint,9,opt,name=completed_at,json=completedAt,proto3" json:"completed_at,omitempty"`
	Error           string          `protobuf:"bytes,10,opt,name=error,proto3" json:"error,omitempty"`
}

func (x *ExecutionResult) Reset()         { *x = ExecutionResult{} }
func (x *ExecutionResult) String() string { return fmt.Sprintf("%+v", *x) }
func (*ExecutionResult) ProtoMessage()    {}
func (x *ExecutionResult) GetExecutionId() string {
	if x != nil { return x.ExecutionId }
	return ""
}
func (x *ExecutionResult) GetSandboxId() string {
	if x != nil { return x.SandboxId }
	return ""
}
func (x *ExecutionResult) GetStatus() ExecutionStatus {
	if x != nil { return x.Status }
	return ExecutionStatus_EXECUTION_STATUS_UNSPECIFIED
}
func (x *ExecutionResult) GetExitCode() int32 {
	if x != nil { return x.ExitCode }
	return 0
}
func (x *ExecutionResult) GetStdout() string {
	if x != nil { return x.Stdout }
	return ""
}
func (x *ExecutionResult) GetStderr() string {
	if x != nil { return x.Stderr }
	return ""
}
func (x *ExecutionResult) GetExecutionTimeMs() int64 {
	if x != nil { return x.ExecutionTimeMs }
	return 0
}
func (x *ExecutionResult) GetCreatedAt() int64 {
	if x != nil { return x.CreatedAt }
	return 0
}
func (x *ExecutionResult) GetCompletedAt() int64 {
	if x != nil { return x.CompletedAt }
	return 0
}
func (x *ExecutionResult) GetError() string {
	if x != nil { return x.Error }
	return ""
}

type GetExecutionResultResponse struct {
	state  protoimpl.MessageState
	Result *ExecutionResult `protobuf:"bytes,1,opt,name=result,proto3" json:"result,omitempty"`
	Error  string           `protobuf:"bytes,2,opt,name=error,proto3" json:"error,omitempty"`
}

func (x *GetExecutionResultResponse) Reset()         { *x = GetExecutionResultResponse{} }
func (x *GetExecutionResultResponse) String() string { return fmt.Sprintf("%+v", *x) }
func (*GetExecutionResultResponse) ProtoMessage()    {}
func (x *GetExecutionResultResponse) GetResult() *ExecutionResult {
	if x != nil { return x.Result }
	return nil
}
func (x *GetExecutionResultResponse) GetError() string {
	if x != nil { return x.Error }
	return ""
}

type ReadFileRequest struct {
	state     protoimpl.MessageState
	SandboxId string `protobuf:"bytes,1,opt,name=sandbox_id,json=sandboxId,proto3" json:"sandbox_id,omitempty"`
	FilePath  string `protobuf:"bytes,2,opt,name=file_path,json=filePath,proto3" json:"file_path,omitempty"`
	Offset    int64  `protobuf:"varint,3,opt,name=offset,proto3" json:"offset,omitempty"`
	Limit     int64  `protobuf:"varint,4,opt,name=limit,proto3" json:"limit,omitempty"`
}

func (x *ReadFileRequest) Reset()         { *x = ReadFileRequest{} }
func (x *ReadFileRequest) String() string { return fmt.Sprintf("%+v", *x) }
func (*ReadFileRequest) ProtoMessage()    {}
func (x *ReadFileRequest) GetSandboxId() string { if x != nil { return x.SandboxId }; return "" }
func (x *ReadFileRequest) GetFilePath() string  { if x != nil { return x.FilePath }; return "" }
func (x *ReadFileRequest) GetOffset() int64     { if x != nil { return x.Offset }; return 0 }
func (x *ReadFileRequest) GetLimit() int64      { if x != nil { return x.Limit }; return 0 }

type ReadFileResponse struct {
	state      protoimpl.MessageState
	Content    []byte `protobuf:"bytes,1,opt,name=content,proto3" json:"content,omitempty"`
	FilePath   string `protobuf:"bytes,2,opt,name=file_path,json=filePath,proto3" json:"file_path,omitempty"`
	TotalSize  int64  `protobuf:"varint,3,opt,name=total_size,json=totalSize,proto3" json:"total_size,omitempty"`
	Truncated  bool   `protobuf:"varint,4,opt,name=truncated,proto3" json:"truncated,omitempty"`
	Error      string `protobuf:"bytes,5,opt,name=error,proto3" json:"error,omitempty"`
}

func (x *ReadFileResponse) Reset()         { *x = ReadFileResponse{} }
func (x *ReadFileResponse) String() string { return fmt.Sprintf("%+v", *x) }
func (*ReadFileResponse) ProtoMessage()    {}
func (x *ReadFileResponse) GetContent() []byte  { if x != nil { return x.Content }; return nil }
func (x *ReadFileResponse) GetFilePath() string { if x != nil { return x.FilePath }; return "" }
func (x *ReadFileResponse) GetTotalSize() int64 { if x != nil { return x.TotalSize }; return 0 }
func (x *ReadFileResponse) GetTruncated() bool  { if x != nil { return x.Truncated }; return false }
func (x *ReadFileResponse) GetError() string    { if x != nil { return x.Error }; return "" }

type WriteFileRequest struct {
	state     protoimpl.MessageState
	SandboxId string `protobuf:"bytes,1,opt,name=sandbox_id,json=sandboxId,proto3" json:"sandbox_id,omitempty"`
	FilePath  string `protobuf:"bytes,2,opt,name=file_path,json=filePath,proto3" json:"file_path,omitempty"`
	Content   []byte `protobuf:"bytes,3,opt,name=content,proto3" json:"content,omitempty"`
	Append    bool   `protobuf:"varint,4,opt,name=append,proto3" json:"append,omitempty"`
	Mode      int32  `protobuf:"varint,5,opt,name=mode,proto3" json:"mode,omitempty"`
}

func (x *WriteFileRequest) Reset()         { *x = WriteFileRequest{} }
func (x *WriteFileRequest) String() string { return fmt.Sprintf("%+v", *x) }
func (*WriteFileRequest) ProtoMessage()    {}
func (x *WriteFileRequest) GetSandboxId() string { if x != nil { return x.SandboxId }; return "" }
func (x *WriteFileRequest) GetFilePath() string  { if x != nil { return x.FilePath }; return "" }
func (x *WriteFileRequest) GetContent() []byte   { if x != nil { return x.Content }; return nil }
func (x *WriteFileRequest) GetAppend() bool      { if x != nil { return x.Append }; return false }
func (x *WriteFileRequest) GetMode() int32       { if x != nil { return x.Mode }; return 0 }

type WriteFileResponse struct {
	state        protoimpl.MessageState
	FilePath     string `protobuf:"bytes,1,opt,name=file_path,json=filePath,proto3" json:"file_path,omitempty"`
	BytesWritten int64  `protobuf:"varint,2,opt,name=bytes_written,json=bytesWritten,proto3" json:"bytes_written,omitempty"`
	Error        string `protobuf:"bytes,3,opt,name=error,proto3" json:"error,omitempty"`
}

func (x *WriteFileResponse) Reset()         { *x = WriteFileResponse{} }
func (x *WriteFileResponse) String() string { return fmt.Sprintf("%+v", *x) }
func (*WriteFileResponse) ProtoMessage()    {}
func (x *WriteFileResponse) GetFilePath() string     { if x != nil { return x.FilePath }; return "" }
func (x *WriteFileResponse) GetBytesWritten() int64  { if x != nil { return x.BytesWritten }; return 0 }
func (x *WriteFileResponse) GetError() string        { if x != nil { return x.Error }; return "" }

type ListFilesRequest struct {
	state     protoimpl.MessageState
	SandboxId string `protobuf:"bytes,1,opt,name=sandbox_id,json=sandboxId,proto3" json:"sandbox_id,omitempty"`
	DirPath   string `protobuf:"bytes,2,opt,name=dir_path,json=dirPath,proto3" json:"dir_path,omitempty"`
	Recursive bool   `protobuf:"varint,3,opt,name=recursive,proto3" json:"recursive,omitempty"`
}

func (x *ListFilesRequest) Reset()         { *x = ListFilesRequest{} }
func (x *ListFilesRequest) String() string { return fmt.Sprintf("%+v", *x) }
func (*ListFilesRequest) ProtoMessage()    {}
func (x *ListFilesRequest) GetSandboxId() string { if x != nil { return x.SandboxId }; return "" }
func (x *ListFilesRequest) GetDirPath() string   { if x != nil { return x.DirPath }; return "" }
func (x *ListFilesRequest) GetRecursive() bool   { if x != nil { return x.Recursive }; return false }

type FileInfo struct {
	state       protoimpl.MessageState
	Name        string `protobuf:"bytes,1,opt,name=name,proto3" json:"name,omitempty"`
	Path        string `protobuf:"bytes,2,opt,name=path,proto3" json:"path,omitempty"`
	IsDir       bool   `protobuf:"varint,3,opt,name=is_dir,json=isDir,proto3" json:"is_dir,omitempty"`
	Size        int64  `protobuf:"varint,4,opt,name=size,proto3" json:"size,omitempty"`
	ModifiedAt  int64  `protobuf:"varint,5,opt,name=modified_at,json=modifiedAt,proto3" json:"modified_at,omitempty"`
	Mode        int32  `protobuf:"varint,6,opt,name=mode,proto3" json:"mode,omitempty"`
}

func (x *FileInfo) Reset()         { *x = FileInfo{} }
func (x *FileInfo) String() string { return fmt.Sprintf("%+v", *x) }
func (*FileInfo) ProtoMessage()    {}
func (x *FileInfo) GetName() string       { if x != nil { return x.Name }; return "" }
func (x *FileInfo) GetPath() string       { if x != nil { return x.Path }; return "" }
func (x *FileInfo) GetIsDir() bool        { if x != nil { return x.IsDir }; return false }
func (x *FileInfo) GetSize() int64        { if x != nil { return x.Size }; return 0 }
func (x *FileInfo) GetModifiedAt() int64  { if x != nil { return x.ModifiedAt }; return 0 }
func (x *FileInfo) GetMode() int32        { if x != nil { return x.Mode }; return 0 }

type ListFilesResponse struct {
	state   protoimpl.MessageState
	Files   []*FileInfo `protobuf:"bytes,1,rep,name=files,proto3" json:"files,omitempty"`
	DirPath string      `protobuf:"bytes,2,opt,name=dir_path,json=dirPath,proto3" json:"dir_path,omitempty"`
	Error   string      `protobuf:"bytes,3,opt,name=error,proto3" json:"error,omitempty"`
}

func (x *ListFilesResponse) Reset()         { *x = ListFilesResponse{} }
func (x *ListFilesResponse) String() string { return fmt.Sprintf("%+v", *x) }
func (*ListFilesResponse) ProtoMessage()    {}
func (x *ListFilesResponse) GetFiles() []*FileInfo { if x != nil { return x.Files }; return nil }
func (x *ListFilesResponse) GetDirPath() string    { if x != nil { return x.DirPath }; return "" }
func (x *ListFilesResponse) GetError() string      { if x != nil { return x.Error }; return "" }

type UploadFileRequest struct {
	state     protoimpl.MessageState
	SandboxId string `protobuf:"bytes,1,opt,name=sandbox_id,json=sandboxId,proto3" json:"sandbox_id,omitempty"`
	FilePath  string `protobuf:"bytes,2,opt,name=file_path,json=filePath,proto3" json:"file_path,omitempty"`
	Chunk     []byte `protobuf:"bytes,3,opt,name=chunk,proto3" json:"chunk,omitempty"`
	Offset    int64  `protobuf:"varint,4,opt,name=offset,proto3" json:"offset,omitempty"`
	IsLast    bool   `protobuf:"varint,5,opt,name=is_last,json=isLast,proto3" json:"is_last,omitempty"`
	Mode      int32  `protobuf:"varint,6,opt,name=mode,proto3" json:"mode,omitempty"`
}

func (x *UploadFileRequest) Reset()         { *x = UploadFileRequest{} }
func (x *UploadFileRequest) String() string { return fmt.Sprintf("%+v", *x) }
func (*UploadFileRequest) ProtoMessage()    {}
func (x *UploadFileRequest) GetSandboxId() string { if x != nil { return x.SandboxId }; return "" }
func (x *UploadFileRequest) GetFilePath() string  { if x != nil { return x.FilePath }; return "" }
func (x *UploadFileRequest) GetChunk() []byte     { if x != nil { return x.Chunk }; return nil }
func (x *UploadFileRequest) GetOffset() int64     { if x != nil { return x.Offset }; return 0 }
func (x *UploadFileRequest) GetIsLast() bool      { if x != nil { return x.IsLast }; return false }
func (x *UploadFileRequest) GetMode() int32       { if x != nil { return x.Mode }; return 0 }

type UploadFileResponse struct {
	state       protoimpl.MessageState
	FilePath    string `protobuf:"bytes,1,opt,name=file_path,json=filePath,proto3" json:"file_path,omitempty"`
	TotalBytes  int64  `protobuf:"varint,2,opt,name=total_bytes,json=totalBytes,proto3" json:"total_bytes,omitempty"`
	Error       string `protobuf:"bytes,3,opt,name=error,proto3" json:"error,omitempty"`
}

func (x *UploadFileResponse) Reset()         { *x = UploadFileResponse{} }
func (x *UploadFileResponse) String() string { return fmt.Sprintf("%+v", *x) }
func (*UploadFileResponse) ProtoMessage()    {}
func (x *UploadFileResponse) GetFilePath() string   { if x != nil { return x.FilePath }; return "" }
func (x *UploadFileResponse) GetTotalBytes() int64  { if x != nil { return x.TotalBytes }; return 0 }
func (x *UploadFileResponse) GetError() string      { if x != nil { return x.Error }; return "" }

type DownloadFileRequest struct {
	state      protoimpl.MessageState
	SandboxId  string `protobuf:"bytes,1,opt,name=sandbox_id,json=sandboxId,proto3" json:"sandbox_id,omitempty"`
	FilePath   string `protobuf:"bytes,2,opt,name=file_path,json=filePath,proto3" json:"file_path,omitempty"`
	Offset     int64  `protobuf:"varint,3,opt,name=offset,proto3" json:"offset,omitempty"`
	ChunkSize  int64  `protobuf:"varint,4,opt,name=chunk_size,json=chunkSize,proto3" json:"chunk_size,omitempty"`
}

func (x *DownloadFileRequest) Reset()         { *x = DownloadFileRequest{} }
func (x *DownloadFileRequest) String() string { return fmt.Sprintf("%+v", *x) }
func (*DownloadFileRequest) ProtoMessage()    {}
func (x *DownloadFileRequest) GetSandboxId() string { if x != nil { return x.SandboxId }; return "" }
func (x *DownloadFileRequest) GetFilePath() string  { if x != nil { return x.FilePath }; return "" }
func (x *DownloadFileRequest) GetOffset() int64     { if x != nil { return x.Offset }; return 0 }
func (x *DownloadFileRequest) GetChunkSize() int64  { if x != nil { return x.ChunkSize }; return 0 }

type DownloadFileResponse struct {
	state      protoimpl.MessageState
	Chunk      []byte `protobuf:"bytes,1,opt,name=chunk,proto3" json:"chunk,omitempty"`
	FilePath   string `protobuf:"bytes,2,opt,name=file_path,json=filePath,proto3" json:"file_path,omitempty"`
	Offset     int64  `protobuf:"varint,3,opt,name=offset,proto3" json:"offset,omitempty"`
	TotalSize  int64  `protobuf:"varint,4,opt,name=total_size,json=totalSize,proto3" json:"total_size,omitempty"`
	IsLast     bool   `protobuf:"varint,5,opt,name=is_last,json=isLast,proto3" json:"is_last,omitempty"`
	Error      string `protobuf:"bytes,6,opt,name=error,proto3" json:"error,omitempty"`
}

func (x *DownloadFileResponse) Reset()         { *x = DownloadFileResponse{} }
func (x *DownloadFileResponse) String() string { return fmt.Sprintf("%+v", *x) }
func (*DownloadFileResponse) ProtoMessage()    {}
func (x *DownloadFileResponse) GetChunk() []byte     { if x != nil { return x.Chunk }; return nil }
func (x *DownloadFileResponse) GetFilePath() string  { if x != nil { return x.FilePath }; return "" }
func (x *DownloadFileResponse) GetOffset() int64     { if x != nil { return x.Offset }; return 0 }
func (x *DownloadFileResponse) GetTotalSize() int64  { if x != nil { return x.TotalSize }; return 0 }
func (x *DownloadFileResponse) GetIsLast() bool      { if x != nil { return x.IsLast }; return false }
func (x *DownloadFileResponse) GetError() string     { if x != nil { return x.Error }; return "" }

type InstallPackageRequest struct {
	state       protoimpl.MessageState
	SandboxId   string   `protobuf:"bytes,1,opt,name=sandbox_id,json=sandboxId,proto3" json:"sandbox_id,omitempty"`
	PackageName string   `protobuf:"bytes,2,opt,name=package_name,json=packageName,proto3" json:"package_name,omitempty"`
	Language    Language `protobuf:"varint,3,opt,name=language,proto3,enum=sandbox.Language" json:"language,omitempty"`
	Version     string   `protobuf:"bytes,4,opt,name=version,proto3" json:"version,omitempty"`
}

func (x *InstallPackageRequest) Reset()         { *x = InstallPackageRequest{} }
func (x *InstallPackageRequest) String() string { return fmt.Sprintf("%+v", *x) }
func (*InstallPackageRequest) ProtoMessage()    {}
func (x *InstallPackageRequest) GetSandboxId() string { if x != nil { return x.SandboxId }; return "" }
func (x *InstallPackageRequest) GetPackageName() string { if x != nil { return x.PackageName }; return "" }
func (x *InstallPackageRequest) GetLanguage() Language {
	if x != nil { return x.Language }; return Language_LANGUAGE_UNSPECIFIED
}
func (x *InstallPackageRequest) GetVersion() string { if x != nil { return x.Version }; return "" }

type InstallPackageResponse struct {
	state      protoimpl.MessageState
	StreamType StreamType `protobuf:"varint,1,opt,name=stream_type,json=streamType,proto3,enum=sandbox.StreamType" json:"stream_type,omitempty"`
	Data       []byte     `protobuf:"bytes,2,opt,name=data,proto3" json:"data,omitempty"`
	Success    bool       `protobuf:"varint,3,opt,name=success,proto3" json:"success,omitempty"`
	Error      string     `protobuf:"bytes,4,opt,name=error,proto3" json:"error,omitempty"`
}

func (x *InstallPackageResponse) Reset()         { *x = InstallPackageResponse{} }
func (x *InstallPackageResponse) String() string { return fmt.Sprintf("%+v", *x) }
func (*InstallPackageResponse) ProtoMessage()    {}
func (x *InstallPackageResponse) GetStreamType() StreamType {
	if x != nil { return x.StreamType }; return StreamType_STREAM_TYPE_UNSPECIFIED
}
func (x *InstallPackageResponse) GetData() []byte { if x != nil { return x.Data }; return nil }
func (x *InstallPackageResponse) GetSuccess() bool { if x != nil { return x.Success }; return false }
func (x *InstallPackageResponse) GetError() string { if x != nil { return x.Error }; return "" }

type SetEnvVarsRequest struct {
	state     protoimpl.MessageState
	SandboxId string            `protobuf:"bytes,1,opt,name=sandbox_id,json=sandboxId,proto3" json:"sandbox_id,omitempty"`
	EnvVars   map[string]string `protobuf:"bytes,2,rep,name=env_vars,json=envVars,proto3" json:"env_vars,omitempty"`
	Overwrite bool              `protobuf:"varint,3,opt,name=overwrite,proto3" json:"overwrite,omitempty"`
}

func (x *SetEnvVarsRequest) Reset()         { *x = SetEnvVarsRequest{} }
func (x *SetEnvVarsRequest) String() string { return fmt.Sprintf("%+v", *x) }
func (*SetEnvVarsRequest) ProtoMessage()    {}
func (x *SetEnvVarsRequest) GetSandboxId() string    { if x != nil { return x.SandboxId }; return "" }
func (x *SetEnvVarsRequest) GetEnvVars() map[string]string { if x != nil { return x.EnvVars }; return nil }
func (x *SetEnvVarsRequest) GetOverwrite() bool       { if x != nil { return x.Overwrite }; return false }

type SetEnvVarsResponse struct {
	state       protoimpl.MessageState
	Success     bool              `protobuf:"varint,1,opt,name=success,proto3" json:"success,omitempty"`
	CurrentEnv  map[string]string `protobuf:"bytes,2,rep,name=current_env,json=currentEnv,proto3" json:"current_env,omitempty"`
	Error       string            `protobuf:"bytes,3,opt,name=error,proto3" json:"error,omitempty"`
}

func (x *SetEnvVarsResponse) Reset()         { *x = SetEnvVarsResponse{} }
func (x *SetEnvVarsResponse) String() string { return fmt.Sprintf("%+v", *x) }
func (*SetEnvVarsResponse) ProtoMessage()    {}
func (x *SetEnvVarsResponse) GetSuccess() bool              { if x != nil { return x.Success }; return false }
func (x *SetEnvVarsResponse) GetCurrentEnv() map[string]string { if x != nil { return x.CurrentEnv }; return nil }
func (x *SetEnvVarsResponse) GetError() string              { if x != nil { return x.Error }; return "" }

type RunBashRequest struct {
	state      protoimpl.MessageState
	SandboxId  string `protobuf:"bytes,1,opt,name=sandbox_id,json=sandboxId,proto3" json:"sandbox_id,omitempty"`
	Command    string `protobuf:"bytes,2,opt,name=command,proto3" json:"command,omitempty"`
	TimeoutSec int64  `protobuf:"varint,3,opt,name=timeout_sec,json=timeoutSec,proto3" json:"timeout_sec,omitempty"`
	WorkDir    string `protobuf:"bytes,4,opt,name=work_dir,json=workDir,proto3" json:"work_dir,omitempty"`
}

func (x *RunBashRequest) Reset()         { *x = RunBashRequest{} }
func (x *RunBashRequest) String() string { return fmt.Sprintf("%+v", *x) }
func (*RunBashRequest) ProtoMessage()    {}
func (x *RunBashRequest) GetSandboxId() string { if x != nil { return x.SandboxId }; return "" }
func (x *RunBashRequest) GetCommand() string   { if x != nil { return x.Command }; return "" }
func (x *RunBashRequest) GetTimeoutSec() int64 { if x != nil { return x.TimeoutSec }; return 0 }
func (x *RunBashRequest) GetWorkDir() string   { if x != nil { return x.WorkDir }; return "" }

type RunBashResponse struct {
	state      protoimpl.MessageState
	StreamType StreamType `protobuf:"varint,1,opt,name=stream_type,json=streamType,proto3,enum=sandbox.StreamType" json:"stream_type,omitempty"`
	Data       []byte     `protobuf:"bytes,2,opt,name=data,proto3" json:"data,omitempty"`
	ExitCode   int32      `protobuf:"varint,3,opt,name=exit_code,json=exitCode,proto3" json:"exit_code,omitempty"`
	Error      string     `protobuf:"bytes,4,opt,name=error,proto3" json:"error,omitempty"`
}

func (x *RunBashResponse) Reset()         { *x = RunBashResponse{} }
func (x *RunBashResponse) String() string { return fmt.Sprintf("%+v", *x) }
func (*RunBashResponse) ProtoMessage()    {}
func (x *RunBashResponse) GetStreamType() StreamType {
	if x != nil { return x.StreamType }; return StreamType_STREAM_TYPE_UNSPECIFIED
}
func (x *RunBashResponse) GetData() []byte     { if x != nil { return x.Data }; return nil }
func (x *RunBashResponse) GetExitCode() int32  { if x != nil { return x.ExitCode }; return 0 }
func (x *RunBashResponse) GetError() string    { if x != nil { return x.Error }; return "" }

type HealthCheckRequest struct {
	state   protoimpl.MessageState
	Service string `protobuf:"bytes,1,opt,name=service,proto3" json:"service,omitempty"`
}

func (x *HealthCheckRequest) Reset()         { *x = HealthCheckRequest{} }
func (x *HealthCheckRequest) String() string { return fmt.Sprintf("%+v", *x) }
func (*HealthCheckRequest) ProtoMessage()    {}
func (x *HealthCheckRequest) GetService() string { if x != nil { return x.Service }; return "" }

type HealthCheckResponse struct {
	state           protoimpl.MessageState
	Status          HealthCheckResponse_ServingStatus `protobuf:"varint,1,opt,name=status,proto3,enum=sandbox.HealthCheckResponse_ServingStatus" json:"status,omitempty"`
	UptimeSec       int64  `protobuf:"varint,2,opt,name=uptime_sec,json=uptimeSec,proto3" json:"uptime_sec,omitempty"`
	TotalSandboxes  int32  `protobuf:"varint,3,opt,name=total_sandboxes,json=totalSandboxes,proto3" json:"total_sandboxes,omitempty"`
	ActiveSandboxes int32  `protobuf:"varint,4,opt,name=active_sandboxes,json=activeSandboxes,proto3" json:"active_sandboxes,omitempty"`
	CurrentQps      float64 `protobuf:"fixed64,5,opt,name=current_qps,json=currentQps,proto3" json:"current_qps,omitempty"`
	Version         string `protobuf:"bytes,6,opt,name=version,proto3" json:"version,omitempty"`
}

type HealthCheckResponse_ServingStatus int32

const (
	HealthCheckResponse_UNKNOWN         HealthCheckResponse_ServingStatus = 0
	HealthCheckResponse_SERVING         HealthCheckResponse_ServingStatus = 1
	HealthCheckResponse_NOT_SERVING     HealthCheckResponse_ServingStatus = 2
	HealthCheckResponse_SERVICE_UNKNOWN HealthCheckResponse_ServingStatus = 3
)

func (x *HealthCheckResponse) Reset()         { *x = HealthCheckResponse{} }
func (x *HealthCheckResponse) String() string { return fmt.Sprintf("%+v", *x) }
func (*HealthCheckResponse) ProtoMessage()    {}
func (x *HealthCheckResponse) GetStatus() HealthCheckResponse_ServingStatus {
	if x != nil { return x.Status }; return HealthCheckResponse_UNKNOWN
}
func (x *HealthCheckResponse) GetUptimeSec() int64       { if x != nil { return x.UptimeSec }; return 0 }
func (x *HealthCheckResponse) GetTotalSandboxes() int32  { if x != nil { return x.TotalSandboxes }; return 0 }
func (x *HealthCheckResponse) GetActiveSandboxes() int32 { if x != nil { return x.ActiveSandboxes }; return 0 }
func (x *HealthCheckResponse) GetCurrentQps() float64    { if x != nil { return x.CurrentQps }; return 0 }
func (x *HealthCheckResponse) GetVersion() string        { if x != nil { return x.Version }; return "" }

// 文件描述符相关占位
var _ = reflect.TypeOf(nil)
var _ sync.Once
var _ protoimpl.EnforceVersion
