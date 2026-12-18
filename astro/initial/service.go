package initial

import (
	"fmt"

	"github.com/xydojhuk/Kosmika/astro/eop"
)

type Service struct {
	eopData *eop.Series
}

func NewService(eopData *eop.Series) (*Service, error) {
	if eopData == nil {
		return nil, fmt.Errorf("EOP data is not loaded")
	}

	return &Service{
		eopData: eopData,
	}, nil
}
