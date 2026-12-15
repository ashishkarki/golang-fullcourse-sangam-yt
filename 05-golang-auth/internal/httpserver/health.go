package httpserver

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func health(ginCtx *gin.Context) {

	ginCtx.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "go-auth",
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}
