package response

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	jsoniter "github.com/json-iterator/go"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

func writeJSON(c *gin.Context, statusCode int, v interface{}) {
	b, err := json.Marshal(v)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.Data(statusCode, "application/json; charset=utf-8", b)
}


var (
	serviceName = "registration-service"
	serviceVersion = "1"
)


func SetServiceInfo(name, version string) {
	serviceName = name
	serviceVersion = version
}


// StandardResponse cung cấp cấu trúc ổn định cho client/AI agents (runtime).
type StandardResponse[T any] struct {
	Success  bool        `json:"success"`
	Data     T           `json:"data,omitempty"`
	Error    *APIError   `json:"error,omitempty"`
	Metadata *Metadata   `json:"metadata,omitempty"`
}


// StatusResponse là “doc-only” để Swagger có thể map {data=YourDTO} trong @Success.
type StatusResponse struct {
	Success  bool        `json:"success" example:"true"`
	Data     interface{} `json:"data,omitempty"`
	Error    *APIError   `json:"error,omitempty"`
	Metadata *Metadata   `json:"metadata,omitempty"`
}


// Metadata cho trace, versioning, phân trang.
type Metadata struct {
	// Correlation id (trùng header X-Request-ID)
	RequestID string `json:"request_id,omitempty" example:"req_20250101T010203Z_3f2a4c1b0d8e7f65"`

	// Thời điểm trả về (UTC)
	Timestamp time.Time `json:"timestamp" example:"2025-01-01T01:02:03Z"`

	// Tên service, version (nếu có)
	Service string `json:"service,omitempty" example:"auth-service"`
	Version string `json:"version,omitempty" example:"1.0.0"`

	// Thông tin phân trang (khi trả list)
	Pagination *Pagination `json:"pagination,omitempty"`
}


type Pagination struct {
	Page       int `json:"page" example:"1"`
	PageSize   int `json:"page_size" example:"20"`
	Total      int `json:"total" example:"200"`
	TotalPages int `json:"total_pages" example:"10"`
}


// =====================
// Helpers (runtime)
// =====================

func newMetadata(c *gin.Context) *Metadata {
	return &Metadata{
		RequestID: getOrSetRequestID(c),
		Timestamp: time.Now().UTC(),
		Service:   getServiceName(c),
		Version:   serviceVersion,
	}
}


func SuccessResponse[T any](c *gin.Context, statusCode int, data T) {
	md := newMetadata(c)
	c.Header(HeaderRequestID, md.RequestID)
	writeJSON(c, statusCode, StandardResponse[T]{
		Success:  true,
		Data:     data,
		Metadata: md,
	})
}


func OK[T any](c *gin.Context, data T) {
	SuccessResponse(c, http.StatusOK, data)
}


func Created[T any](c *gin.Context, data T) {
	SuccessResponse(c, http.StatusCreated, data)
}


func NoContent(c *gin.Context) {
	rid := getOrSetRequestID(c)
	c.Header(HeaderRequestID, rid)
	c.Status(http.StatusNoContent)
}


// Error response with structured APIError
func ErrorResponse(c *gin.Context, apiErr *APIError) {
	md := newMetadata(c)
	// đồng bộ RequestID giữa metadata và error
	apiErr.RequestID = md.RequestID

	c.Header(HeaderRequestID, md.RequestID)
	writeJSON(c, apiErr.StatusCode, StandardResponse[interface{}]{
		Success:  false,
		Error:    apiErr,
		Metadata: md,
	})
}


// =====================
// Handler wrapping
// =====================

type HandlerFunc func(ctx *gin.Context) (res interface{}, err error)


func Wrap(handler HandlerFunc) func(c *gin.Context) {
	return func(ctx *gin.Context) {
		// chuẩn hoá request id từ header hoặc tự sinh
		rid := getOrSetRequestID(ctx)

		// Gọi handler
		data, err := handler(ctx)
		if err != nil {
			// Nếu đã là APIError thì dùng luôn; nếu không thì bọc 500
			apiErr := AsAPIError(err).WithRequestID(rid)
			ErrorResponse(ctx, apiErr)
			return
		}
		
		// Handle different success scenarios
		switch v := data.(type) {
		case *CreatedResponse:
			SuccessResponse(ctx, http.StatusCreated, v.Data)
		case *AcceptedResponse:
			SuccessResponse(ctx, http.StatusAccepted, v.Data)
		case *PaginatedResponse:
			// trả 200, nhưng nhét pagination vào metadata
			md := newMetadata(ctx)
			md.Pagination = &v.Pagination
			ctx.Header(HeaderRequestID, md.RequestID)
			ctx.JSON(http.StatusOK, StandardResponse[interface{}]{
				Success:  true,
				Data:     v.Data,
				Metadata: md,
			})
		default:
			SuccessResponse(ctx, http.StatusOK, data)
		}
	}
}


// =====================
// “Special” response types
// =====================

type CreatedResponse struct {
	Data interface{} `json:"data"`
}


type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
}


type AcceptedResponse struct {
	Data interface{} `json:"data"`
}


func NewCreatedResponse(data interface{}) *CreatedResponse {
	return &CreatedResponse{Data: data}
}


func NewPaginatedResponse(data interface{}, page, pageSize, total int) *PaginatedResponse {
	totalPages := 0
	if pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return &PaginatedResponse{
		Data: data,
		Pagination: Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}
}


func NewAcceptedResponse(data interface{}) *AcceptedResponse {
	return &AcceptedResponse{Data: data}
}


// =====================
// Internals
// =====================

// Internal helper functions
func getServiceName(c *gin.Context) string {
	if service, exists := c.Get("service_name"); exists {
		if s, ok := service.(string); ok && s != "" {
			return s
		}
	}
	return serviceName
}


func getOrSetRequestID(c *gin.Context) string {
	// Ưu tiên header đến từ upstream/gateway
	if rid := c.GetHeader(HeaderRequestID); rid != "" {
		c.Set("request_id", rid)
		return rid
	}
	// tiếp theo: context nếu đã có
	if v, ok := c.Get("request_id"); ok {
		if rid, _ := v.(string); rid != "" {
			return rid
		}
	}
	// cuối cùng: tự sinh an toàn (hex 16 bytes)
	rid := "req_" + time.Now().UTC().Format("20060102T150405Z") + "_" + generateSecureID(16)
	c.Set("request_id", rid)
	return rid
}