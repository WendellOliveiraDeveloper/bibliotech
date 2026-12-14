package models

type Task struct {
	ID        int    `json:"id"`
	Titulo    string `json:"titulo"`
	Descricao string `json:"descricao"`
	UsuarioID int    `json:"usuario_id"`
	Status    bool   `json:"status"`
}

const (
	TableName        = "tasks"
	CreateTableQuery = `
	CREATE TABLE IF NOT EXISTS tasks (
		id SERIAL PRIMARY KEY,
		titulo VARCHAR(255) NOT NULL,
		descricao TEXT,
		usuario_id INTEGER REFERENCES users(id),
		status BOOLEAN DEFAULT FALSE
	)
	`
)
