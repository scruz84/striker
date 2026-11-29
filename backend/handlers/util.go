package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

type FMError struct {
	Code    int
	Message string
}

func GetError(code int, error string) FMError {
	return FMError{
		Code:    code,
		Message: error,
	}
}

// respondInternalError answers an unexpected failure (a database error, say) with a generic 500:
// the real error goes to the log, never to the client, because its text can name tables, columns
// or constraints.
func respondInternalError(c *gin.Context, err error) {
	log.Errorf("internal error on %s %s: %s", c.Request.Method, c.FullPath(), err)
	c.JSON(http.StatusInternalServerError, GetError(0, "internal server error"))
}
