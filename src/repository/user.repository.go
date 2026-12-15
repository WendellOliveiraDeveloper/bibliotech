package repository

import (
	"library-back-service/src/models"
	_ "database/sql"
	_ "errors"
	"fmt"

	"gorm.io/gorm"
)

type UserRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		DB: db,
	}
}

func (r *UserRepository) CreateUser(user *models.Usuario) error {
	return r.DB.Create(user).Error
}

func (r *UserRepository) GetUserByEmail(email string) (*models.Usuario, error) {
	var user models.Usuario

	err := r.DB.Where("email = ?", email).First(&user).Error

	if err != nil {
		return nil, fmt.Errorf("Erro ao buscar usuário pelo email: %w", err)
	}

	return &user, nil
}

func (request *UserRepository) GetUserByID(id string) (*models.Usuario, error) {
	var user models.Usuario

	err := request.DB.Where("ID = ?", id).First(&user).Error

	if err != nil {
		return nil, fmt.Errorf("Usuário não encontrado %w", err)
	}

	return &user, nil
}

func (r *UserRepository) UpdateUser(user *models.Usuario) error {
	resultado := r.DB.Model(&models.Usuario{}).
		Where("id = ?", user.ID).
		Updates(map[string]interface{}{
			"nome":     user.Nome,
			"username": user.Username,
			"email":    user.Email,
		})

	if resultado.Error != nil {
		return resultado.Error
	}

	if resultado.RowsAffected == 0 {
		return fmt.Errorf("Nenhum usuário atualizado, id %v não encontrado", user.ID)
	}

	return nil
}

func (r *UserRepository) UpdateUserPassword(user *models.Usuario) error {
	result := r.DB.Model(&models.Usuario{}).
		Where("id = ?", user.ID).
		Updates(map[string]interface{}{
			"senha": user.Senha,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("Nenhum usuário que teve sua senha atualizada %v", user.ID)
	}

	return nil
}

func (r *UserRepository) DeleteUserByID(id string) error {
	result := r.DB.Where("id = ?", id).Delete(&models.Usuario{})

	if result.Error != nil {
		return fmt.Errorf("erro ao deletar usuário %s: %w", id, result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("usuário não existente na base de dados: %s", id)
	}

	return nil
}

func (r *UserRepository) GetAllUsers() ([]models.Usuario, error) {
	var users []models.Usuario
	if err := r.DB.Find(&users).Error; err != nil {
		return nil, fmt.Errorf("failed to retrieve users: %w", err)
	}

	return users, nil
}
