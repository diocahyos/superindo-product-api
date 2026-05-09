package usecase

import (
	"fmt"
	"superindo-product-api/internal/product/entity"
	"superindo-product-api/internal/product/repository"
	"superindo-product-api/pkg/customerror"
)

// ProductUsecase defines the contract for product business logic.
type ProductUsecase interface {
	Create(product *entity.Product) error
	FindAll(filter repository.ProductFilter) ([]entity.Product, error)
	FindByID(id string) (*entity.Product, error)
	Update(product *entity.Product) error
	Delete(id string) error
}

type productUsecaseImpl struct {
	repo repository.ProductRepository
}

func NewProductUsecase(repo repository.ProductRepository) ProductUsecase {
	return &productUsecaseImpl{repo: repo}
}

func (u *productUsecaseImpl) Create(product *entity.Product) error {
	// Validate product type
	if !isValidProductType(product.Type) {
		return customerror.BadRequest("INVALID_PRODUCT_TYPE", fmt.Sprintf("invalid product type: %s", product.Type))
	}
	return u.repo.Create(product)
}

func (u *productUsecaseImpl) FindAll(filter repository.ProductFilter) ([]entity.Product, error) {
	return u.repo.FindAll(filter)
}

func (u *productUsecaseImpl) FindByID(id string) (*entity.Product, error) {
	return u.repo.FindByID(id)
}

func (u *productUsecaseImpl) Update(product *entity.Product) error {
	if !isValidProductType(product.Type) {
		return customerror.BadRequest("INVALID_PRODUCT_TYPE", fmt.Sprintf("invalid product type: %s", product.Type))
	}

	// Check if product exists
	_, err := u.repo.FindByID(product.ID)
	if err != nil {
		return err
	}
	return u.repo.Update(product)
}

func (u *productUsecaseImpl) Delete(id string) error {
	return u.repo.Delete(id)
}

// isValidProductType checks if the given type is one of the allowed values.
func isValidProductType(t entity.ProductType) bool {
	switch t {
	case entity.ProductTypeBuah, entity.ProductTypeProtein, entity.ProductTypeSayuran, entity.ProductTypeSnack:
		return true
	}
	return false
}
