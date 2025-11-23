package model


type Rule struct {
    ID        int    `json:"id"`
    Name      string `json:"name"`       // 规则名称
    Condition string `json:"condition"`  // 规则条件（如"amount>1000"）
    Action    string `json:"action"`     // 风险动作：accept/review/reject
    Message   string `json:"message"`    // 规则触发提示
}

func (Rule) TableName() string {
    return "rules"
}