package usecase

import (
	"errors"
	"superindo-product-api/internal/product/entity"
	"superindo-product-api/internal/product/repository"
	"superindo-product-api/pkg/customerror"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreate_Success(t *testing.T) {
	mockRepo := new(MockProductRepository)
	uc := NewProductUsecase(mockRepo)

	product := &entity.Product{
		Name:  "Bayam",
		Type:  entity.ProductTypeSayuran,
		Price: 5000,
		Stock: 100,
	}

	mockRepo.On("Create", product).Return(nil)

	err := uc.Create(product)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestCreate_InvalidType(t *testing.T) {
	mockRepo := new(MockProductRepository)
	uc := NewProductUsecase(mockRepo)

	product := &entity.Product{
		Name:  "Test",
		Type:  "InvalidType",
		Price: 5000,
		Stock: 10,
	}

	err := uc.Create(product)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid product type")
	mockRepo.AssertNotCalled(t, "Create", mock.Anything)
}

func TestFindAll_Success(t *testing.T) {
	mockRepo := new(MockProductRepository)
	uc := NewProductUsecase(mockRepo)

	expected := []entity.Product{
		{ID: "1", Name: "Bayam", Type: entity.ProductTypeSayuran},
		{ID: "2", Name: "Chitato", Type: entity.ProductTypeSnack},
	}

	filter := repository.ProductFilter{}

	mockRepo.On("FindAll", filter).Return(expected, nil)

	products, err := uc.FindAll(filter)

	assert.NoError(t, err)
	assert.Len(t, products, 2)
	mockRepo.AssertExpectations(t)
}

func TestFindByID_Success(t *testing.T) {
	mockRepo := new(MockProductRepository)
	uc := NewProductUsecase(mockRepo)

	expected := &entity.Product{ID: "abc", Name: "Bayam", Type: entity.ProductTypeSayuran}

	mockRepo.On("FindByID", "abc").Return(expected, nil)

	product, err := uc.FindByID("abc")

	assert.NoError(t, err)
	assert.Equal(t, "Bayam", product.Name)
	mockRepo.AssertExpectations(t)
}

func TestFindByID_NotFound(t *testing.T) {
	mockRepo := new(MockProductRepository)
	uc := NewProductUsecase(mockRepo)

	mockRepo.On("FindByID", "xyz").Return(nil, customerror.NotFound("PRODUCT_NOT_FOUND", "product not found"))

	product, err := uc.FindByID("xyz")

	assert.Nil(t, product)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "product not found")
}

func TestUpdate_Success(t *testing.T) {
	mockRepo := new(MockProductRepository)
	uc := NewProductUsecase(mockRepo)

	existing := &entity.Product{ID: "abc", Name: "Bayam", Type: entity.ProductTypeSayuran}
	updated := &entity.Product{ID: "abc", Name: "Bayam Segar", Type: entity.ProductTypeSayuran, Price: 6000, Stock: 50}

	mockRepo.On("FindByID", "abc").Return(existing, nil)
	mockRepo.On("Update", updated).Return(nil)

	err := uc.Update(updated)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestUpdate_InvalidType(t *testing.T) {
	mockRepo := new(MockProductRepository)
	uc := NewProductUsecase(mockRepo)

	product := &entity.Product{ID: "abc", Name: "Test", Type: "InvalidType"}

	err := uc.Update(product)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid product type")
	mockRepo.AssertNotCalled(t, "FindByID", mock.Anything)
}

func TestUpdate_NotFound(t *testing.T) {
	mockRepo := new(MockProductRepository)
	uc := NewProductUsecase(mockRepo)

	product := &entity.Product{ID: "xyz", Name: "Test", Type: entity.ProductTypeBuah}

	mockRepo.On("FindByID", "xyz").Return(nil, customerror.NotFound("PRODUCT_NOT_FOUND", "product not found"))

	err := uc.Update(product)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "product not found")
	mockRepo.AssertNotCalled(t, "Update", mock.Anything)
}

func TestDelete_Success(t *testing.T) {
	mockRepo := new(MockProductRepository)
	uc := NewProductUsecase(mockRepo)

	mockRepo.On("Delete", "abc").Return(nil)

	err := uc.Delete("abc")

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestDelete_Error(t *testing.T) {
	mockRepo := new(MockProductRepository)
	uc := NewProductUsecase(mockRepo)

	mockRepo.On("Delete", "abc").Return(errors.New("db error"))

	err := uc.Delete("abc")

	assert.Error(t, err)
}
