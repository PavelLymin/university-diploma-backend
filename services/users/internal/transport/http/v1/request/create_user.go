package request

type CreateUserDTO struct {
	PhoneNumber string  `json:"phone_number"`
	FullName    string  `json:"full_name"`
	PhotoURL    *string `json:"photo_url,omitempty"`
}
