package routes

import (
	"library-back-service/src/controllers"

	"github.com/gin-gonic/gin"
)

func ClientRoutes(router *gin.RouterGroup, controller *controllers.ClienteController) {
	client := router.Group("/client")

	{
		client.POST("", controller.CreateClient)
		client.GET("/:id", controller.GetClienteById)
	}
}
