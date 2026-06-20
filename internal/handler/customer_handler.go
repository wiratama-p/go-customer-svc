package handler

import (
	"go-customer-svc/internal/dto"
	"go-customer-svc/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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
	group.GET("/:id", customerHandler.FindById)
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
		ToErrorResponse(ctx, err)
		return
	}
	dto.Created(ctx, createdCustomer)
}

func (customerHandler *CustomerHandler) FindById(ctx *gin.Context) {
	id, _ := uuid.Parse(ctx.Param("id"))

	foundCustomer, err := customerHandler.customerService.FindById(ctx, id)
	if err != nil {
		ToErrorResponse(ctx, err)
		return
	}
	dto.Ok(ctx, foundCustomer)
}
