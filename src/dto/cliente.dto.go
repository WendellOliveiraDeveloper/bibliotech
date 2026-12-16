package dto

import (
	"time"
)

type CreateClienteRequestDTO struct {
	Nome     string `json:"nome" binding:"required,min=2,max=100"`
	Email    string `json:"email" binding:"required,email"`
	Telefone string `json:"telefone" binding:"omitempty,min=8,max=20"`
}

type UpdateClienteRequestDTO struct {
	Nome     *string `json:"nome" binding:"omitempty,min=2,max=100"`
	Email    *string `json:"email" binding:"omitempty,email"`
	Telefone *string `json:"telefone" binding:"omitempty,min=8,max=20"`
}

type ClienteResponseDTO struct {
	ID         uint      `json:"id"`
	Nome       string    `json:"nome"`
	Email      string    `json:"email"`
	Telefone   string    `json:"telefone"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
	IsDesativo bool      `json:"isDesativado"`
}
