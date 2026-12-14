package models

type Usuario struct {
	ID       int    `json:"id" gorm:"primaryKey;autoIncrement"`
	Nome     string `json:"nome"`
	Email    string `json:"email" gorm:"unique"`
	Senha    string `json:"senha"`
	Telefone string `json:"telefone"`
}
