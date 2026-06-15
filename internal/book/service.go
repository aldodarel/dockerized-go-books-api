package book

import (
	"context"
	"errors"
	"strings"
)

type Service interface {
	Create(ctx context.Context, req CreateBookRequest) (Book, error)
	FindAll(ctx context.Context, params ListBooksParams) (ListBooksResult, error)
	FindByID(ctx context.Context, id int) (Book, error)
	Update(ctx context.Context, id int, req UpdateBookRequest) (Book, error)
	Delete(ctx context.Context, id int) error
}

type service struct {
	repository Repository
}

func NewService(repository Repository) Service {
	return &service{repository: repository}
}

func (s *service) Create(ctx context.Context, req CreateBookRequest) (Book, error) {
	if err := validateBook(req.Title, req.Author, req.Year); err != nil {
		return Book{}, err
	}

	return s.repository.Create(ctx, req)
}

func (s *service) FindAll(ctx context.Context, params ListBooksParams) (ListBooksResult, error) {
	params.Page = normalizeMin(params.Page, 1)
	params.PageSize = normalizeMin(params.PageSize, 10)
	if params.PageSize > 100 {
		params.PageSize = 100
	}
	if params.SortBy == "" {
		params.SortBy = "id"
	}
	if params.SortOrder == "" {
		params.SortOrder = "desc"
	}

	return s.repository.FindAll(ctx, params)
}

func (s *service) FindByID(ctx context.Context, id int) (Book, error) {
	return s.repository.FindByID(ctx, id)
}

func (s *service) Update(ctx context.Context, id int, req UpdateBookRequest) (Book, error) {
	if err := validateBook(req.Title, req.Author, req.Year); err != nil {
		return Book{}, err
	}

	return s.repository.Update(ctx, id, req)
}

func (s *service) Delete(ctx context.Context, id int) error {
	return s.repository.Delete(ctx, id)
}

func validateBook(title, author string, year int) error {
	if strings.TrimSpace(title) == "" {
		return errors.New("title is required")
	}

	if strings.TrimSpace(author) == "" {
		return errors.New("author is required")
	}

	if year <= 0 {
		return errors.New("year must be greater than 0")
	}

	return nil
}

func normalizeMin(value, fallback int) int {
	if value < fallback {
		return fallback
	}

	return value
}
