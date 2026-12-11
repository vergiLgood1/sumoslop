package store

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// ProductRow is one stored product.
type ProductRow struct {
	ID          int64
	PhotoURL    string
	Name        string
	Description string
	Category    string
	Price       int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

const productColumns = `id, photo_url, name, description, category, price, created_at, updated_at`

func scanProduct(row pgx.Row) (ProductRow, error) {
	var p ProductRow
	err := row.Scan(&p.ID, &p.PhotoURL, &p.Name, &p.Description, &p.Category, &p.Price, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ProductRow{}, ErrNotFound
	}
	return p, err
}

// ListProductsParams filters the catalogue query.
type ListProductsParams struct {
	Page       int
	Limit      int
	Categories []string
	Search     string
	Sort       string
}

// ListProducts returns a page of products and the total matching count.
func ListProducts(ctx context.Context, db DBTX, p ListProductsParams) ([]ProductRow, int, error) {
	args := []any{}
	where := []string{"1=1"}

	if len(p.Categories) > 0 {
		args = append(args, p.Categories)
		where = append(where, "category = ANY($"+strconv.Itoa(len(args))+")")
	}
	if p.Search != "" {
		args = append(args, "%"+p.Search+"%")
		n := "$" + strconv.Itoa(len(args))
		where = append(where, "(name ILIKE "+n+" OR description ILIKE "+n+")")
	}
	clause := strings.Join(where, " AND ")

	var total int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM products WHERE `+clause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	order := "created_at DESC, id DESC"
	switch p.Sort {
	case "created_at":
		order = "created_at ASC, id ASC"
	case "name":
		order = "name ASC, id ASC"
	case "-name":
		order = "name DESC, id DESC"
	case "price":
		order = "price ASC, id ASC"
	case "-price":
		order = "price DESC, id DESC"
	}

	args = append(args, p.Limit, (p.Page-1)*p.Limit)
	rows, err := db.Query(ctx, `SELECT `+productColumns+` FROM products WHERE `+clause+
		` ORDER BY `+order+` LIMIT $`+strconv.Itoa(len(args)-1)+` OFFSET $`+strconv.Itoa(len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]ProductRow, 0, p.Limit)
	for rows.Next() {
		row, err := scanProduct(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, row)
	}
	return out, total, rows.Err()
}

// GetProduct returns one product by id.
func GetProduct(ctx context.Context, db DBTX, id int64) (ProductRow, error) {
	return scanProduct(db.QueryRow(ctx, `SELECT `+productColumns+` FROM products WHERE id = $1`, id))
}

// InsertProduct writes a product.
func InsertProduct(ctx context.Context, db DBTX, p ProductRow) (ProductRow, error) {
	return scanProduct(db.QueryRow(ctx, `INSERT INTO products (photo_url, name, description, category, price)
		VALUES ($1, $2, $3, $4, $5) RETURNING `+productColumns,
		p.PhotoURL, p.Name, p.Description, p.Category, p.Price))
}

// UpdateProduct replaces the writable fields of a product.
func UpdateProduct(ctx context.Context, db DBTX, id int64, p ProductRow) (ProductRow, error) {
	return scanProduct(db.QueryRow(ctx, `UPDATE products SET photo_url = $2, name = $3, description = $4,
		category = $5, price = $6, updated_at = now() WHERE id = $1 RETURNING `+productColumns,
		id, p.PhotoURL, p.Name, p.Description, p.Category, p.Price))
}

// DeleteProduct removes a product, reporting ErrNotFound when no row matched.
func DeleteProduct(ctx context.Context, db DBTX, id int64) error {
	tag, err := db.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// CountProducts reports the catalogue size.
func CountProducts(ctx context.Context, db DBTX) (int64, error) {
	var n int64
	err := db.QueryRow(ctx, `SELECT count(*) FROM products`).Scan(&n)
	return n, err
}
