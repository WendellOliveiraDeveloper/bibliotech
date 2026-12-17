package useCase

import (
	"errors"
	"fmt"
	"library-back-service/src/dto"
	mapper "library-back-service/src/mappers"
	_ "library-back-service/src/models"
	"library-back-service/src/repository"
	"time"
)

var ErrEmailJaCadastrado = errors.New("já existe um cliente com esse e-mail")

type ClienteUseCase struct {
	repository *repository.ClienteRepository
}

func NewClienteUseCase(repo *repository.ClienteRepository) *ClienteUseCase {
	return &ClienteUseCase{
		repository: repo,
	}
}

func (uc *ClienteUseCase) CreateCliente(req *dto.CreateClienteRequestDTO, usuarioID uint) (*dto.ClienteResponseDTO, error) {
	_, err := uc.repository.FindClientByEmail(req.Email)
	if err == nil {
		return nil, ErrEmailJaCadastrado
	}
	if !errors.Is(err, repository.ErrClienteNotFound) {
		return nil, err
	}

	cliente := mapper.ToClienteModel(req, usuarioID)

	if err := uc.repository.CreateClient(cliente); err != nil {
		return nil, fmt.Errorf("erro ao criar cliente: %w", err)
	}

	resp := mapper.ToClienteResponse(cliente)
	return &resp, nil
}

func (uc *ClienteUseCase) FindClienteByID(id uint) (*dto.ClienteResponseDTO, error) {
	cliente, err := uc.repository.FindClientByID(id)

	if err != nil {
		return nil, fmt.Errorf("erro ao buscar cliente %w", err)
	}

	resp := mapper.ToClienteResponse(cliente)

	return &resp, nil
}

func (uc *ClienteUseCase) UpdateCliente(req *dto.UpdateClienteRequestDTO, usuarioID uint) (*dto.ClienteResponseDTO, error) {
	cliente, err := uc.repository.FindClientByID(usuarioID)

	if err != nil {
		return nil, err
	}

	mapper.ApplyClienteUpdate(cliente, req)

	cliente.UpdatedAt = time.Now()

	if err := uc.repository.UpdateClient(cliente); err != nil {
		return nil, err
	}

	resp := mapper.ToClienteResponse(cliente)

	return &resp, nil
}

func (uc *ClienteUseCase) DesativarCliente(clienteID uint) error {
	cliente, err := uc.repository.FindClientByID(clienteID)

	if err != nil {
		return err
	}

	uc.repository.DesativaCliente(clienteID)

	cliente.UpdatedAt = time.Now()

	return nil
}
