package models

type Task struct {
	ID        int    `json:"id"`
	Titulo    string `json:"titulo"`
	Descricao string `json:"descricao"`
	UsuarioID int    `json:"usuario_id"`
	Status    bool   `json:"status"`
}
