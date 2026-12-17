package models

import (
	"time"
)

type Livros struct {
	ID         uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Titulo     string    `json:"titulo" gorm:"not null"`
	Autor      string    `json:"autor"`
	Disponivel bool      `json:"disponivel" gorm:"default:true"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `jsons:"updatedAt"`
}
