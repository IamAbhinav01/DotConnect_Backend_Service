package dto

type ChannelCreationDTO struct {
	Name        string `json:"name" validate:"required,min=3,max=80"`
	Public      *bool   `json:"public" validate:"omitempty"` 
}

type ChannelUpdationDTO struct {
	Name        string `json:"name" validate:"omitempty,min=3,max=80"`
	Public      *bool   `json:"public" validate:"omitempty"`
}

type ChannelMemberDTO struct{
	UserID string `json:"userId" validate:"required"`
	Role   string `json:"role" validate:"omitempty,oneof=admin member owner"`
}

