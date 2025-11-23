package engine

import "github.com/puoxiu/MRG/internal/model"

// Engine 风控引擎
type Engine struct {
    rules []model.Rule // 内存存储规则（后续替换为MySQL）
}


func NewEngine(rules []model.Rule) *Engine {
    return &Engine{rules: rules}
}


func (e *Engine) Check(req model.RiskRequest) model.RiskResponse {
    for _, rule := range e.rules {
        if e.match(rule, req) {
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
func (e *Engine) match(rule model.Rule, req model.RiskRequest) bool {
    switch rule.Condition {
    case "ip=black":
        // 模拟黑名单IP判断 实际应查库
        return req.IP == "1.2.3.4" || req.IP == "5.6.7.8"
    case "amount>1000":
        return req.Action == "pay" && req.Amount > 1000
    case "login_freq":
        // 简化：假设该用户1分钟内登录超过3次（后续用Redis实现）
        return req.Action == "login" && req.UserID == "test_user" // 临时硬编码
    default:
        return false
    }
}