package flowable

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"go.uber.org/zap"
)

// DecisionEvaluator is the interface for evaluating DMN decisions
type DecisionEvaluator interface {
	// EvaluateRegistration evaluates a course registration decision using Flowable DMN
	EvaluateRegistration(ctx context.Context, input *RegistrationDecisionInput) (*RegistrationDecisionResult, error)
}

// RegistrationDecisionInput contains all data needed for DMN evaluation
type RegistrationDecisionInput struct {
	// Basic registration info
	StudentID    string
	CourseID     int32
	ClassID      int32
	PeriodID     int32
	SemesterCode string
	SubjectCode  string

	// Time-related
	CurrentTime      time.Time
	PeriodStartDate  time.Time
	PeriodEndDate    time.Time
	
	// Student status
	StudentType            string // "chính_quy", "liên_thông", "cao_học"
	StudentStatus          string // "đang_học", "đình_chỉ", etc.
	DisciplinaryWarnings   int32  // Số lần cảnh cáo học vụ
	HasValidRecords        bool   // Có_hồ_sơ_hợp_lệ

	// Class capacity
	MaxCapacity      int32
	CurrentEnrollment int32

	// Prerequisites
	RequiredPrerequisites   []string  // Danh_sách_môn_tiên_quyết_của_môn_X
	CompletedPrerequisites  []string  // Danh_sách_môn_đã_đạt_của_sinh_viên
	PrerequisiteGrades      []float64 // Điểm_các_môn_tiên_quyết

	// Schedule conflict
	ClassSchedule         string   // Lịch_môn_đăng_ký
	RegisteredSchedules   []string // Danh_sách_lịch_các_môn_đã_đăng_ký
	HasScheduleConflict   bool     // Có_trùng_lịch (pre-calculated)

	// Credit limits
	CurrentCredits        int32 // Tổng_tín_chỉ_hiện_tại
	CourseCredits         int32 // Tín_chỉ_môn_đăng_ký
	MaxCreditsAllowed     int32 // Giới_hạn_tối_đa_theo_quy_định
	SpecialMaxCredits     int32 // Giới_hạn_tối_đa_đặc_biệt
	MinCreditsRequired    int32 // Mức_tín_chỉ_tối_thiểu

	// Financial
	TotalDebt           float64 // Tổng_số_tiền_nợ
	DebtThreshold       float64 // Ngưỡng_nợ_cho_phép_đăng_ký
	HasFinancialUnlock  bool    // Có_phê_duyệt_mở_khoá_tạm_thời

	// Special course requirements
	RequiresDisciplineScore   bool    // Yêu_cầu_điểm_rèn_luyện?
	MinDisciplineScore        float64 // Ngưỡng_điểm_rèn_luyện_tối_thiểu
	StudentDisciplineScore    float64 // Điểm_rèn_luyện_của_sinh_viên
	RequiresGPA              bool    // Yêu_cầu_GPA?
	MinGPA                   float64 // Ngưỡng_GPA_tối_thiểu
	StudentGPA               float64 // GPA_của_sinh_viên
	RequiresMinCredits       bool    // Yêu_cầu_số_tín_chỉ_tối_thiểu?
	MinAccumulatedCredits    int32   // Ngưỡng_tín_chỉ_tối_thiểu
	StudentAccumulatedCredits int32  // Số_tín_chỉ_đã_tích_lũy
}

// RegistrationDecisionResult contains the DMN evaluation result
type RegistrationDecisionResult struct {
	// Main decision
	Approved bool
	Reason   string
	RuleName string

	// Execution metadata
	ExecutionID string
	DecisionKey string
}

// Client implements DecisionEvaluator using Flowable REST API
type Client struct {
	baseURL      string
	username     string
	password     string
	decisionKey  string
	httpClient   *http.Client
	logger       *zap.Logger
}

// NewClient creates a new Flowable DMN client
func NewClient(baseURL, username, password, decisionKey string, logger *zap.Logger) DecisionEvaluator {
	return &Client{
		baseURL:     baseURL,
		username:    username,
		password:    password,
		decisionKey: decisionKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		logger: logger,
	}
}

// EvaluateRegistration evaluates a registration decision using Flowable DMN
func (c *Client) EvaluateRegistration(ctx context.Context, input *RegistrationDecisionInput) (*RegistrationDecisionResult, error) {
	if input == nil {
		return nil, fmt.Errorf("registration decision input is required")
	}

	// Build DMN variables from input
	variables := c.buildDMNVariables(input)

	// Prepare request payload
	payload := map[string]interface{}{
		"decisionKey": c.decisionKey,
		"variables":   variables,
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal DMN request: %w", err)
	}

	// Create HTTP request
	url := fmt.Sprintf("%s/dmn-api/dmn/decision-executions", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(payloadJSON))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	
	// Set Basic Auth
	auth := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", c.username, c.password)))
	req.Header.Set("Authorization", fmt.Sprintf("Basic %s", auth))

	// Execute request
	c.logger.Debug("Calling Flowable DMN",
		zap.String("url", url),
		zap.String("decision_key", c.decisionKey),
		zap.String("student_id", input.StudentID),
	)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute DMN request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read DMN response: %w", err)
	}

	// Check HTTP status
	if resp.StatusCode != http.StatusOK {
		c.logger.Error("Flowable DMN returned error",
			zap.Int("status_code", resp.StatusCode),
			zap.String("response", string(body)),
		)
		return nil, fmt.Errorf("DMN evaluation failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	result, err := c.parseDMNResponse(body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse DMN response: %w", err)
	}

	c.logger.Info("DMN evaluation completed",
		zap.Bool("approved", result.Approved),
		zap.String("reason", result.Reason),
		zap.String("execution_id", result.ExecutionID),
	)

	return result, nil
}

// buildDMNVariables converts RegistrationDecisionInput to Flowable DMN variable format
func (c *Client) buildDMNVariables(input *RegistrationDecisionInput) []map[string]interface{} {
	variables := []map[string]interface{}{}

	// Time-related variables (for Bảng 1)
	variables = append(variables, map[string]interface{}{
		"name":  "Thời_điểm_hiện_tại",
		"type":  "date",
		"value": input.CurrentTime.Format(time.RFC3339),
	})
	variables = append(variables, map[string]interface{}{
		"name":  "Học_kỳ",
		"type":  "string",
		"value": input.SemesterCode,
	})
	variables = append(variables, map[string]interface{}{
		"name":  "Loại_sinh_viên",
		"type":  "string",
		"value": input.StudentType,
	})

	// Student status variables (for Bảng 2)
	variables = append(variables, map[string]interface{}{
		"name":  "Trạng_thái_học_tập",
		"type":  "string",
		"value": input.StudentStatus,
	})
	variables = append(variables, map[string]interface{}{
		"name":  "Số_lần_cảnh_cáo_học_vụ",
		"type":  "number",
		"value": input.DisciplinaryWarnings,
	})
	variables = append(variables, map[string]interface{}{
		"name":  "Có_hồ_sơ_hợp_lệ",
		"type":  "boolean",
		"value": input.HasValidRecords,
	})

	// Capacity variables (for Bảng 3)
	variables = append(variables, map[string]interface{}{
		"name":  "Sĩ_số_tối_đa",
		"type":  "number",
		"value": input.MaxCapacity,
	})
	variables = append(variables, map[string]interface{}{
		"name":  "Sĩ_số_hiện_tại",
		"type":  "number",
		"value": input.CurrentEnrollment,
	})

	// Prerequisites (for Bảng 4)
	if len(input.RequiredPrerequisites) > 0 {
		variables = append(variables, map[string]interface{}{
			"name":  "Danh_sách_môn_tiên_quyết_của_môn_X",
			"type":  "list",
			"value": input.RequiredPrerequisites,
		})
	}
	if len(input.CompletedPrerequisites) > 0 {
		variables = append(variables, map[string]interface{}{
			"name":  "Danh_sách_môn_đã_đạt_của_sinh_viên",
			"type":  "list",
			"value": input.CompletedPrerequisites,
		})
	}
	if len(input.PrerequisiteGrades) > 0 {
		variables = append(variables, map[string]interface{}{
			"name":  "Điểm_các_môn_tiên_quyết",
			"type":  "list",
			"value": input.PrerequisiteGrades,
		})
	}

	// Schedule conflict (for Bảng 5)
	variables = append(variables, map[string]interface{}{
		"name":  "Lịch_môn_đăng_ký",
		"type":  "string",
		"value": input.ClassSchedule,
	})
	if len(input.RegisteredSchedules) > 0 {
		variables = append(variables, map[string]interface{}{
			"name":  "Danh_sách_lịch_các_môn_đã_đăng_ký",
			"type":  "list",
			"value": input.RegisteredSchedules,
		})
	}
	variables = append(variables, map[string]interface{}{
		"name":  "Có_trùng_lịch",
		"type":  "boolean",
		"value": input.HasScheduleConflict,
	})

	// Credit limits (for Bảng 6)
	variables = append(variables, map[string]interface{}{
		"name":  "Tổng_tín_chỉ_hiện_tại",
		"type":  "number",
		"value": input.CurrentCredits,
	})
	variables = append(variables, map[string]interface{}{
		"name":  "Tín_chỉ_môn_đăng_ký",
		"type":  "number",
		"value": input.CourseCredits,
	})
	variables = append(variables, map[string]interface{}{
		"name":  "Giới_hạn_tối_đa_theo_quy_định",
		"type":  "number",
		"value": input.MaxCreditsAllowed,
	})
	variables = append(variables, map[string]interface{}{
		"name":  "Giới_hạn_tối_đa_đặc_biệt",
		"type":  "number",
		"value": input.SpecialMaxCredits,
	})
	variables = append(variables, map[string]interface{}{
		"name":  "Mức_tín_chỉ_tối_thiểu",
		"type":  "number",
		"value": input.MinCreditsRequired,
	})

	// Financial (for Bảng 7)
	variables = append(variables, map[string]interface{}{
		"name":  "Tổng_số_tiền_nợ",
		"type":  "number",
		"value": input.TotalDebt,
	})
	variables = append(variables, map[string]interface{}{
		"name":  "Ngưỡng_nợ_cho_phép_đăng_ký",
		"type":  "number",
		"value": input.DebtThreshold,
	})
	variables = append(variables, map[string]interface{}{
		"name":  "Có_phê_duyệt_mở_khoá_tạm_thời",
		"type":  "boolean",
		"value": input.HasFinancialUnlock,
	})

	// Special course requirements (for Bảng 8)
	if input.SubjectCode != "" {
		variables = append(variables, map[string]interface{}{
			"name":  "Mã_môn",
			"type":  "string",
			"value": input.SubjectCode,
		})
	}
	variables = append(variables, map[string]interface{}{
		"name":  "Yêu_cầu_điểm_rèn_luyện",
		"type":  "boolean",
		"value": input.RequiresDisciplineScore,
	})
	variables = append(variables, map[string]interface{}{
		"name":  "Ngưỡng_điểm_rèn_luyện_tối_thiểu",
		"type":  "number",
		"value": input.MinDisciplineScore,
	})
	variables = append(variables, map[string]interface{}{
		"name":  "Điểm_rèn_luyện_của_sinh_viên",
		"type":  "number",
		"value": input.StudentDisciplineScore,
	})
	variables = append(variables, map[string]interface{}{
		"name":  "Yêu_cầu_GPA",
		"type":  "boolean",
		"value": input.RequiresGPA,
	})
	variables = append(variables, map[string]interface{}{
		"name":  "Ngưỡng_GPA_tối_thiểu",
		"type":  "number",
		"value": input.MinGPA,
	})
	variables = append(variables, map[string]interface{}{
		"name":  "GPA_của_sinh_viên",
		"type":  "number",
		"value": input.StudentGPA,
	})
	variables = append(variables, map[string]interface{}{
		"name":  "Yêu_cầu_số_tín_chỉ_tối_thiểu",
		"type":  "boolean",
		"value": input.RequiresMinCredits,
	})
	variables = append(variables, map[string]interface{}{
		"name":  "Ngưỡng_tín_chỉ_tối_thiểu",
		"type":  "number",
		"value": input.MinAccumulatedCredits,
	})
	variables = append(variables, map[string]interface{}{
		"name":  "Số_tín_chỉ_đã_tích_lũy",
		"type":  "number",
		"value": input.StudentAccumulatedCredits,
	})

	return variables
}

// parseDMNResponse parses Flowable DMN API response
func (c *Client) parseDMNResponse(body []byte) (*RegistrationDecisionResult, error) {
	var response struct {
		ID          string                   `json:"id"`
		DecisionKey string                   `json:"decisionKey"`
		Result      []map[string]interface{} `json:"result"`
		Variables   map[string]interface{}   `json:"variables"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal DMN response: %w", err)
	}

	result := &RegistrationDecisionResult{
		ExecutionID: response.ID,
		DecisionKey: response.DecisionKey,
	}

	// Extract main decision output
	for _, decisionResult := range response.Result {
		// Look for the main decision output: "Đăng_ký_thành_công"
		if approved, ok := decisionResult["Đăng_ký_thành_công"].(bool); ok {
			result.Approved = approved
		} else if approved, ok := decisionResult["Dang_ky_thanh_cong"].(bool); ok {
			// Handle snake_case variant
			result.Approved = approved
		}

		// Extract reason: "Lý_do_thất_bại_chính"
		if reason, ok := decisionResult["Lý_do_thất_bại_chính"].(string); ok {
			result.Reason = reason
		} else if reason, ok := decisionResult["Ly_do_that_bai_chinh"].(string); ok {
			result.Reason = reason
		}

	}

	// If no explicit approval found, check if reason is empty (success case)
	if !result.Approved && result.Reason == "" {
		result.Approved = true
		result.Reason = "Đăng ký thành công"
	}

	// Set rule name based on reason
	if !result.Approved && result.Reason != "" {
		result.RuleName = result.Reason
	}

	return result, nil
}