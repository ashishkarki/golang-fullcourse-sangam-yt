package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{service: svc}
}

func (handler *Handler) Register(ctx *gin.Context) {
	var registerInput RegisterInput
	if err := ctx.ShouldBindJSON(&registerInput); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	out, err := handler.service.Register(ctx.Request.Context(), registerInput)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "error registering user"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": out})
}

func (handler *Handler) Login(ctx *gin.Context) {
	var loginInput LoginInput
	if err := ctx.ShouldBindJSON(&loginInput); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	out, err := handler.service.Login(ctx.Request.Context(), loginInput)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid credentials"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": out})
}
