package mapper

import (
	"library-back-service/src/dto"
	"library-back-service/src/models"
)

func ToLivroModel(req *dto.CreateLivroDTO) *models.Livros {
	return &models.Livros{
		Titulo:     req.Titulo,
		Autor:      req.Autor,
		Disponivel: req.Disponivel,
		CreatedAt:  req.CreatedAt,
	}
}

func ToLivroResponse(l *models.Livros) dto.ResponseLivroDTO {
	return dto.ResponseLivroDTO{
		ID:         l.ID,
		Titulo:     l.Titulo,
		Autor:      l.Autor,
		Disponivel: l.Disponivel,
		CreatedAt:  l.CreatedAt,
		UpdateAt:   l.UpdatedAt,
	}
}

func ApplyLivroUpdate(livro *models.Livros, req *dto.UpdateLivroDTO) {
	if req.Autor != nil {
		livro.Autor = *req.Autor
	}

	if req.Titulo != nil {
		livro.Titulo = *req.Titulo
	}

	if req.Disponivel != nil {
		livro.Disponivel = *req.Disponivel
	}
}

func ToLivroResponseList(livros []models.Livros) []dto.ResponseLivroDTO {
	result := make([]dto.ResponseLivroDTO, 0, len(livros))

	for i := range livros {
		result = append(result, ToLivroResponse(&livros[i]))
	}

	return result
}
