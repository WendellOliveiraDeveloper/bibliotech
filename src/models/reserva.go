package models

import (
	"library-back-service/src/enums"
	"time"
)

type Reserva struct {
	ID            uint                `json:"id" gorm:"primaryKey;autoIncrement"`
	ClienteID     uint                `json:"clienteId" gorm:"not null;index"`
	LivroID       uint                `json:"livroId" gorm:"not null;index"`
	Livro         Livros              `json:"livro,omitempty"`
	DataReserva   time.Time           `json:"dataReserva"`
	DataDevolucao *time.Time          `json:"dataDevolucao"`
	Status        enums.StatusReserva `json:"status" gorm:"default:'ATIVA'"`
}
