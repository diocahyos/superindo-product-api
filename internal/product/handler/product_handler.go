package handler

import (
	"log/slog"
	"net/http"
	"superindo-product-api/internal/product/entity"
	"superindo-product-api/internal/product/repository"
	"superindo-product-api/internal/product/usecase"
	"superindo-product-api/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ProductHandler struct {
	usecase usecase.ProductUsecase
	log     *slog.Logger
}

func NewProductHandler(usecase usecase.ProductUsecase, log *slog.Logger) *ProductHandler {
	return &ProductHandler{usecase: usecase, log: log}
}

// Create godoc
// @Summary Create a new product
// @Tags products
// @Accept json
// @Produce json
// @Param request body CreateProductRequest true "Product data"
// @Success 201 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Router /products [post]
func (h *ProductHandler) Create(c *gin.Context) {
	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Warn("validation failed",
			slog.String("error", err.Error()),
			slog.String("path", c.FullPath()),
		)
		response.ValidationErrorResponse(c, err)
		return
	}

	product := &entity.Product{
		Name:  req.Name,
		Type:  req.Type,
		Price: req.Price,
		Stock: req.Stock,
	}

	if err := h.usecase.Create(product); err != nil {
		response.HandleError(c, h.log, err)
		return
	}

	c.JSON(http.StatusCreated, response.SuccessResponse{
		Message: "product created",
		Data:    product,
	})
}

// FindAll godoc
// @Summary Get all products
// @Tags products
// @Produce json
// @Param name query string false "Search by name"
// @Param type query string false "Filter by type (Sayuran,Protein, Buah, Snack)"
// @Param sort_by query string false "Sort by field (name, price, created_at)"
// @Param sort_dir query string false "Sort direction (asc, desc)"
// @Success 200 {object} response.SuccessResponse
// @Router /products [get]
func (h *ProductHandler) FindAll(c *gin.Context) {
	var query ProductQueryRequest
	if err := c.ShouldBindQuery(&query); err != nil {
		response.ValidationErrorResponse(c, err)
		return
	}
	filter := repository.ProductFilter{
		Name:    query.Name,
		Type:    entity.ProductType(query.Type),
		SortBy:  query.SortBy,
		SortDir: query.SortDir,
	}

	products, err := h.usecase.FindAll(filter)
	if err != nil {
		response.HandleError(c, h.log, err)
		return
	}

	c.JSON(http.StatusOK, response.SuccessResponse{
		Message: "products retrieved",
		Data:    products,
	})
}

// FindByID godoc
// @Summary Get product by ID
// @Tags products
// @Produce json
// @Param id path string true "Product ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /products/{id} [get]
func (h *ProductHandler) FindByID(c *gin.Context) {
	id := c.Param("id")
	if !isValidUUID(id) {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{
			Error: "invalid product ID format",
			Code:  "INVALID_ID",
		})
		return
	}

	product, err := h.usecase.FindByID(id)
	if err != nil {
		response.HandleError(c, h.log, err)
		return
	}

	c.JSON(http.StatusOK, response.SuccessResponse{
		Message: "product retrieved",
		Data:    product,
	})
}

// Update godoc
// @Summary Update a product
// @Tags products
// @Accept json
// @Produce json
// @Param id path string true "Product ID"
// @Param request body UpdateProductRequest true "Updated product data"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /products/{id} [put]
func (h *ProductHandler) Update(c *gin.Context) {
	id := c.Param("id")
	if !isValidUUID(id) {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{
			Error: "invalid product ID format",
			Code:  "INVALID_ID",
		})
		return
	}

	var req UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Warn("validation failed",
			slog.String("error", err.Error()),
			slog.String("path", c.FullPath()),
		)
		response.ValidationErrorResponse(c, err)
		return
	}

	product := &entity.Product{
		ID:    id,
		Name:  req.Name,
		Type:  req.Type,
		Price: req.Price,
		Stock: req.Stock,
	}

	if err := h.usecase.Update(product); err != nil {
		response.HandleError(c, h.log, err)
		return
	}

	c.JSON(http.StatusOK, response.SuccessResponse{
		Message: "product updated",
		Data:    product,
	})
}

// Delete godoc
// @Summary Delete a product
// @Tags products
// @Produce json
// @Param id path string true "Product ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /products/{id} [delete]
func (h *ProductHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if !isValidUUID(id) {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{
			Error: "invalid product ID format",
			Code:  "INVALID_ID",
		})
		return
	}

	if err := h.usecase.Delete(id); err != nil {
		response.HandleError(c, h.log, err)
		return
	}

	c.JSON(http.StatusOK, response.SuccessResponse{
		Message: "product deleted",
	})
}

func isValidUUID(id string) bool {
	_, err := uuid.Parse(id)
	return err == nil
}
