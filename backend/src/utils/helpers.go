package utils

import (
	"fmt"
	"time"
)

func GenerateCode(prefix string, id uint) string {
	return fmt.Sprintf("%s-%s-%03d", prefix, time.Now().Format("2006"), id)
}

func FormatDate(t time.Time) string {
	return t.Format("2006-01-02")
}

func FormatDateTime(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

func CalculateClosureRate(total, closed int) float64 {
	if total == 0 {
		return 0
	}
	return float64(closed) / float64(total) * 100
}

func RiskLevel(score float64) string {
	if score >= 70 {
		return "high"
	}
	if score >= 40 {
		return "medium"
	}
	return "low"
}

func StatusLabel(status string) string {
	labels := map[string]string{
		"draft":        "草稿",
		"under_review": "审核中",
		"approved":     "已批准",
		"rejected":     "已退回",
		"frozen":       "已冻结",
		"effective":    "已生效",
		"replaced":     "已替换",
		"archived":     "已归档",
		"open":         "待处理",
		"assigned":     "已分派",
		"closed":       "已关闭",
		"pending":      "待审核",
		"planned":      "计划中",
		"conflict":     "冲突",
		"expired":      "已过期",
		"active":       "活跃",
		"inactive":     "停用",
		"in_progress":  "进行中",
		"completed":    "已完成",
	}
	if label, ok := labels[status]; ok {
		return label
	}
	return status
}
