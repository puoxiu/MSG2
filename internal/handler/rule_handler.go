package handler

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/puoxiu/MRG/internal/db"
    "github.com/puoxiu/MRG/internal/model"
)

type RuleHandler struct{}

func NewRuleHandler() *RuleHandler {
    return &RuleHandler{}
}

// 创建新规则
func (h *RuleHandler) Create(c *gin.Context) {
    var rule model.Rule
    if err := c.ShouldBindJSON(&rule); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if result := db.DB.Create(&rule); result.Error != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
        return
    }

    c.JSON(http.StatusOK, rule)
}

// 获取所有规则
func (h *RuleHandler) List(c *gin.Context) {
    var rules []model.Rule
    if result := db.DB.Find(&rules); result.Error != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
        return
    }
    c.JSON(http.StatusOK, rules)
}