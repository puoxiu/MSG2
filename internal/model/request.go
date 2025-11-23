package model

type RiskRequest struct {
    UserID    string  `json:"user_id" binding:"required"` // 用户ID
    IP        string  `json:"ip" binding:"required"`      // 客户端IP
    Action    string  `json:"action" binding:"required"`  // 行为类型：login/pay
    Amount    float64 `json:"amount"`                     // 支付金额（仅pay行为）
    Timestamp int64   `json:"timestamp"`
}