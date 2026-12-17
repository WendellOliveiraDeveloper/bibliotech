package repository

import (
	"fmt"
	"library-back-service/src/models"

	"gorm.io/gorm"
)

type LivroRepository struct {
	DB *gorm.DB
}

func NewLivroRepository(db *gorm.DB) *LivroRepository {
	return &LivroRepository{
		DB: db,
	}
}

func (r *LivroRepository) CreateLivro(livro models.Livros) error {
	return r.DB.Create(livro).Error
}

func (r *LivroRepository) FindLivroByID(id uint) (*models.Livros, error) {
	var livro models.Livros

	err := r.DB.Where("ID = ?", id).First(&livro).Error

	if err != nil {
		return nil, fmt.Errorf("Error! livro não encontrado! %w", err)
	}

	return &livro, err
}

func (r *LivroRepository) FindLivroByTitulo(titulo string) (*models.Livros, error) {
	var livro models.Livros

	err := r.DB.Where("titulo = ?", titulo).First(&livro).Error

	if err != nil {
		return nil, fmt.Errorf("Livro não encontrado %w", err)
	}

	return &livro, err
}
