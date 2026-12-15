package useCase

import (
	"513-back-service/src/dto"
	mapper "513-back-service/src/mappers"
	_ "513-back-service/src/models"
	"513-back-service/src/repository"
	"errors"
	"fmt"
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

func (uc *ClienteUseCase) UpdateCliente(req *dto.UpdateClienteRequestDTO, usuarioID uint) (*dto.ClienteResponseDTO, error) {
	cliente, err := uc.repository.FindClientByID(usuarioID)

	if err != nil {
		return nil, err
	}

	mapper.ApplyClienteUpdate(cliente, req)

	if err := uc.repository.UpdateClient(cliente); err != nil {
		return nil, err
	}

	resp := mapper.ToClienteResponse(cliente)

	return &resp, nil
}

func (uc *ClienteUseCase) DesativarCliente(clienteID uint) error {
	_, err := uc.repository.FindClientByID(clienteID)

	if err != nil {
		return err
	}

	uc.repository.DesativaCliente(clienteID)

	return nil
}
