// internal/feature/extractor.go
package feature

import (
	"context"
	"fmt"
	"time"
	"strings"

	"github.com/go-redis/redis/v8"
	"github.com/puoxiu/MRG/internal/model"
)

// Features 提取的特征
type Features struct {
    UserID        string  `json:"user_id"`
    IP            string  `json:"ip"`
	Action        string  `json:"action"`			// 该请求的行为
    IsForeignIP   bool    `json:"is_foreign_ip"` // 是否境外IP
    Action1hCount int     `json:"action_1h_count"` // 1小时内行为次数
}

// Extractor 特征提取器
type Extractor struct {
    redisClient *redis.Client
}

func NewExtractor(redisClient *redis.Client) *Extractor {
    return &Extractor{redisClient: redisClient}
}

// Extract 提取特征
func (e *Extractor) Extract(ctx context.Context, req model.RiskRequest) (Features, error) {
    // 1. 模拟IP归属地判断（实际可调用IP库API）
    isForeign := e.checkIPLocation(req.IP)

    // 2. 用Redis统计10s内行为次数
    key := fmt.Sprintf("action_count:%s:%s", req.UserID, req.Action)
    count, err := e.redisClient.Incr(ctx, key).Result()
    if err != nil {
        return Features{}, err
    }
    e.redisClient.Expire(ctx, key, time.Second * 10) // 10秒过期

    return Features{
        UserID:        req.UserID,
        IP:            req.IP,
		Action:        req.Action,
        IsForeignIP:   isForeign,
        Action1hCount: int(count),
    }, nil
}

// 简化：假设境外IP以"100."开头
func (e *Extractor) checkIPLocation(ip string) bool {
    return strings.HasPrefix(ip, "100.")
}