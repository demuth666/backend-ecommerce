package handler

import (
	"context"
	"go-grpc-ecommerce-be/internal/service"
	"go-grpc-ecommerce-be/internal/utils"
	"go-grpc-ecommerce-be/pb/product"
)

type ProductHandler struct {
	product.UnimplementedProductServiceServer

	productService service.IProductService
}

func (ph *ProductHandler) CreateProduct(ctx context.Context, request *product.CreateProductRequest) (*product.CreateProductResponse, error) {
	validationErrors, err := utils.CheckValidation(request)
	if err != nil {
		return nil, err
	}
	if validationErrors != nil {
		return &product.CreateProductResponse{
			Base: utils.ValidationErrorResponse(validationErrors),
		}, nil
	}

	res, err := ph.productService.CreateProduct(ctx, request)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func (ph *ProductHandler) GetProduct(ctx context.Context, request *product.GetProductRequest) (*product.GetProductResponse, error) {
	validationErrors, err := utils.CheckValidation(request)
	if err != nil {
		return nil, err
	}
	if validationErrors != nil {
		return &product.GetProductResponse{
			Base: utils.ValidationErrorResponse(validationErrors),
		}, nil
	}

	res, err := ph.productService.GetProduct(ctx, request)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func (ph *ProductHandler) UpdateProduct(ctx context.Context, request *product.UpdateProductRequest) (*product.UpdateProductResponse, error) {
	validationErrors, err := utils.CheckValidation(request)
	if err != nil {
		return nil, err
	}
	if validationErrors != nil {
		return &product.UpdateProductResponse{
			Base: utils.ValidationErrorResponse(validationErrors),
		}, nil
	}

	res, err := ph.productService.UpdateProduct(ctx, request)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func (ph *ProductHandler) DeleteProduct(ctx context.Context, request *product.DeleteProductRequest) (*product.DeleteProductResponse, error) {
	validationErrors, err := utils.CheckValidation(request)
	if err != nil {
		return nil, err
	}
	if validationErrors != nil {
		return &product.DeleteProductResponse{
			Base: utils.ValidationErrorResponse(validationErrors),
		}, nil
	}

	res, err := ph.productService.DeleteProduct(ctx, request)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func (ph *ProductHandler) ListProducts(ctx context.Context, request *product.ListProductsRequest) (*product.ListProductsResponse, error) {
	validationErrors, err := utils.CheckValidation(request)
	if err != nil {
		return nil, err
	}
	if validationErrors != nil {
		return &product.ListProductsResponse{
			Base: utils.ValidationErrorResponse(validationErrors),
		}, nil
	}

	res, err := ph.productService.ListProduct(ctx, request)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func (ph *ProductHandler) ListProductsAdmin(ctx context.Context, request *product.ListProductsAdminRequest) (*product.ListProductsAdminResponse, error) {
	validationErrors, err := utils.CheckValidation(request)
	if err != nil {
		return nil, err
	}
	if validationErrors != nil {
		return &product.ListProductsAdminResponse{
			Base: utils.ValidationErrorResponse(validationErrors),
		}, nil
	}

	res, err := ph.productService.ListProductAdmin(ctx, request)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func (ph *ProductHandler) HighlightProduct(ctx context.Context, request *product.HighlightProductRequest) (*product.HighlightProductResponse, error) {
	validationErrors, err := utils.CheckValidation(request)
	if err != nil {
		return nil, err
	}
	if validationErrors != nil {
		return &product.HighlightProductResponse{
			Base: utils.ValidationErrorResponse(validationErrors),
		}, nil
	}

	res, err := ph.productService.HighlightProduct(ctx, request)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func NewProductHandler(productService service.IProductService) *ProductHandler {
	return &ProductHandler{
		productService: productService,
	}
}
