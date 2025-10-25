package http

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/operator-service/internal/operator/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/operator-service/pkg/response"
)

type OperatorHandler struct {
	service service.OperatorService
}


func (ah *OperatorHandler) Test(ctx *gin.Context) (res interface{}, err error) {
	return response.StatusResponse{
		Status: 200,
		Message: "Test successfully",
		Data: nil,
	}, nil
}

func NewOperatorHandler(service service.OperatorService) *OperatorHandler {
	return &OperatorHandler{
		service: service,
	}
}