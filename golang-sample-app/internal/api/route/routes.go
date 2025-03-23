package route

import (
	"golang-test/config"
	"golang-test/internal/api/handler"

	"github.com/gin-gonic/gin"
)

func SetupRouter(handler *handler.Handler, cfg config.Config, authMiddleware gin.HandlerFunc) *gin.Engine {
	router := gin.Default()

	// TODO: implement proper RBAC with resource id assigned to each resource and assign resource action right to user roles

	// endpoints
	rg := router.Group("/api")
	rg.Use(authMiddleware)

	rg.POST("/users/all", handler.GetAllUsers)
	rg.DELETE("/users/:id", handler.DeleteUser)

	rg.POST("/property", handler.CreateProperty)
	rg.PUT("/property", handler.UpdateProperty)

	// public endpoints
	pub := router.Group("/account")
	pub.POST("/users", handler.CreateUser)
	pub.POST("/login", handler.Login)
	return router
}
