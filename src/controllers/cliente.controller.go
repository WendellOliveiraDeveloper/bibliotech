package controllers

import (
	"library-back-service/src/dto"
	"library-back-service/src/useCase"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ClienteController struct {
	clienteUsecase *useCase.ClienteUseCase
}

func NewClientController(useCase *useCase.ClienteUseCase) *ClienteController {
	return &ClienteController{
		clienteUsecase: useCase,
	}
}

func (controller *ClienteController) CreateClient(ctx *gin.Context) {
	userID, err := strconv.ParseUint(ctx.Param("id"), 10, 64)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "ID de usuário inválido",
		})
		return
	}

	var req dto.CreateClienteRequestDTO

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Dados inválidos",
		})
		return
	}

	cliente, err := controller.clienteUsecase.CreateCliente(&req, uint(userID))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Cliente cadastrado com sucesso",
		"cliente": cliente,
	})
}

func (controller *ClienteController) GetClienteById(ctx *gin.Context) {
	clienteId, err := strconv.ParseUint(ctx.Param("id"), 10, 64)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "informações inválidas",
		})
		return
	}

	cliente, err := controller.clienteUsecase.FindClienteByID(uint(clienteId))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"cliente": cliente,
	})
}
