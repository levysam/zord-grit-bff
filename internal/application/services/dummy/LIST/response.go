package dummy

import (
	domain "go-skeleton/internal/application/domain/dummy"
)

type Response struct {
	NextCursor string
	Data       *[]domain.Dummy
}
