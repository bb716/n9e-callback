package wecom

import (
	"bytes"
	"encoding/json"
	"fmt"
	"n9e-callback/internal/aggregation"
	"n9e-callback/internal/config"
	"n9e-callback/internal/utils/zaplog"
	"text/template"
	"time"

	"github.com/gofiber/fiber/v2"
)

const (
	ErrCodeExceededLimit = 45009
	ErrCodeInvalidUrl    = 93000
	BaseUrl              = "https://qyapi.weixin.qq.com/cgi-bin/webhook/send"
	// WecomMarkdownTemplate 企业微信 Bot Markdown 聚合模版
	WecomMarkdownTemplate = `**聚合告警**：{{if .IsRecovered }}<font color="info">💚S{{ .Severity }} Recovered</font>{{else}}<font color="warning">💔S{{ .Severity }} Triggered</font>{{end}} 聚合告警 ({{ .AlertCount }}个)
**告警规则**：{{ .RuleName }}
**当前取值**：{{ .CurrentValue }} 
**持续时长**：{{ .DurationTime }}{{if not .IsRecovered}} 
**触发时间**：{{ .TriggerTime }}{{else}} 
**恢复时间**：{{ .RecoveredTime }}{{end}} 
**发送时间**：{{ .SendTime }}{{if .Clusters }}
**所属集群**：{{range $i, $c := .Clusters}}{{if $i}}, {{end}}{{$c}}{{end}}{{end}}{{if .Namespaces }}
**命名空间**：{{range $i, $n := .Namespaces}}{{if $i}}, {{end}}{{$n}}{{end}}{{end}}{{if .Hostnames }}
**主机**：{{range $i, $h := .Hostnames}}{{if $i}}, {{end}}{{$h}}{{end}}{{else if .Instances }}
**实例**：{{range $i, $ins := .Instances}}{{if $i}}, {{end}}{{$ins}}{{end}}{{end}} {{if .Pods }}
**Pods**：{{range $i, $p := .Pods}}{{if $i}}, {{end}}{{$p}}{{end}}{{end}}

[详情链接]({{ .N9eUrl }})`
)

type Response struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

func Send(c *fiber.Ctx) error {
	zaplog.Logger.Infof("Received wecom event: %s", c.Body())
	var events aggregation.AlertEvent
	if err := c.BodyParser(&events); err != nil {
		zaplog.Logger.Warnf("Failed to parse wecom event body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"msg": "Invalid event body"})
	}

	botKey := c.Query("key")
	if botKey == "" {
		botKey = config.ProvidersConfig.Wecom.DefaultKey
	}

	for _, event := range events {
		aggKey := aggregation.AggregationKey{
			RuleName:       event.RuleName,
			Severity:       event.Severity,
			IsRecovered:    event.IsRecovered,
			ChannelType:    "wecom",
			DispatchTarget: botKey,
		}
		// 将单个事件添加到聚合器
		aggregation.Aggregator.Add(aggKey, event)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"msg": "Alert received and queued for aggregation"})
}

func SendAggregated(botKey string, events []aggregation.AlertEventItem) error {
	if len(events) == 0 {
		return nil
	}

	// 使用聚合逻辑计算模版数据
	data := aggregation.GetRenderData(aggregation.AggregationKey{
		RuleName:    events[0].RuleName,
		Severity:    events[0].Severity,
		IsRecovered: events[0].IsRecovered,
	}, events)

	// 使用模板生成最终的 markdown 内容
	tmpl, err := template.New("wecom").Parse(WecomMarkdownTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse template: %v", err)
	}

	var contentBuf bytes.Buffer
	if err := tmpl.Execute(&contentBuf, data); err != nil {
		return fmt.Errorf("failed to execute template: %v", err)
	}

	// 构造企业微信要求的 JSON 结构
	payload := map[string]interface{}{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"content": contentBuf.String(),
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %v", err)
	}

	// 发送聚合消息
	return send(botKey, body)
}

// 辅助函数，用于格式化多条告警的摘要
/*
func formatEventSummaries(events []*aggregation.AlertEvent) string {
	var summary strings.Builder
	for i, e := range events {
		if i >= 5 { // 最多显示5条摘要
			summary.WriteString(fmt.Sprintf("- ...等 %d 条告警\n", len(events)))
			break
		}
		// 假设告警内容在 annotations_json["summary"] 中
		summary.WriteString(fmt.Sprintf("- %s\n", e.AnnotationsJson["summary"]))
	}
	return summary.String()
}

*/

func send(key string, body []byte) error {
	webhookURL := fmt.Sprintf("%s?key=%s", BaseUrl, key)
	agent := fiber.Post(webhookURL)
	agent.Request().Header.SetMethod(fiber.MethodPost)
	agent.Request().Header.Set("Content-Type", "application/json")
	agent.Timeout(config.ProvidersConfig.Wecom.Timeout * time.Second)
	agent.Body(body)

	statusCode, respBody, errs := agent.Bytes()
	if len(errs) > 0 {
		zaplog.Logger.Errorf("Request to wecom key %s failed: %v", key, errs[0])
		return errs[0]
	}

	var response Response
	_ = json.Unmarshal(respBody, &response)

	if statusCode != 200 || response.ErrCode != 0 {
		errMsg := fmt.Sprintf("wecom key: %s, status: %d, errcode: %d, errmsg: %s", key, statusCode, response.ErrCode, response.ErrMsg)
		zaplog.Logger.Error(errMsg)
		return fmt.Errorf("%s", errMsg)
	}

	zaplog.Logger.Infof("wecom key: %s, send aggregated message success", key)
	return nil
}
