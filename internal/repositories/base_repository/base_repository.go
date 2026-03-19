package base_repository

import (
	"context"
	"encoding/json"
	"fmt"
	"go-skeleton/internal/application/providers/filters"
	"strings"
)

type GritClient interface {
	Request(ctx context.Context, domainName string, method string, path string, body any, target any) (json.RawMessage, error)
}

type Logger interface {
	Error(Error error, Context ...string)
	ErrorWithData(Error error, data any, Context ...string)
}

type Domain interface {
	Schema() string
	GetFilters() filters.Filters
	SoftDelete() string
}

type BaseRepository[dom Domain] interface {
	Get(ctx context.Context, domain dom, field string, value string) (*dom, error)
	Create(ctx context.Context, data dom) error
	List(ctx context.Context, domain dom, limit int, cursor string) (*[]dom, string, error)
	Search(ctx context.Context, domain dom, field string, value string) (*[]dom, error)
	Edit(ctx context.Context, data dom, field string, value string) (int, error)
	Delete(ctx context.Context, domain dom, field string, value string) error
}

type BaseRepo[dom Domain] struct {
	Grit   GritClient
	Logger Logger
}

func NewBaseRepository[dom Domain](grit GritClient, log Logger) *BaseRepo[dom] {
	return &BaseRepo[dom]{
		Grit:   grit,
		Logger: log,
	}
}

func (repo *BaseRepo[dom]) Get(ctx context.Context, domain dom, field string, value string) (*dom, error) {
	var result dom
	path := fmt.Sprintf("/%s/detail/%s", domain.Schema(), value)
	if field != "id" {
		path = fmt.Sprintf("/%s/list_one?%s=%s", domain.Schema(), field, value)
	}

	res, err := repo.Grit.Request(ctx, domain.Schema(), "GET", path, nil, &result)
	if err != nil {
		repo.Logger.ErrorWithData(err, res)
		return nil, err
	}
	return &result, nil
}

func (repo *BaseRepo[dom]) Create(ctx context.Context, data dom) error {
	path := fmt.Sprintf("/%s/add", data.Schema())
	res, err := repo.Grit.Request(ctx, data.Schema(), "POST", path, data, nil)
	if err != nil {
		repo.Logger.ErrorWithData(err, res)
	}
	return err
}

func (repo *BaseRepo[dom]) List(ctx context.Context, domain dom, limit int, cursor string) (*[]dom, string, error) {
	var result []dom
	path := fmt.Sprintf("/%s/list?limit=%d", domain.Schema(), limit)
	if cursor != "" {
		path += fmt.Sprintf("&cursor=%s", cursor)
	}
	
	f := domain.GetFilters()
	for _, df := range f.ParsedData {
		path += fmt.Sprintf("&filter=%s:%s:%s", df.Field, df.Operator, df.Value)
	}

	res, err := repo.Grit.Request(ctx, domain.Schema(), "GET", path, nil, &result)
	if err != nil {
		repo.Logger.ErrorWithData(err, res)
		return nil, "", err
	}

	nextCursor := ""
	if len(result) > 0 {
		var rawData []map[string]any
		json.Unmarshal(res, &rawData)
		if len(rawData) > 0 {
			lastElement := rawData[len(rawData)-1]
			if id, ok := lastElement["id"].(string); ok {
				nextCursor = id
			}
		}
	}

	return &result, nextCursor, nil
}

func (repo *BaseRepo[dom]) Edit(ctx context.Context, data dom, field string, value string) (int, error) {
	if field != "id" {
		return 0, fmt.Errorf("edit only supported by id")
	}
	path := fmt.Sprintf("/%s/edit/%s", data.Schema(), value)
	res, err := repo.Grit.Request(ctx, data.Schema(), "PATCH", path, data, nil)
	if err != nil {
		repo.Logger.ErrorWithData(err, res)
		return 0, err
	}
	return 1, nil
}

func (repo *BaseRepo[dom]) Delete(ctx context.Context, domain dom, field string, value string) error {
	if field != "id" {
		return fmt.Errorf("delete only supported by id")
	}
	path := fmt.Sprintf("/%s/delete/%s", domain.Schema(), value)
	res, err := repo.Grit.Request(ctx, domain.Schema(), "DELETE", path, nil, nil)
	if err != nil {
		repo.Logger.ErrorWithData(err, res)
	}
	return err
}

func (repo *BaseRepo[dom]) Count(ctx context.Context, data dom) (int64, error) {
	var result []struct {
		Total int64 `json:"total"`
	}
	path := fmt.Sprintf("/%s/select_raw", data.Schema())
	
	f := data.GetFilters()
	var filters []string
	for _, df := range f.ParsedData {
		filters = append(filters, fmt.Sprintf("%s:%s:%s", df.Field, df.Operator, df.Value))
	}
	if len(filters) > 0 {
		path += "?filter=" + strings.Join(filters, "&filter=")
	}

	body := map[string]any{
		"query": "count_active",
	}
	res, err := repo.Grit.Request(ctx, data.Schema(), "POST", path, body, &result)
	if err != nil {
		repo.Logger.ErrorWithData(err, res)
		return 0, err
	}
	if len(result) > 0 {
		return result[0].Total, nil
	}
	return 0, nil
}

func (repo *BaseRepo[dom]) Search(ctx context.Context, domain dom, field string, value string) (*[]dom, error) {
	var result []dom
	path := fmt.Sprintf("/%s/list?filter=%s:lik:%s&limit=25", domain.Schema(), field, value)
	res, err := repo.Grit.Request(ctx, domain.Schema(), "GET", path, nil, &result)
	if err != nil {
		repo.Logger.ErrorWithData(err, res)
		return nil, err
	}
	return &result, nil
}
