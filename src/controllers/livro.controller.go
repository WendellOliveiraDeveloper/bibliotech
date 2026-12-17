package controllers

import (
	"library-back-service/src/dto"
	"library-back-service/src/useCase"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type LivroController struct {
	livroUseCase *useCase.LivroUseCase
}

func NewLivroController(usecase *useCase.LivroUseCase) *LivroController {
	return &LivroController{
		livroUseCase: usecase,
	}
}

func (controller *LivroController) CreateLivro(ctx *gin.Context) {
	var req dto.CreateLivroDTO

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "dados inválidos",
		})
		return
	}

	livro, err := controller.livroUseCase.CriarLivro(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"Message": "Livro criado com sucesso!",
		"livro":   livro,
	})
}

func (controller *LivroController) GetLivroById(ctx *gin.Context) {
	livroId, err := strconv.ParseUint(ctx.Param("id"), 10, 64)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "informações inválidas!",
		})
		return
	}

	livro, err := controller.livroUseCase.GetLivroByID(uint(livroId))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"Livro": livro,
	})
}

func (controller *LivroController) GetAllLivros(ctx *gin.Context) {
	livros, err := controller.livroUseCase.GetAllLivros()

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := make([]gin.H, 0, len(livros))

	ctx.JSON(http.StatusOK, gin.H{
		"livros": response,
	})
}
