package engine

import (
	"context"

	"github.com/puoxiu/MRG/internal/db"
	"github.com/puoxiu/MRG/internal/feature"
	"github.com/puoxiu/MRG/internal/model"
)

// Engine 风控引擎
type Engine struct {
	extractor *feature.Extractor
}


func NewEngine(extractor *feature.Extractor) *Engine {
    return &Engine{extractor: extractor}
}


func (e *Engine) Check(req model.RiskRequest) model.RiskResponse {
	// 1. 提取规则
	rules, err := LoadRulesFromDB()
	if err != nil {
		return model.RiskResponse{Pass: false, Reason: err.Error()}
	}

	// 2. 提取特征
	features, err := e.extractor.Extract(context.Background(), req)
	if err != nil {
		return model.RiskResponse{Pass: false, Reason: err.Error()}
	}

    for _, rule := range rules {
        if e.match(rule, features) {
			// 如果匹配到规则，根据规则动作返回结果
            return model.RiskResponse{
                Pass:   false,
                Reason: rule.Message,
                RuleID: rule.ID,
            }
        }
    }
    return model.RiskResponse{Pass: true}
}

// match 硬编码规则匹配
func (e *Engine) match(rule model.Rule, features feature.Features) bool {
    switch rule.Condition {
    case "ip=black":
        // 模拟黑名单IP判断 实际应查库
        return features.IP == "1.2.3.4" || features.IP == "5.6.7.8"
    case "login_freq":
        // // 简化：假设该用户1分钟内登录超过3次（后续用Redis实现）
        // return req.Action == "login" && req.UserID == "test_user" // 临时硬编码
		// 登陆频率过高
		return features.Action == "login" && features.Action1hCount > 3

    default:
        return false
    }
}


func LoadRulesFromDB() ([]model.Rule, error) {
    var rules []model.Rule
    result := db.DB.Find(&rules)
    return rules, result.Error
}
