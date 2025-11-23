package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/puoxiu/MRG/internal/db"
	"github.com/puoxiu/MRG/internal/engine"
	"github.com/puoxiu/MRG/internal/feature"
	"github.com/puoxiu/MRG/internal/handler"
)


func main() {
    // rules := []model.Rule{
    //     {ID: 1, Name: "黑名单IP拦截", Condition: "ip=black", Action: "reject", Message: "IP在黑名单中"},
    //     {ID: 2, Name: "大额支付告警", Condition: "amount>1000", Action: "alert", Message: "支付金额超过1000元"},
    // }
    // 初始化数据库连接
    dsn := "root:root@tcp(127.0.0.1:3306)/risk?charset=utf8mb4&parseTime=True&loc=Local"
    if err := db.InitDB(dsn); err != nil {
        panic(fmt.Sprintf("数据库连接失败: %v", err))
    }

    // 初始化Redis连接
    if err := db.InitRedis("127.0.0.1:6379"); err != nil {
        panic(fmt.Sprintf("Redis连接失败: %v", err))
    }

    extractor := feature.NewExtractor(db.RedisClient)
    engine := engine.NewEngine(extractor)
	riskHandler := handler.NewRiskHandler(engine)
	ruleHandler := handler.NewRuleHandler()

	r := gin.Default()
	r.POST("/risk/check", riskHandler.Check)
    
	
	r.POST("/rules", ruleHandler.Create)
    r.GET("/rules", ruleHandler.List)


	r.Run(":8080")
}
