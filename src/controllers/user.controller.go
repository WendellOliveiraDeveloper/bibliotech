package controllers

import (
	"library-back-service/src/models"
	"library-back-service/src/useCase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	userUsecase *useCase.UserUseCase
}

func NewUserController(useCase *useCase.UserUseCase) *UserController {
	return &UserController{
		userUsecase: useCase,
	}
}

func (controller *UserController) Heath(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

func (controller *UserController) CreateUser(ctx *gin.Context) {
	var user models.Usuario

	if err := ctx.ShouldBindJSON(&user); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Dados inválidos",
		})
		return
	}

	err := controller.userUsecase.CreateUser(&user)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"menssage": "Usuário criado com sucesso",
		"user": gin.H{
			"id":         user.ID,
			"nome":       user.Nome,
			"username":   user.Username,
			"email":      user.Email,
			"created_at": user.CreatedAt,
		},
	})
}

func (controller *UserController) GetAllUsers(ctx *gin.Context) {
	users, err := controller.userUsecase.GetAllUsers()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Nunca devolva a senha (nem o hash) na resposta
	response := make([]gin.H, 0, len(users))
	for _, u := range users {
		response = append(response, gin.H{
			"id":    u.ID,
			"nome":  u.Nome,
			"email": u.Email,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"users": response,
	})
}

func (controller *UserController) FindUserByID(ctx *gin.Context) {
	id := ctx.Param("id")

	user, err := controller.userUsecase.GetUserByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Usuário não encontrado",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":         user.ID,
			"nome":       user.Nome,
			"username":   user.Username,
			"email":      user.Email,
			"updated_at": user.UpdatedAt,
		},
	})
}

func (controller *UserController) UpdateUserByID(ctx *gin.Context) {
	id := ctx.Param("id")

	var payload models.Usuario

	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Dados inválidos",
		})
		return
	}

	updated, err := controller.userUsecase.UpdateUserByID(id, &payload)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Usuário atualizado com sucesso",
		"user": gin.H{
			"id":         updated.ID,
			"nome":       updated.Nome,
			"username":   updated.Username,
			"email":      updated.Email,
			"Updated_at": updated.UpdatedAt,
		},
	})
}

func (controller *UserController) UpdateUserPassword(ctx *gin.Context) {
	id := ctx.Param("id")

	var payload models.Usuario

	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Dados inválidos",
		})
		return
	}

	err := controller.userUsecase.UpdateUserPassword(id, &payload)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Usuário atualizado com sucesso",
	})
}

func (controller *UserController) DeleteUserByID(ctx *gin.Context) {
	id := ctx.Param("id")

	err := controller.userUsecase.DeleteUserByID(id)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"erro": err.Error(),
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "usuário deletado",
	})
}
