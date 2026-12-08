package request

import "github.com/PavelLymin/university-diploma-backend/pkg/nullable"

type PatchUserRequest struct {
	FullName nullable.Nullable[string] `json:"full_name"`
	PhotoURL nullable.Nullable[string] `json:"photo_url"`
}
