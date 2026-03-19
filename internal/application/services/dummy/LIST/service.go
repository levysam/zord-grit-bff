package dummy

import (
	"go-skeleton/internal/application/domain/dummy"
	"go-skeleton/internal/application/services"
	"net/http"
)

type Service struct {
	services.BaseService
	response   *Response
	repository dummy.Repository
	pagProv    dummy.PaginationProvider
}

func NewService(log services.Logger, repository dummy.Repository, pagProv dummy.PaginationProvider) *Service {
	return &Service{
		BaseService: services.BaseService{
			Logger: log,
		},
		repository: repository,
		pagProv:    pagProv,
	}
}

func (s *Service) Execute(request Request) {
	if err := request.Validate(); err != nil {
		s.BadRequest(err.Error())
		return
	}
	if err := request.SetFiltersRules(); err != nil {
		s.BadRequest(err.Error())
		return
	}
	request.Domain.SetFilters(request.Filters)

	s.produceResponseRule(request)
}

func (s *Service) GetResponse() (*Response, *services.Error) {
	return s.response, s.Error
}

func (s *Service) produceResponseRule(request Request) {
	cursor := request.Data.Cursor
	limit := 25
	err, pagination := s.pagProv.PaginationHandler(request.Context, *request.Domain, cursor, limit)
	if err != nil {
		s.CustomError(http.StatusInternalServerError, err.Error())
		return
	}

	s.response = &Response{
		NextCursor: pagination.NextCursor,
		Data:       pagination.Data,
	}
}
