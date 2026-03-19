package dummy

import (
	"context"
	"go-skeleton/internal/application/domain/dummy"
	"go-skeleton/internal/application/providers/filters"
)

type Request struct {
	Data    *Data
	Filters *filters.Filters
	Domain  *dummy.Dummy
	Context context.Context
}

type Data struct {
	Cursor string
	Name   string
	Email  string
}

func NewRequest(data *Data, filters *filters.Filters, ctx context.Context) Request {
	domain := &dummy.Dummy{}
	return Request{
		Data:    data,
		Filters: filters,
		Domain:  domain,
		Context: ctx,
	}
}

func (r *Request) Validate() error {
	return nil
}
