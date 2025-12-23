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
	StudentAcademicYear              int32
	CourseLevel                      int32
	StudentType                      string
	AcademicStatus                   string
	TotalRegisteredCredits           int32
	SpecialApproval                  bool
	CourseRelationType               string
	RequiredCoursePassed             bool
	RequiredCourseTaken              bool
	EnrollSameTerm                   bool
	GraduationCourseType             string
	AccumulatedCreditRatio           float32
	ForeignLanguageRequirementMet    bool
	DisciplineCompleted              bool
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

	// Debug: Print variables
	fmt.Println("=== DMN Decision Variables ===")
	for _, v := range variables {
		fmt.Printf("Variable: %+v\n", v)
	}
	fmt.Println("==============================")

	// Prepare request payload
	payload := map[string]interface{}{
		"decisionKey": c.decisionKey,
		"inputVariables":   variables,
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal DMN request: %w", err)
	}

	// Create HTTP request
	url := fmt.Sprintf("%s/dmn-rule/execute-decision-service", c.baseURL)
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
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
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

	// Student academic year
	variables = append(variables, map[string]interface{}{
		"name":  "student_academic_year",
		"type":  "integer",
		"value": input.StudentAcademicYear,
	})

	// Course level
	variables = append(variables, map[string]interface{}{
		"name":  "course_level",
		"type":  "integer",
		"value": input.CourseLevel,
	})

	// Student type
	variables = append(variables, map[string]interface{}{
		"name":  "student_type",
		"type":  "string",
		"value": input.StudentType,
	})

	// Academic status
	variables = append(variables, map[string]interface{}{
		"name":  "academic_status",
		"type":  "string",
		"value": input.AcademicStatus,
	})

	// Total registered credits
	variables = append(variables, map[string]interface{}{
		"name":  "total_registered_credits",
		"type":  "integer",
		"value": input.TotalRegisteredCredits,
	})

	// Special approval
	variables = append(variables, map[string]interface{}{
		"name":  "special_approval",
		"type":  "boolean",
		"value": input.SpecialApproval,
	})

	// Course relation type
	variables = append(variables, map[string]interface{}{
		"name":  "course_relation_type",
		"type":  "string",
		"value": input.CourseRelationType,
	})

	// Required course passed
	variables = append(variables, map[string]interface{}{
		"name":  "required_course_passed",
		"type":  "boolean",
		"value": input.RequiredCoursePassed,
	})

	// Required course taken
	variables = append(variables, map[string]interface{}{
		"name":  "required_course_taken",
		"type":  "boolean",
		"value": input.RequiredCourseTaken,
	})

	// Enroll same term
	variables = append(variables, map[string]interface{}{
		"name":  "enroll_same_term",
		"type":  "boolean",
		"value": input.EnrollSameTerm,
	})

	// Graduation course type
	if input.GraduationCourseType != "" {
		variables = append(variables, map[string]interface{}{
			"name":  "graduation_course_type",
			"type":  "string",
			"value": input.GraduationCourseType,
		})
	}

	// Accumulated credit ratio
	variables = append(variables, map[string]interface{}{
		"name":  "accumulated_credit_ratio",
		"type":  "double",
		"value": input.AccumulatedCreditRatio,
	})

	// Foreign language requirement met
	variables = append(variables, map[string]interface{}{
		"name":  "foreign_language_requirement_met",
		"type":  "boolean",
		"value": input.ForeignLanguageRequirementMet,
	})

	// Discipline completed
	variables = append(variables, map[string]interface{}{
		"name":  "discipline_completed",
		"type":  "boolean",
		"value": input.DisciplineCompleted,
	})

	variables = append(variables, map[string]interface{}{
		"name":  "graduation_course_type",
		"type":  "string",
		"value": input.GraduationCourseType,
	})

	return variables
}

// parseDMNResponse parses Flowable DMN API response
func (c *Client) parseDMNResponse(body []byte) (*RegistrationDecisionResult, error) {
	var response struct {
		ResultVariables [][]map[string]interface{} `json:"resultVariables"`
		URL             string                     `json:"url"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal DMN response: %w", err)
	}

	result := &RegistrationDecisionResult{
		Approved: false,
		Reason:   "Không có kết quả từ DMN",
	}

	// Extract result variables from the nested structure
	if len(response.ResultVariables) > 0 && len(response.ResultVariables[0]) > 0 {
		resultVars := response.ResultVariables[0]

		// Loop through result variables to find dang_ky_thanh_cong and ly_do_that_bai
		for _, varMap := range resultVars {
			if name, ok := varMap["name"].(string); ok {
				// Check for approval status
				if name == "dang_ky_thanh_cong" {
					if approved, ok := varMap["value"].(bool); ok {
						result.Approved = approved
					}
				}

				// Check for failure reason
				if name == "ly_do_that_bai" {
					if reason, ok := varMap["value"].(string); ok {
						result.Reason = reason
					}
				}
			}
		}
	}

	return result, nil
}