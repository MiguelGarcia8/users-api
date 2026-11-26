package controllers

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"users-api/internal/models"
	"users-api/internal/services"

	"github.com/gin-gonic/gin"
)

// UserController handles the HTTP requests for users.
type UserController struct {
	service services.UserService
}

// NewUserController creates a controller that uses the given service.
func NewUserController(service services.UserService) *UserController {
	return &UserController{service: service}
}

// GetAll returns every user.
func (uc *UserController) GetAll(c *gin.Context) {
	users, err := uc.service.GetAll()
	if err != nil {
		respondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, users)
}

// GetByID returns a single user.
func (uc *UserController) GetByID(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	user, err := uc.service.GetByID(id)
	if err != nil {
		respondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, user)
}

// Create stores a new user.
func (uc *UserController) Create(c *gin.Context) {
	var input models.UserInput
	if !bindJSON(c, &input) {
		return
	}

	user, err := uc.service.Create(input)
	if err != nil {
		respondWithError(c, err)
		return
	}
	c.JSON(http.StatusCreated, user)
}

// Update replaces the data of an existing user.
func (uc *UserController) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var input models.UserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request body is not valid JSON"})
		return
	}

	user, err := uc.service.Update(id, input)
	if err != nil {
		respondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, user)
}

// Delete removes a user.
func (uc *UserController) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	if err := uc.service.Delete(id); err != nil {
		respondWithError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// parseID reads the :id path parameter. It answers 400 and returns false if it is not valid.
func parseID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id must be a positive number"})
		return 0, false
	}
	return uint(id), true
}

// respondWithError maps business errors to HTTP status codes.
func respondWithError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrUserNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrEmailTaken):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		// Log the real cause but never expose internal details to the client.
		log.Printf("internal error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

// bindJSON reads the request body into input. It answers 413 if the body is too
// large and 400 if it is not valid JSON, and returns false in both cases.
func bindJSON(c *gin.Context, input *models.UserInput) bool {
	if err := c.ShouldBindJSON(input); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "request body is too large"})
			return false
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "request body is not valid JSON"})
		return false
	}
	return true
}
