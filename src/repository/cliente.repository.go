package repository

import (
	"513-back-service/src/models"
	"fmt"

	"gorm.io/gorm"
)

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

	err := request.DB.Where("email = ?", email).First(&client)

	if err != nil {
		return nil, fmt.Errorf("Erro ao buscar cliente %v", err)
	}

	return &client, nil
}

func (request *ClienteRepository) FindClientByID(id string) (*models.Cliente, error) {
	var cliente models.Cliente

	err := request.DB.Where("ID = ?", id)

	if err != nil {
		return nil, fmt.Errorf("Usuário não encontrado %v", err)
	}

	return &cliente, nil
}
