package repository

import (
	"errors"
	"fmt"
	"library-back-service/src/models"

	"gorm.io/gorm"
)

var ErrClienteNotFound = errors.New("cliente não encontrado")

type ClienteRepository struct {
	DB *gorm.DB
}

func NewClientRepository(db *gorm.DB) *ClienteRepository {
	return &ClienteRepository{
		DB: db,
	}
}

func (request *ClienteRepository) CreateClient(cliente *models.Cliente) error {
	return request.DB.Create(cliente).Error
}

func (request *ClienteRepository) UpdateClient(cliente *models.Cliente) error {
	resultQuery := request.DB.Model(&models.Cliente{}).
		Where("ID = ?", cliente.ID).
		Updates(map[string]interface{}{
			"nome":     cliente.Nome,
			"email":    cliente.Email,
			"telefone": cliente.Telefone,
		})

	if resultQuery.Error != nil {
		return resultQuery.Error
	}

	if resultQuery.RowsAffected == 0 {
		return fmt.Errorf("Nenhum cliente atualizado %v", cliente.ID)
	}

	return nil
}

func (request *ClienteRepository) FindClientByEmail(email string) (*models.Cliente, error) {
	var client models.Cliente

	if err := request.DB.Where("email = ?", email).First(&client); err != nil {
		return nil, fmt.Errorf("Erro ao buscar cliente %v", err)
	}

	return &client, nil
}

func (r *ClienteRepository) DesativaCliente(id uint) error {
	resultado := r.DB.Where("ID = ?", id).Update("isDesativado", true)

	if resultado.Error != nil {
		return resultado.Error
	}

	if resultado.RowsAffected == 0 {
		return fmt.Errorf("Nenhum usuário atualizado, id %v não encontrado", id)
	}

	return nil
}

func (r *ClienteRepository) FindClientByID(id uint) (*models.Cliente, error) {
	var cliente models.Cliente

	if err := r.DB.First(&cliente, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrClienteNotFound
		}
		return nil, fmt.Errorf("erro ao buscar cliente: %w", err)
	}

	return &cliente, nil
}
