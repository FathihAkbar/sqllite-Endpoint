package handler

import (
	"errors"
	"soal-sql-api/internal/model"
	"soal-sql-api/internal/service"
	"soal-sql-api/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type KreditHandler struct {
	svc service.KreditService
}

func NewKreditHandler(s service.KreditService) *KreditHandler {
	return &KreditHandler{svc: s}
}

func (h *KreditHandler) GetAll(c *gin.Context) {
	data, err := h.svc.GetAll()
	if err != nil {
		response.Failed(c, err)
		return
	}
	response.Success(c, data)
}

func (h *KreditHandler) GetByNoKontrak(c *gin.Context) {
	noKontrak := c.Param("no_kontrak")
	data, err := h.svc.GetByNoKontrak(noKontrak)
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

func (h *KreditHandler) GetByCIF(c *gin.Context) {
	cif := c.Param("cif")
	data, err := h.svc.GetByCIF(cif)
	if err != nil {
		response.Failed(c, err)
		return
	}
	response.Success(c, data)
}

func (h *KreditHandler) Create(c *gin.Context) {
	var m model.Kredit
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

func (h *KreditHandler) Update(c *gin.Context) {
	noKontrak := c.Param("no_kontrak")
	var m model.Kredit
	if err := c.ShouldBindJSON(&m); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.svc.Update(noKontrak, &m); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c)
			return
		}
		response.Failed(c, err)
		return
	}
	response.Success(c, nil)
}

func (h *KreditHandler) Delete(c *gin.Context) {
	noKontrak := c.Param("no_kontrak")
	if err := h.svc.Delete(noKontrak); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c)
			return
		}
		response.Failed(c, err)
		return
	}
	response.Success(c, nil)
}