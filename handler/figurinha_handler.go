package handler

import (
	"errors"
	"net/http"
	"strconv"

	"figurinhas-api/domain"
	"figurinhas-api/service"

	"github.com/gin-gonic/gin"
)

type FigurinhaHandler struct {
	svc service.FigurinhaService
}

func NewFigurinhaHandler(svc service.FigurinhaService) *FigurinhaHandler {
	return &FigurinhaHandler{svc: svc}
}

func (h *FigurinhaHandler) respond(c *gin.Context, data interface{}, err error) {
	if err == nil {
		status := http.StatusOK
		if c.Request.Method == http.MethodPost {
			status = http.StatusCreated
		}
		c.JSON(status, data)
		return
	}
	switch {
	case errors.Is(err, service.ErrFigurinhaNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrCampoObrigatorio),
		errors.Is(err, service.ErrTipoInvalido),
		errors.Is(err, service.ErrPosicaoInvalida):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "vish... deu ruim aqui dentro, deixa a cecilaia investigar"})
	}
}

func (h *FigurinhaHandler) Create(c *gin.Context) {
	var req domain.CreateFigureRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "vish... esse JSON veio torto, a cecileia não entendeu: " + err.Error()})
		return
	}
	f, err := h.svc.CreateFigurinha(req)
	h.respond(c, f, err)
}

func (h *FigurinhaHandler) List(c *gin.Context) {
	tipo := c.Query("tipo")
	posicao := c.Query("posicao")
	figs, err := h.svc.ListFigurinhas(tipo, posicao)
	h.respond(c, figs, err)
}

func (h *FigurinhaHandler) GetByID(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "vish... esse id tá estranho"})
		return
	}
	f, err := h.svc.GetFigurinha(id)
	h.respond(c, f, err)
}

func (h *FigurinhaHandler) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "vish... esse id tá estranho"})
		return
	}
	var req domain.UpdateFigureRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "vish... esse JSON veio torto, a cecileia não entendeu: " + err.Error()})
		return
	}
	f, err := h.svc.UpdateFigurinha(id, req)
	h.respond(c, f, err)
}

func (h *FigurinhaHandler) Delete(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "vish... esse id tá estranho"})
		return
	}
	if err := h.svc.DeleteFigurinha(id); err != nil {
		h.respond(c, nil, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func parseID(c *gin.Context) (uint, error) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	return uint(id), err
}
