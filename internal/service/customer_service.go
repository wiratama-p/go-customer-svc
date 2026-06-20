package service

import (
	"go-customer-svc/internal/apperror"
	"go-customer-svc/internal/dto"
	"go-customer-svc/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CustomerService struct {
	customerRepository *repository.CustomerRepository
}

func NewCustomerService(customerRepository *repository.CustomerRepository) *CustomerService {
	return &CustomerService{customerRepository: customerRepository}
}

func (service CustomerService) Create(ctx *gin.Context, request *dto.UpsertCustomerRequest) (*dto.CustomerResponse, error) {
	exists, err := service.customerRepository.IsCustomerExists(ctx, request.Email, request.NationalID, uuid.Nil)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperror.Conflict("customer with email: " + request.Email + " or national id: " + request.NationalID + " already exists")
	}
	customer := dto.ToCustomerModel(request)
	createdCustomer, err := service.customerRepository.Create(ctx, customer)

	return dto.ToCustomerResponse(createdCustomer), nil
}

func (service CustomerService) FindById(ctx *gin.Context, id uuid.UUID) (*dto.CustomerResponse, error) {
	foundCustomer, err := service.customerRepository.FindById(ctx, id)
	if err != nil {
		return nil, apperror.NotFound("Customer with id: " + id.String() + " not found.")
	}
	return dto.ToCustomerResponse(foundCustomer), nil
}

func (service *CustomerService) DeleteById(ctx *gin.Context, id uuid.UUID) error {
	_, err := service.FindById(ctx, id)
	if err != nil {
		return err
	}
	return service.customerRepository.DeleteById(ctx, id)
}

func (service *CustomerService) UpdateById(ctx *gin.Context, id uuid.UUID, request *dto.UpsertCustomerRequest) (*dto.CustomerResponse, error) {
	_, err := service.FindById(ctx, id)
	if err != nil {
		return nil, err
	}
	customerModel := dto.ToCustomerModel(request)
	customerModel.ID = id
	updatedCustomer, err := service.customerRepository.Update(ctx, customerModel)
	return dto.ToCustomerResponse(updatedCustomer), err
}
