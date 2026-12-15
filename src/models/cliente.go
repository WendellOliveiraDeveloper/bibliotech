package models

import "time"

type Cliente struct {
	ID         uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Nome       string    `json:"nome" gorm:"not null"`
	Email      string    `json:"email" gorm:"uniqueIndex;not null"`
	Telefone   string    `json:"telefone"`
	UsuarioID  uint      `json:"usuarioId" gorm:"not null;index"`
	Reservas   []Reserva `json:"reservas,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
	IsDesativo bool      `json:"isDesativado" gorm:"default:false"`
}
