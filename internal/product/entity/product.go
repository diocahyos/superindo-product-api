package entity

import (
	"time"

	"gorm.io/gorm"
)

// ProductType defines allower product categories.
type ProductType string

const (
	ProductTypeSayuran ProductType = "Sayuran"
	ProductTypeProtein ProductType = "Protein"
	ProductTypeBuah    ProductType = "Buah"
	ProductTypeSnack   ProductType = "Snack"
)

// Product represents a Super Indo product.
type Product struct {
	ID        string         `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name      string         `json:"name" gorm:"not null;index"`
	Type      ProductType    `json:"type" gorm:"type:varchar(20);not null;index"`
	Price     int            `json:"price" gorm:"not null;index"`
	Stock     int            `json:"stock" gorm:"not null;default:0"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}
