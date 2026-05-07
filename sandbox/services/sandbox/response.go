package sandbox

import (
	"encoding/json"
	"net/http"
	"time"
)

// Response 统一响应结构，兼容 E2B 响应格式。
//
// 用途：提供统一的 HTTP API 响应格式，便于客户端处理。
//
// 字段说明：
//   - Success: 是否成功
//   - Data: 响应数据（成功时）
//   - Error: 错误信息（失败时）
//   - Code: 状态码（0 表示成功，其他表示错误）
//   - Time: 响应时间戳
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Code    int         `json:"code"`
	Time    string      `json:"time"`
}

// NewSuccessResponse 创建成功响应。
//
// 参数说明：
//   - data: 响应数据
//
// 返回值：成功响应实例。
func NewSuccessResponse(data interface{}) *Response {
	return &Response{
		Success: true,
		Data:    data,
		Code:    0,
		Time:    time.Now().Format(time.RFC3339),
	}
}

// NewErrorResponse 创建错误响应。
//
// 参数说明：
//   - code: 错误码
//   - err: 错误信息
//
// 返回值：错误响应实例。
func NewErrorResponse(code int, err string) *Response {
	return &Response{
		Success: false,
		Error:   err,
		Code:    code,
		Time:    time.Now().Format(time.RFC3339),
	}
}

// WriteJSON 写入 JSON 响应。
//
// 参数说明：
//   - w: HTTP 响应写入器
//   - statusCode: HTTP 状态码
//   - resp: 响应对象
//
// 功能：
//   - 设置 Content-Type 为 application/json
//   - 写入 HTTP 状态码
//   - 编码并写入响应体
func WriteJSON(w http.ResponseWriter, statusCode int, resp *Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(resp)
}

// WriteSuccessJSON 写入成功 JSON 响应。
//
// 参数说明：
//   - w: HTTP 响应写入器
//   - data: 响应数据
//
// 功能：自动创建成功响应并写入，HTTP 状态码为 200。
func WriteSuccessJSON(w http.ResponseWriter, data interface{}) {
	WriteJSON(w, http.StatusOK, NewSuccessResponse(data))
}

// WriteErrorJSON 写入错误 JSON 响应。
//
// 参数说明：
//   - w: HTTP 响应写入器
//   - statusCode: HTTP 状态码
//   - err: 错误信息
//
// 功能：自动创建错误响应并写入。
func WriteErrorJSON(w http.ResponseWriter, statusCode int, err string) {
	WriteJSON(w, statusCode, NewErrorResponse(statusCode, err))
}

// WriteTooManyRequests 写入 429 响应。
//
// 参数说明：
//   - w: HTTP 响应写入器
//   - err: 错误信息
//
// 用途：当请求超过速率限制时调用。
func WriteTooManyRequests(w http.ResponseWriter, err string) {
	WriteJSON(w, http.StatusTooManyRequests, NewErrorResponse(429, err))
}

// WriteServiceUnavailable 写入 503 响应。
//
// 参数说明：
//   - w: HTTP 响应写入器
//   - err: 错误信息
//
// 用途：当服务暂时不可用时调用（如容器池满、系统过载）。
func WriteServiceUnavailable(w http.ResponseWriter, err string) {
	WriteJSON(w, http.StatusServiceUnavailable, NewErrorResponse(503, err))
}
