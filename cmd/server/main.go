package main

import (
	"github.com/gin-gonic/gin"
	"github.com/puoxiu/MRG/internal/engine"
	"github.com/puoxiu/MRG/internal/handler"
	"github.com/puoxiu/MRG/internal/model"
)


func main() {
    rules := []model.Rule{
        {ID: 1, Name: "黑名单IP拦截", Condition: "ip=black", Action: "reject", Message: "IP在黑名单中"},
        {ID: 2, Name: "大额支付告警", Condition: "amount>1000", Action: "alert", Message: "支付金额超过1000元"},
    }

    engine := engine.NewEngine(rules)
	h := handler.NewRiskHandler(engine)


	r := gin.Default()
	r.POST("/risk/check", h.Check)

	r.Run(":8080")
}
