package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type body struct {
	StatusCode int `json:"status_code"`
	Data       any `json:"data"`
}

func Success(c *gin.Context, data any) {
	if data == nil {
		data = []any{}
	}
	c.JSON(http.StatusOK, body{StatusCode: 200, Data: data})
}

func NotFound(c *gin.Context) {
	c.JSON(http.StatusOK, body{StatusCode: 404, Data: "data not found"})
}

func BadRequest(c *gin.Context, msg string) {
	c.JSON(http.StatusBadRequest, body{StatusCode: 400, Data: msg})
}

func Failed(c *gin.Context, err error) {
	c.JSON(http.StatusInternalServerError, body{StatusCode: 500, Data: err.Error()})
}