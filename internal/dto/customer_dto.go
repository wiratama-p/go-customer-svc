package dto

import "go-customer-svc/internal/model"

type CreateCustomerRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=100"`
	Email       string `json:"email" binding:"required,email"`
	Phone       string `json:"phone" binding:"required"`
	DateOfBirth string `json:"date_of_birth" binding:"required"`
	NationalID  string `json:"national_id" binding:"required"`
}

type CustomerResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name" binding:"required,min=2,max=100"`
	Email       string `json:"email" binding:"required,email"`
	Phone       string `json:"phone"`
	DateOfBirth string `json:"date_of_birth"`
	NationalID  string `json:"national_id"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
}

func ToCustomerResponse(customer *model.Customer) *CustomerResponse {
	return &CustomerResponse{
		ID:          customer.ID.String(),
		Name:        customer.Name,
		Email:       customer.Email,
		Phone:       customer.Phone,
		DateOfBirth: customer.DateOfBirth,
		NationalID:  customer.NationalID,
		CreatedAt:   customer.CreatedAt,
		UpdatedAt:   customer.UpdatedAt,
	}
}

func ToCustomerModel(request *CreateCustomerRequest) *model.Customer {
	return &model.Customer{
		Name:        request.Name,
		Email:       request.Email,
		Phone:       request.Phone,
		DateOfBirth: request.DateOfBirth,
		NationalID:  request.NationalID,
	}
}
