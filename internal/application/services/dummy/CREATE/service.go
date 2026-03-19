package dummy

import (
	"go-skeleton/internal/application/domain/dummy"
	"go-skeleton/internal/application/services"
)

type Service struct {
	services.BaseService
	response   *Response
	repository dummy.Repository
	idCreator  services.IdCreator
}

func NewService(log services.Logger, repository dummy.Repository, idCreator services.IdCreator) *Service {
	return &Service{
		BaseService: services.BaseService{
			Logger: log,
		},
		repository: repository,
		idCreator:  idCreator,
	}
}

func (s *Service) Execute(request *Request) {
	if err := request.Validate(); err != nil {
		s.BadRequest(err.Error())
		return
	}
	s.produceResponseRule(request)
}

func (s *Service) GetResponse() (*Response, *services.Error) {
	return s.response, s.Error
}

func (s *Service) produceResponseRule(request *Request) {
	data := request.Data
	dummyData := request.Domain
	dummyData.ID = s.idCreator.Create()
	dummyData.DummyName = data.DummyName
	dummyData.Email = data.Email

	err := s.repository.Create(request.Context, *dummyData)
	if err != nil {
		s.InternalServerError("error on create", err)
		return
	}

	s.response = &Response{
		Data: *dummyData,
	}
}
