package repository

import (
	"go-customer-svc/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CustomerRepository struct {
	DB *gorm.DB
}

func NewCustomerRepository(db *gorm.DB) *CustomerRepository {
	return &CustomerRepository{
		DB: db,
	}
}

func (repository *CustomerRepository) Create(ctx *gin.Context, customer *model.Customer) (*model.Customer, error) {
	result := repository.DB.WithContext(ctx).Create(&customer)
	return customer, result.Error
}

func (repository *CustomerRepository) FindById(ctx *gin.Context, id uuid.UUID) (*model.Customer, error) {
	var customer model.Customer
	result := repository.DB.WithContext(ctx).First(&customer, id)
	return &customer, result.Error
}

func (repository *CustomerRepository) IsCustomerExists(ctx *gin.Context, email string, nationalId string, excludedId uuid.UUID) (bool, error) {
	var count int64
	query := repository.DB.WithContext(ctx).
		Model(&model.Customer{}).
		Where("email = ?", email).
		Or("national_id = ?", nationalId)

	if excludedId != uuid.Nil {
		query = query.Where("id != ?", excludedId)
	}
	err := query.Count(&count).Error
	return count > 0, err
}

func (repository *CustomerRepository) DeleteById(ctx *gin.Context, id uuid.UUID) error {
	return repository.DB.WithContext(ctx).Delete(&model.Customer{}, id).Error
}

func (repository *CustomerRepository) Update(ctx *gin.Context, updatedCustomer *model.Customer) (*model.Customer, error) {
	//var customer model.Customer
	repository.DB.WithContext(ctx).Model(&updatedCustomer).Updates(updatedCustomer)
	return updatedCustomer, nil
}
