package mapper

import (
	"library-back-service/src/dto"
	"library-back-service/src/models"
)

func ToReservaModel(req *dto.CreateReservaDTO) *models.Reserva {
	return &models.Reserva{
		ClienteID:     req.ClienteID,
		LivroID:       req.LivroID,
		DataReserva:   req.DataReserva,
		DataDevolucao: req.DataDevolucao,
	}
}

func ApplyReservaUpdate(reserva *models.Reserva, req *dto.UpdateReservaDTO) {
	if req.ClienteID != nil {
		reserva.ClienteID = *req.ClienteID
	}

	if req.DataDevolucao != nil {
		reserva.DataDevolucao = req.DataDevolucao
	}

	if req.LivroID != nil {
		reserva.LivroID = *req.LivroID
	}

	if req.Status != nil {
		reserva.Status = *req.Status
	}
}

func ToReservaResponse(c *models.Reserva) dto.ResponseReservaDTO {
	return dto.ResponseReservaDTO{
		ID:            c.ID,
		ClienteID:     c.ClienteID,
		LivroID:       c.ClienteID,
		Livro:         c.Livro,
		DataReserva:   c.DataReserva,
		DataDevolucao: *c.DataDevolucao,
	}
}

func ToReservaResponseList(reservas []models.Reserva) []dto.ResponseReservaDTO {
	result := make([]dto.ResponseReservaDTO, 0, len(reservas))

	for i := range reservas {
		result = append(result, ToReservaResponse(&reservas[i]))
	}

	return result
}
