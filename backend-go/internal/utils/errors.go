package utils

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Errors that the repository layer returns.
var (
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("already exists")
	ErrBadReference = errors.New("referenced record does not exist")
)

// AppError is an error with an HTTP status and a message that is safe to show the user.
type AppError struct {
	Status  int
	Message string
}

func (e *AppError) Error() string {
	return e.Message
}

func BadRequest(message string) error {
	return &AppError{Status: http.StatusBadRequest, Message: message}
}

func Unauthorized(message string) error {
	return &AppError{Status: http.StatusUnauthorized, Message: message}
}

func Forbidden(message string) error {
	return &AppError{Status: http.StatusForbidden, Message: message}
}

func NotFound(message string) error {
	return &AppError{Status: http.StatusNotFound, Message: message}
}

func Conflict(message string) error {
	return &AppError{Status: http.StatusConflict, Message: message}
}

// RespondError turns an error into an HTTP response.
// Known errors get a clear message. Anything else is logged and the user gets a general message.
func RespondError(c *gin.Context, err error) {
	var appErr *AppError

	switch {
	case errors.As(err, &appErr):
		Error(c, appErr.Status, appErr.Message)
	case errors.Is(err, ErrNotFound):
		Error(c, http.StatusNotFound, "not found")
	case errors.Is(err, ErrConflict):
		Error(c, http.StatusConflict, "already exists")
	case errors.Is(err, ErrBadReference):
		Error(c, http.StatusBadRequest, "a related record does not exist")
	default:
		log.Printf("request failed: %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		Error(c, http.StatusInternalServerError, "something went wrong, please try again")
	}
}
