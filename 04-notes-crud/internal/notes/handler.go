package notes

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

func (handler *Handler) CreateNote(ginCtx *gin.Context) {
	var request CreateNoteRequest

	// validate the request object
	if err := ginCtx.ShouldBindJSON(&request); err != nil {
		ginCtx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newlyCreatedNote, err := handler.repo.CreateNote(ginCtx.Request.Context(), request)
	if err != nil {
		ginCtx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ginCtx.JSON(http.StatusCreated, newlyCreatedNote)
}

func (handler *Handler) ListNotes(ginCtx *gin.Context) {
	notes, err := handler.repo.List(ginCtx.Request.Context())
	if err != nil {
		ginCtx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ginCtx.JSON(http.StatusOK, gin.H{"notes": notes})
}

func (handler *Handler) GetNoteByID(ginCtx *gin.Context) {
	idStr := ginCtx.Param("id")
	// covert 24-char hex string to mongo objectID
	objectID, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		ginCtx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID!!"})
		return
	}

	note, err := handler.repo.GetNote(ginCtx.Request.Context(), objectID)
	if err != nil {
		// if user gave non-existent ID then
		if errors.Is(err, mongo.ErrNoDocuments) {
			ginCtx.JSON(http.StatusNotFound, gin.H{"error": "Note not found for given ID"})
			return
		}

		// other errors
		ginCtx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ginCtx.JSON(http.StatusOK, gin.H{"note": note})
}

func (handler *Handler) UpdateNoteByID(ginCtx *gin.Context) {
	idStr := ginCtx.Param("id")
	objectID, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		ginCtx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID!!"})
		return
	}

	var request UpdateNoteRequest

	// validate the request object
	if err := ginCtx.ShouldBindJSON(&request); err != nil {
		ginCtx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request object!!"})
		return
	}

	updatedNote, err := handler.repo.UpdateNote(ginCtx.Request.Context(), objectID, request)
	if err != nil {
		ginCtx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ginCtx.JSON(http.StatusOK, updatedNote)
}

func (handler *Handler) DeleteNoteByID(ginCtx *gin.Context) {
	idStr := ginCtx.Param("id")
	objectID, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		ginCtx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID!!"})
		return
	}

	isDeleted, err := handler.repo.DeleteNote(ginCtx.Request.Context(), objectID)
	if err != nil {
		ginCtx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete note, with error: " + err.Error()})
		return
	}

	if !isDeleted {
		ginCtx.JSON(http.StatusNotFound, gin.H{"error": "Note not found for given ID"})
		return
	}

	ginCtx.JSON(http.StatusOK, gin.H{"isDeleted": true})
}
