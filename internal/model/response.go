package model


type RiskResponse struct {
    Pass    bool   `json:"pass"`     // 是否通过
    Reason  string `json:"reason"`   // 拒绝/告警原因
    RuleID  int    `json:"rule_id"`  // 触发的规则ID
}