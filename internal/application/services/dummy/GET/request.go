package dummy

import (
	"context"
	"go-skeleton/internal/application/domain/dummy"
)

type Data struct {
	ID string `param:"id"`
}

type Request struct {
	Data    *Data
	Client  string
	Domain  *dummy.Dummy
	Context context.Context
}

func NewRequest(data *Data, ctx context.Context) Request {
	domain := &dummy.Dummy{}
	return Request{
		Data:    data,
		Domain:  domain,
		Context: ctx,
	}
}

func (r *Request) Validate() error {
	return nil
}
