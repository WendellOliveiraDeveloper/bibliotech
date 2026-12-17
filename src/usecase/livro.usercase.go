package useCase

import (
	"fmt"
	"library-back-service/src/dto"
	mapper "library-back-service/src/mappers"
	"library-back-service/src/repository"
	"time"
)

type LivroUseCase struct {
	repository *repository.LivroRepository
}

func NewLivroUseCase(repo *repository.LivroRepository) *LivroUseCase {
	return &LivroUseCase{
		repository: repo,
	}
}

func (uc *LivroUseCase) CriarLivro(req *dto.CreateLivroDTO) (*dto.ResponseLivroDTO, error) {
	req.CreatedAt = time.Now()

	livro := mapper.ToLivroModel(req)

	if err := uc.repository.CreateLivro(livro); err != nil {
		return nil, fmt.Errorf("erro ao criar livro: %w", err)
	}

	resp := mapper.ToLivroResponse(livro)

	return &resp, nil
}

func (uc *LivroUseCase) UpdateLivro(req *dto.UpdateLivroDTO, livroID uint) (*dto.ResponseLivroDTO, error) {
	livro, err := uc.repository.FindLivroByID(livroID)

	if err != nil {
		return nil, fmt.Errorf("Livro não encontrado %w", err)
	}

	mapper.ApplyLivroUpdate(livro, req)

	if err := uc.repository.UpdateLivroByID(livro); err != nil {
		return nil, err
	}

	resp := mapper.ToLivroResponse(livro)
	return &resp, nil
}

func (uc *LivroUseCase) GetLivroByID(id uint) (*dto.ResponseLivroDTO, error) {
	livro, err := uc.repository.FindLivroByID(id)

	if err != nil {
		return nil, fmt.Errorf("Erro ao buscar o livro: %w", err)
	}

	resp := mapper.ToLivroResponse(livro)
	return &resp, nil
}

func (uc *LivroUseCase) GetAllLivros() ([]dto.ResponseLivroDTO, error) {
	livros, err := uc.repository.GetAllLivros()
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar livros: %w", err)
	}

	return mapper.ToLivroResponseList(livros), nil
}
