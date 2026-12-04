package handler

import (
	"soal-sql-api/internal/service"
	"soal-sql-api/pkg/response"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	svc service.ProductService
}

func NewProductHandler(s service.ProductService) *ProductHandler {
	return &ProductHandler{svc: s}
}

func (h *ProductHandler) GetAll(c *gin.Context) {
	data, err := h.svc.GetAll()
	if err != nil {
		response.Failed(c, err)
		return
	}
	response.Success(c, data)
}

func (h *ProductHandler) GetByCode(c *gin.Context) {
	code := c.Param("code")
	data, err := h.svc.GetByCode(code)
	if err != nil {
		response.Failed(c, err)
		return
	}
	if data == nil {
		response.NotFound(c)
		return
	}
	response.Success(c, data)
}