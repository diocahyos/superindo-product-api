package handler

import "superindo-product-api/internal/product/entity"

// CreateProductRequest is the payload for creating a product.
type CreateProductRequest struct {
	Name  string             `json:"name" binding:"required"`
	Type  entity.ProductType `json:"type" binding:"required"`
	Price int                `json:"price" binding:"required,gt=0"`
	Stock int                `json:"stock" binding:"required,gte=0"`
}

// UpdateProductRequest is the payload for updating a product.
type UpdateProductRequest struct {
	Name  string             `json:"name" binding:"required"`
	Type  entity.ProductType `json:"type" binding:"required"`
	Price int                `json:"price" binding:"required,gt=0"`
	Stock int                `json:"stock" binding:"required,gte=0"`
}

// ProductQueryRequest holds query parameters for filtering,searching, and sorting
type ProductQueryRequest struct {
	Name    string `form:"name"`
	Type    string `form:"type"`
	SortBy  string `form:"sort_by"`
	SortDir string `form:"sort_dir"`
}
