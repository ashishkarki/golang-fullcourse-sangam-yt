package httpserver

import (
	"go-auth/internal/app"
	"go-auth/internal/user"

	"github.com/gin-gonic/gin"
)

func NewRouter(theApp *app.App) *gin.Engine {
	// new empty router without defaultly included middlewares
	router := gin.New()

	// returns http 500 if there is an error instead of blank error
	router.Use(gin.Recovery())

	// a logger
	router.Use(gin.Logger())

	// finally say what the route is
	router.GET("/health", health)

	// build a user handler here and use it in the routes
	userRepo := user.NewRepo(theApp.DB)
	userSvc := user.NewService(userRepo, theApp.Config.JWTSecret)
	userHandler := user.NewHandler(userSvc)

	// types of users
	// unauthorized user, authorized and user only, authorized and admin

	router.POST("/register", userHandler.Register)
	router.POST("/login", userHandler.Login)

	return router
}
