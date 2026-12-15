package routes

import (
	"library-back-service/src/controllers"

	"github.com/gin-gonic/gin"
)

func UserRoutes(router *gin.RouterGroup, controller *controllers.UserController) {
	user := router.Group("/users")

	{
		user.GET("", controller.GetAllUsers)
		user.GET("/:id", controller.FindUserByID)
		user.POST("", controller.CreateUser)
		user.PATCH("/:id/update", controller.UpdateUserByID)
		user.PATCH("/:id/update_password", controller.UpdateUserPassword)
		user.DELETE("/:id/user_delete", controller.DeleteUserByID)
	}
}
