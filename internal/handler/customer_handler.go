package handler

import (
	"go-customer-svc/internal/dto"
	"go-customer-svc/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CustomerHandler struct {
	customerService *service.CustomerService
}

func NewCustomerHandler(customerService *service.CustomerService) *CustomerHandler {
	return &CustomerHandler{
		customerService: customerService,
	}
}

func (customerHandler *CustomerHandler) RegisterRoute(engine *gin.Engine) {
	group := engine.Group("/customers")
	group.POST("", customerHandler.Create)
}

func (customerHandler *CustomerHandler) Create(ctx *gin.Context) {
	var request dto.CreateCustomerRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, &dto.Response[any]{
			Code:   http.StatusBadRequest,
			Status: "Validation Failed",
			Error:  err.Error(),
		})
		return
	}
	createdCustomer, err := customerHandler.customerService.Create(ctx, &request)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, &dto.Response[any]{
			Code:   http.StatusInternalServerError,
			Status: "Internal Server Error",
			Error:  err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusCreated, &dto.Response[dto.CustomerResponse]{
		Code:   http.StatusCreated,
		Status: "Success",
		Data:   createdCustomer,
	})
}
