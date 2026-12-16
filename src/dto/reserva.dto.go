package dto

import (
	"library-back-service/src/enums"
	"library-back-service/src/models"
	"time"
)

type CreateReservaDTO struct {
	ClienteID     uint       `json:"clienteId" gorm:"not null;index"`
	LivroID       uint       `json:"livroId" gorm:"not null;index"`
	DataReserva   time.Time  `json:"dataReserva"`
	DataDevolucao *time.Time `json:"dataDevolucao"`
}

type UpdateReservaDTO struct {
	ClienteID     *uint                `json:"clienteId" gorm:"not null;index"`
	LivroID       *uint                `json:"livroId" gorm:"not null;index"`
	DataDevolucao *time.Time           `json:"dataDevolucao"`
	Status        *enums.StatusReserva `json:"status" gorm:"default:'ATIVA'"`
}

type ResponseReservaDTO struct {
	ID            uint                `json:"id" gorm:"primaryKey;autoIncrement"`
	ClienteID     uint                `json:"clienteId" gorm:"not null;index"`
	LivroID       uint                `json:"livroId" gorm:"not null;index"`
	Livro         models.Livros       `json:"livro,omitempty"`
	DataReserva   time.Time           `json:"dataReserva"`
	DataDevolucao time.Time           `json:"dataDevolucao"`
	Status        enums.StatusReserva `json:"status" gorm:"default:'ATIVA'"`
}
