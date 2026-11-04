package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Every response has the same shape: { "data": ..., "error": ... }

// Success sends 200 with the data.
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, gin.H{"data": data, "error": nil})
}

// Created sends 201 with the data.
func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, gin.H{"data": data, "error": nil})
}

// Error sends an error message with the given status code.
func Error(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"data": nil, "error": message})
}
