package repository

import (
	"fmt"
	"library-back-service/src/models"

	"gorm.io/gorm"
)

type ReservaRepository struct {
	DB *gorm.DB
}

func NewReservaController(db *gorm.DB) *ReservaRepository {
	return &ReservaRepository{
		DB: db,
	}
}

func (r *ReservaRepository) CreateReserva(reserva *models.Reserva) error {
	return r.DB.Create(reserva).Error
}

func (r *ReservaRepository) FindReservaByID(id uint) (*models.Reserva, error) {
	var reserva models.Reserva

	err := r.DB.Where("ID = ?", id).First(&reserva).Error

	if err != nil {
		return nil, fmt.Errorf("Error! Reserva não encontrada! ID: %c %w", id, err)
	}

	return &reserva, nil
}

func (r *ReservaRepository) FindReservaByUserID(clienteID uint) ([]models.Reserva, error) {
	var reservas []models.Reserva

	if err := r.DB.Where("ClienteID = ?", clienteID).Find(&reservas).Error; err != nil {
		return nil, fmt.Errorf("Reservas não encontradas %w", err)
	}

	if len(reservas) == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	return reservas, nil
}

func (r *ReservaRepository) FindAllReservas() ([]models.Reserva, error) {
	var reservas []models.Reserva

	if err := r.DB.Find(&reservas).Error; err != nil {
		return nil, fmt.Errorf("Reservas não encontradas %w", err)
	}

	if len(reservas) == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	return reservas, nil
}
