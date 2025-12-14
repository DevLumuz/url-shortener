package pkg

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// HandleValidationError procesa errores de binding/validación de Gin
// Retorna true si hubo error (para usar en early return)
func HandleValidationError(c *gin.Context, err error) bool {
	if err == nil {
		return false
	}

	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		errs := make(map[string]string)
		for _, fe := range ve {
			errs[fe.Field()] = fmt.Sprintf("failed validation: %s", fe.Tag())
		}
		c.JSON(http.StatusBadRequest, gin.H{"errors": errs})
		return true
	}

	c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON format"})
	return true
}
