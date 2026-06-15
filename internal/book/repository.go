package book

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Create(ctx context.Context, req CreateBookRequest) (Book, error)
	FindAll(ctx context.Context, params ListBooksParams) (ListBooksResult, error)
	FindByID(ctx context.Context, id int) (Book, error)
	Update(ctx context.Context, id int, req UpdateBookRequest) (Book, error)
	Delete(ctx context.Context, id int) error
}

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, req CreateBookRequest) (Book, error) {
	var book Book

	query := `
		INSERT INTO books (title, author, year)
		VALUES ($1, $2, $3)
		RETURNING id, title, author, year, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query, req.Title, req.Author, req.Year).Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&book.Year,
		&book.CreatedAt,
		&book.UpdatedAt,
	)

	return book, err
}

func (r *repository) FindAll(ctx context.Context, params ListBooksParams) (ListBooksResult, error) {
	whereClause, args := buildFilters(params)
	countQuery := `SELECT COUNT(*) FROM books` + whereClause

	var total int
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return ListBooksResult{}, err
	}

	query := fmt.Sprintf(`
		SELECT id, title, author, year, created_at, updated_at
		FROM books
		%s
		ORDER BY %s %s
		LIMIT $%d OFFSET $%d
	`, whereClause, sanitizeSortBy(params.SortBy), sanitizeSortOrder(params.SortOrder), len(args)+1, len(args)+2)

	queryArgs := append(args, params.PageSize, (params.Page-1)*params.PageSize)
	rows, err := r.db.Query(ctx, query, queryArgs...)
	if err != nil {
		return ListBooksResult{}, err
	}
	defer rows.Close()

	var books []Book

	for rows.Next() {
		var book Book

		err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.Author,
			&book.Year,
			&book.CreatedAt,
			&book.UpdatedAt,
		)
		if err != nil {
			return ListBooksResult{}, err
		}

		books = append(books, book)
	}

	if err := rows.Err(); err != nil {
		return ListBooksResult{}, err
	}

	totalPage := 0
	if total > 0 {
		totalPage = (total + params.PageSize - 1) / params.PageSize
	}

	return ListBooksResult{
		Items: books,
		Meta: Meta{
			Page:      params.Page,
			PageSize:  params.PageSize,
			Total:     total,
			TotalPage: totalPage,
		},
	}, nil
}

func (r *repository) FindByID(ctx context.Context, id int) (Book, error) {
	var book Book

	query := `
		SELECT id, title, author, year, created_at, updated_at
		FROM books
		WHERE id = $1
	`

	err := r.db.QueryRow(ctx, query, id).Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&book.Year,
		&book.CreatedAt,
		&book.UpdatedAt,
	)

	return book, err
}

func (r *repository) Update(ctx context.Context, id int, req UpdateBookRequest) (Book, error) {
	var book Book

	query := `
		UPDATE books
		SET title = $1, author = $2, year = $3, updated_at = CURRENT_TIMESTAMP
		WHERE id = $4
		RETURNING id, title, author, year, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query, req.Title, req.Author, req.Year, id).Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&book.Year,
		&book.CreatedAt,
		&book.UpdatedAt,
	)

	return book, err
}

func (r *repository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM books WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.New("book not found")
	}

	return nil
}

func buildFilters(params ListBooksParams) (string, []any) {
	filters := make([]string, 0, 2)
	args := make([]any, 0, 2)

	if params.Search != "" {
		args = append(args, "%"+strings.ToLower(params.Search)+"%")
		index := len(args)
		filters = append(filters, fmt.Sprintf("(LOWER(title) LIKE $%d OR LOWER(author) LIKE $%d)", index, index))
	}

	if params.Author != "" {
		args = append(args, "%"+strings.ToLower(params.Author)+"%")
		filters = append(filters, fmt.Sprintf("LOWER(author) LIKE $%d", len(args)))
	}

	if len(filters) == 0 {
		return "", args
	}

	return " WHERE " + strings.Join(filters, " AND "), args
}

func sanitizeSortBy(value string) string {
	switch value {
	case "title", "author", "year", "created_at", "updated_at":
		return value
	default:
		return "id"
	}
}

func sanitizeSortOrder(value string) string {
	if strings.EqualFold(value, "asc") {
		return "ASC"
	}

	return "DESC"
}
