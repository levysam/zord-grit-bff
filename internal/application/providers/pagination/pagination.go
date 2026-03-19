package pagination

import (
	"context"
	"errors"
	"go-skeleton/internal/application/providers/filters"
)

type IPaginationProvider[Row any] interface {
	PaginationHandler(ctx context.Context, row Row, cursor string, limit int) (error, *Pagination[Row])
}

type Pagination[Row any] struct {
	NextCursor string
	Data       *[]Row
}

type Domain interface {
	Schema() string
	GetFilters() filters.Filters
	SoftDelete() string
}

type IPaginationRepository[Row any] interface {
	List(ctx context.Context, domain Row, limit int, cursor string) (*[]Row, string, error)
}

type Provider[Row Domain] struct {
	repo IPaginationRepository[Row]
}

func NewPaginationProvider[Row Domain](repo IPaginationRepository[Row]) *Provider[Row] {
	return &Provider[Row]{
		repo: repo,
	}
}

func (pp *Provider[Row]) PaginationHandler(ctx context.Context, row Row, cursor string, limit int) (error, *Pagination[Row]) {
	listData, nextCursor, err := pp.repo.List(ctx, row, limit, cursor)
	if err != nil {
		return errors.New("error on data list with cursor"), nil
	}

	return nil, &Pagination[Row]{
		NextCursor: nextCursor,
		Data:       listData,
	}
}
