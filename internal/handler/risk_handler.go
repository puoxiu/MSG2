package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/puoxiu/MRG/internal/engine"
	"github.com/puoxiu/MRG/internal/model"
)


type RiskHandler struct {
    engine *engine.Engine
}

func NewRiskHandler(e *engine.Engine) *RiskHandler {
    return &RiskHandler{engine: e}
}

func (h *RiskHandler) Check(c *gin.Context) {
	var req model.RiskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.RiskResponse{Pass: false, Reason: err.Error()})
		return
	}
	res := h.engine.Check(req)
	c.JSON(http.StatusOK, res)
}