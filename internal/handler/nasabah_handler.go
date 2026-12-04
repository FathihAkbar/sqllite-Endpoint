package handler

import (
	"soal-sql-api/internal/model"
	"soal-sql-api/internal/service"
	"soal-sql-api/pkg/response"

	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type NasabahHandler struct {
	svc service.NasabahService
}

func NewNasabahHandler(s service.NasabahService) *NasabahHandler {
	return &NasabahHandler{svc: s}
}

func (h *NasabahHandler) GetAll(c *gin.Context) {
	data, err := h.svc.GetAll()
	if err != nil {
		response.Failed(c, err)
		return
	}
	response.Success(c, data)
}

func (h *NasabahHandler) GetByCIF(c *gin.Context) {
	cif := c.Param("cif")
	data, err := h.svc.GetByCIF(cif)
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

func (h *NasabahHandler) Create(c *gin.Context) {
	var m model.Nasabah
	if err := c.ShouldBindJSON(&m); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.svc.Create(&m); err != nil {
		response.Failed(c, err)
		return
	}
	response.Success(c, nil)
}

func (h *NasabahHandler) Update(c *gin.Context) {
	cif := c.Param("cif")
	var m model.Nasabah
	if err := c.ShouldBindJSON(&m); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.svc.Update(cif, &m); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c)
			return
		}
		response.Failed(c, err)
		return
	}
	response.Success(c, nil)
}

func (h *NasabahHandler) Delete(c *gin.Context) {
	cif := c.Param("cif")
	if err := h.svc.Delete(cif); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c)
			return
		}
		response.Failed(c, err)
		return
	}
	response.Success(c, nil)
}