package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"go-grpc-ecommerce-be/entity"
	"go-grpc-ecommerce-be/pb/common"
	"time"
)

type IProductRepository interface {
	CreateNewProduct(ctx context.Context, product *entity.Product) error
	GetProductById(ctx context.Context, id string) (*entity.Product, error)
	UpdateProduct(ctx context.Context, product *entity.Product) error
	DeleteProduct(ctx context.Context, id string, deletedAt time.Time, deletedBy string) error
	GetProductPagination(ctx context.Context, pagination *common.PaginationRequest) ([]*entity.Product, *common.PaginationResponse, error)
	GetProductPaginationAdmin(ctx context.Context, pagination *common.PaginationRequest) ([]*entity.Product, *common.PaginationResponse, error)
	GetProductHighlight(ctx context.Context) ([]*entity.Product, error)
}

type productRepository struct {
	db *sql.DB
}

func (pr *productRepository) CreateNewProduct(ctx context.Context, product *entity.Product) error {
	_, err := pr.db.ExecContext(
		ctx,
		"INSERT INTO \"product\" (id, name, price, description, image_file_name, created_at, created_by, updated_at, updated_by, deleted_at, deleted_by,is_deleted) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)",
		product.Id,
		product.Name,
		product.Price,
		product.Description,
		product.ImageFileName,
		product.CreatedAt,
		product.CreatedBy,
		product.UpdatedAt,
		product.UpdatedBy,
		product.DeleteAt,
		product.DeletedBy,
		product.IsDeleted,
	)
	if err != nil {
		return err
	}
	return nil
}

func (pr *productRepository) GetProductById(ctx context.Context, id string) (*entity.Product, error) {
	var productEntity entity.Product
	row := pr.db.QueryRowContext(
		ctx,
		"SELECT id, name, price, description, image_file_name FROM \"product\" WHERE id = $1 AND is_deleted IS false", id,
	)
	if row.Err() != nil {
		return nil, row.Err()
	}

	err := row.Scan(
		&productEntity.Id,
		&productEntity.Name,
		&productEntity.Price,
		&productEntity.Description,
		&productEntity.ImageFileName,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &productEntity, nil
}

func (pr *productRepository) UpdateProduct(ctx context.Context, product *entity.Product) error {
	_, err := pr.db.ExecContext(
		ctx,
		"UPDATE \"product\" SET name = $2, price = $3, description = $4, image_file_name = $5, updated_at = $6, updated_by = $7 WHERE id = $1",
		product.Id,
		product.Name,
		product.Price,
		product.Description,
		product.ImageFileName,
		product.UpdatedAt,
		product.UpdatedBy,
	)
	if err != nil {
		return err
	}
	return nil
}

func (pr *productRepository) DeleteProduct(ctx context.Context, id string, deletedAt time.Time, deletedBy string) error {
	_, err := pr.db.ExecContext(
		ctx,
		"UPDATE \"product\" SET deleted_at = $2, deleted_by = $3, is_deleted = true WHERE id = $1",
		id,
		deletedAt,
		deletedBy,
	)
	if err != nil {
		return err
	}
	return nil
}

func (pr *productRepository) GetProductPagination(ctx context.Context, pagination *common.PaginationRequest) ([]*entity.Product, *common.PaginationResponse, error) {
	row := pr.db.QueryRowContext(ctx, "select count(*) from product where is_deleted = false")
	if row.Err() != nil {
		return nil, nil, row.Err()
	}

	var totalCount int
	err := row.Scan(&totalCount)
	if row.Err() != nil {
		return nil, nil, row.Err()
	}

	offset := (pagination.CurrentPage - 1) * pagination.ItemPerPage
	totalPages := (totalCount + int(pagination.ItemPerPage) - 1) / int(pagination.ItemPerPage)

	rows, err := pr.db.QueryContext(
		ctx,
		"select id, name, description, price, image_file_name from product where is_deleted = false order by created_at desc limit $1 offset $2",
		pagination.ItemPerPage,
		offset,
	)
	if err != nil {
		return nil, nil, err
	}

	var products []*entity.Product = make([]*entity.Product, 0)

	for rows.Next() {
		var product entity.Product

		err = rows.Scan(
			&product.Id,
			&product.Name,
			&product.Description,
			&product.Price,
			&product.ImageFileName)
		if err != nil {
			return nil, nil, err
		}

		products = append(products, &product)
	}

	paginationResponse := &common.PaginationResponse{
		CurrentPage:    pagination.CurrentPage,
		ItemPerPage:    int64(pagination.ItemPerPage),
		TotalItemCount: int32(totalCount),
		TotalPageCount: int32(totalPages),
	}
	return products, paginationResponse, nil
}

func (pr *productRepository) GetProductPaginationAdmin(ctx context.Context, pagination *common.PaginationRequest) ([]*entity.Product, *common.PaginationResponse, error) {
	row := pr.db.QueryRowContext(ctx, "select count(*) from product where is_deleted = false")
	if row.Err() != nil {
		return nil, nil, row.Err()
	}

	var totalCount int
	err := row.Scan(&totalCount)
	if row.Err() != nil {
		return nil, nil, row.Err()
	}

	offset := (pagination.CurrentPage - 1) * pagination.ItemPerPage
	totalPages := (totalCount + int(pagination.ItemPerPage) - 1) / int(pagination.ItemPerPage)

	allowedSorts := map[string]bool{
		"name":        true,
		"description": true,
		"price":       true,
	}

	orderQuery := "order by created_at desc"
	if pagination.Sort != nil && allowedSorts[pagination.Sort.Field] {
		direction := "asc"
		if pagination.Sort.Direction == "desc" {
			direction = "desc"
		}
		orderQuery = fmt.Sprintf("order by %s %s", pagination.Sort.Field, direction)
	}

	baseQuery := fmt.Sprintf("select id, name, description, price, image_file_name from product where is_deleted = false %s limit $1 offset $2", orderQuery)
	rows, err := pr.db.QueryContext(
		ctx,
		baseQuery,
		pagination.ItemPerPage,
		offset,
	)
	if err != nil {
		return nil, nil, err
	}

	var products []*entity.Product = make([]*entity.Product, 0)

	for rows.Next() {
		var product entity.Product

		err = rows.Scan(
			&product.Id,
			&product.Name,
			&product.Description,
			&product.Price,
			&product.ImageFileName)
		if err != nil {
			return nil, nil, err
		}

		products = append(products, &product)
	}

	paginationResponse := &common.PaginationResponse{
		CurrentPage:    pagination.CurrentPage,
		ItemPerPage:    int64(pagination.ItemPerPage),
		TotalItemCount: int32(totalCount),
		TotalPageCount: int32(totalPages),
	}
	return products, paginationResponse, nil
}

func (pr *productRepository) GetProductHighlight(ctx context.Context) ([]*entity.Product, error) {
	rows, err := pr.db.QueryContext(ctx, "select id, name, description, price, image_file_name from product where is_deleted = false order by created_at desc limit 3")
	if err != nil {
		return nil, err
	}

	var product []*entity.Product = make([]*entity.Product, 0)
	for rows.Next() {
		var productEntity entity.Product

		err = rows.Scan(
			&productEntity.Id,
			&productEntity.Name,
			&productEntity.Description,
			&productEntity.Price,
			&productEntity.ImageFileName,
		)
		if err != nil {
			return nil, err
		}

		product = append(product, &productEntity)
	}

	return product, nil
}

func NewProductRepository(db *sql.DB) IProductRepository {
	return &productRepository{
		db: db,
	}
}
