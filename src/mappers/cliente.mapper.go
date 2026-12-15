package mapper

import (
	"library-back-service/src/dto"
	"library-back-service/src/models"
)

func ToClienteModel(req *dto.CreateClienteRequestDTO, usuarioID uint) *models.Cliente {
	return &models.Cliente{
		Nome:      req.Nome,
		Email:     req.Email,
		Telefone:  req.Telefone,
		UsuarioID: usuarioID,
	}
}

// Aplica só os campos que vieram preenchidos no PATCH
func ApplyClienteUpdate(cliente *models.Cliente, req *dto.UpdateClienteRequestDTO) {
	if req.Nome != nil {
		cliente.Nome = *req.Nome
	}
	if req.Email != nil {
		cliente.Email = *req.Email
	}
	if req.Telefone != nil {
		cliente.Telefone = *req.Telefone
	}
}

func ToClienteResponse(c *models.Cliente) dto.ClienteResponseDTO {
	return dto.ClienteResponseDTO{
		ID:        c.ID,
		Nome:      c.Nome,
		Email:     c.Email,
		Telefone:  c.Telefone,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

func ToClienteResponseList(clientes []models.Cliente) []dto.ClienteResponseDTO {
	result := make([]dto.ClienteResponseDTO, 0, len(clientes))
	for i := range clientes {
		result = append(result, ToClienteResponse(&clientes[i]))
	}
	return result
}
