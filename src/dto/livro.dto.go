package dto

import (
	"time"
)

type CreateLivroDTO struct {
	Titulo     string    `json:"titulo" gorm:"not null"`
	Autor      string    `json:"autor"`
	Disponivel bool      `json:"disponivel" gorm:"default:true"`
	CreatedAt  time.Time `json:"createdAt"`
}

type UpdateLivroDTO struct {
	Titulo     *string `json:"titulo"`
	Autor      *string `json:"autor"`
	Disponivel *bool   `json:"disponivel"`
}

type ResponseLivroDTO struct {
	ID         uint      `json:"id"`
	Titulo     string    `json:"titulo"`
	Autor      string    `json:"autor"`
	Disponivel bool      `json:"disponivel"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdateAt   time.Time `json:"updatedAt"`
}
