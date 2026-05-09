package repository

import (
	"errors"
	"fmt"
	"superindo-product-api/internal/product/entity"
	"superindo-product-api/pkg/customerror"

	"gorm.io/gorm"
)

// ProductRepository defines the contract for product data access.
type ProductRepository interface {
	Create(product *entity.Product) error
	FindAll(filter ProductFilter) ([]entity.Product, error)
	FindByID(id string) (*entity.Product, error)
	Update(product *entity.Product) error
	Delete(id string) error
}

// ProductFilter holds query parametes for filtering, searching, and sorting.
type ProductFilter struct {
	Name    string             // search by name (LIKE)
	Type    entity.ProductType // filter by type
	SortBy  string             //field to sort: "name", "price", "created_at"
	SortDir string             // sort direction: "asc" or "desc"
}

type productRepositoryImpl struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepositoryImpl{db: db}
}

func (r *productRepositoryImpl) Create(product *entity.Product) error {
	if err := r.db.Create(product).Error; err != nil {
		return fmt.Errorf("create product: %w", err)
	}
	return nil
}

// FindAll retrieves products with optional filter, search, and sort.
func (r *productRepositoryImpl) FindAll(filter ProductFilter) ([]entity.Product, error) {
	var products []entity.Product
	query := r.db.Model(&entity.Product{})

	// Search by name (LIKE)
	if filter.Name != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Name+"%")
	}

	// Filter by type
	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}

	// Sort
	if filter.SortBy != "" {
		allowedSort := map[string]bool{
			"name":       true,
			"price":      true,
			"created_at": true,
		}
		if allowedSort[filter.SortBy] {
			dir := "asc"
			if filter.SortDir == "desc" {
				dir = "desc"
			}
			query = query.Order(filter.SortBy + " " + dir)
		}
	}

	if err := query.Find(&products).Error; err != nil {
		return nil, fmt.Errorf("find all products: %w", err)
	}

	return products, nil
}

func (r *productRepositoryImpl) FindByID(id string) (*entity.Product, error) {
	var product entity.Product
	err := r.db.First(&product, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customerror.NotFound("PRODUCT_NOT_FOUND", "product not found")
		}
		return nil, fmt.Errorf("find product %s: %w", id, err)
	}
	return &product, nil
}

func (r *productRepositoryImpl) Update(product *entity.Product) error {
	result := r.db.Save(product)
	if result.Error != nil {
		return fmt.Errorf("update product %s: %w", product.ID, result.Error)
	}
	if result.RowsAffected == 0 {
		return customerror.NotFound("PRODUCT_NOT_FOUND", " product not found")
	}
	return nil
}

func (r *productRepositoryImpl) Delete(id string) error {
	result := r.db.Delete(&entity.Product{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("delete product %s: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		return customerror.NotFound("PRODUCT_NOT_FOUND", "product not found")
	}
	return nil
}
