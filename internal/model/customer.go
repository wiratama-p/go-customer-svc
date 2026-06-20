package model

import "github.com/google/uuid"

type Customer struct {
	ID          uuid.UUID `gorm:"type:uuid; default:gen_random_uuid(); primaryKey"`
	Name        string    `gorm:"not null; type:varchar(50)"`
	Email       string    `gorm:"not null; type:varchar(255); uniqueIndex"`
	Phone       string    `gorm:"not null; type:varchar(50)"`
	DateOfBirth string    `gorm:"not null; type:varchar(50)"`
	NationalID  string    `gorm:"not null; type:varchar(50); uniqueIndex"`
	CreatedAt   int64     `gorm:"autoCreateTime:milli"`
	UpdatedAt   int64     `gorm:"autoUpdateTime:milli"`
}

func (Customer) TableName() string {
	return "customer"
}
