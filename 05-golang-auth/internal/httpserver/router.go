package httpserver

import "github.com/gin-gonic/gin"

func NewRouter() *gin.Engine {
	// new empty router without defaultly included middlewares
	router := gin.New()

	// returns http 500 if there is an error instead of blank error
	router.Use(gin.Recovery())

	// a logger
	router.Use(gin.Logger())

	// finally say what the route is
	router.GET("/health", health)

	return router
}
