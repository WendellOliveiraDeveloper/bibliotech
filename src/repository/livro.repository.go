package repository

import (
	"fmt"
	"library-back-service/src/models"
	"time"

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

func (r *LivroRepository) CreateLivro(livro *models.Livros) error {
	return r.DB.Create(livro).Error
}

func (r *LivroRepository) UpdateLivroByID(livro *models.Livros) error {
	resultQuery := r.DB.Model(&models.Livros{}).
		Where("ID = ?", livro.ID).
		Updates(map[string]interface{}{
			"titulo":     livro.Titulo,
			"autor":      livro.Autor,
			"disponivel": livro.Disponivel,
		})

	livro.UpdatedAt = time.Now()

	if resultQuery.Error != nil {
		return resultQuery.Error
	}

	if resultQuery.RowsAffected == 0 {
		return fmt.Errorf("Nenhum livro atualizado %v", livro.ID)
	}

	return nil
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

func (r *LivroRepository) GetAllLivros() ([]models.Livros, error) {
	var livros []models.Livros

	if err := r.DB.Find(&livros).Error; err != nil {
		return nil, fmt.Errorf("failed to retrieve books: %w", err)
	}

	return livros, nil
}
