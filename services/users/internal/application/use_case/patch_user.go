package usecase

import (
	"errors"

	"github.com/PavelLymin/university-diploma-backend/services/users/internal/domain"
)

var ErrEmptyPatch = errors.New("at least one field must be provided")

type PatchUserInput struct {
	FullNameSet bool
	FullName    *string

	PhotoURLSet bool
	PhotoURL    *string
}

func (r PatchUserInput) Validate() error {
	if !r.FullNameSet && !r.PhotoURLSet {
		return ErrEmptyPatch
	}

	if r.FullNameSet && r.FullName == nil {
		return domain.ErrInvalidUserFullName
	}

	return nil
}
