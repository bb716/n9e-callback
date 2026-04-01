package handler

import (
	"bytes"
	"fmt"
	"html/template"
	"n9e-callback/internal/utils/zaplog"
	"strconv"
	"strings"
	"time"

	"github.com/dustin/go-humanize"
	"github.com/gofiber/fiber/v2"
	jsoniter "github.com/json-iterator/go"
)

// 定义事件结构体：匹配模板中使用的字段
type AlertEvent struct {
	Id               int64             `json:"id"`
	Cate             string            `json:"cate"`
	Cluster          string            `json:"cluster"`
	DatasourceId     int64             `json:"datasource_id"`
	GroupId          int               `json:"group_id"`
	GroupName        string            `json:"group_name"`
	Hash             string            `json:"hash"`
	RuleName         string            `json:"rule_name"`
	RuleNote         string            `json:"rule_note"`
	RuleProd         string            `json:"rule_prod"`
	Severity         int               `json:"severity"`
	PromQL           string            `json:"promql"`
	PromForDuration  int               `json:"prom_for_duration"`
	PromEvalDuration int               `json:"prom_eval_duration"`
	Status           int               `json:"status"`
	TriggerTime      int64             `json:"trigger_time"`
	TriggerValue     string            `json:"trigger_value"`
	FirstTriggerTime int64             `json:"first_trigger_time"`
	NotifyCurNumber  int               `json:"notify_cur_number"`
	LastEvalTime     int64             `json:"last_eval_time"`
	LastSentTime     int64             `json:"last_sent_time"`
	TagsJson         []string          `json:"tags_json"`
	TagsMap          map[string]string `json:"tags_map"`
	AnnotationsJson  map[string]string `json:"annotations_json"`
	TargetIdent      string            `json:"target_ident"`
	TargetNote       string            `json:"target_note"`
	NotifyRecoverd   int               `json:"notify_recoverd"`
	IsRecovered      bool              `json:"is_recovered"`
}

// 全局JSON解析器
var json = jsoniter.ConfigCompatibleWithStandardLibrary

func RawWecomContent(c *fiber.Ctx) (string, error) {
	var alertEvent = AlertEvent{}
	if err := c.BodyParser(&alertEvent); err != nil {
		zaplog.Logger.Error("告警解析事传参错误:%s", err.Error())
		return "", err
	}

	// 定义模板内容
	content := `**级别状态**: {{if $event.IsRecovered}}<font color="info">💚S{{$event.Severity}} Recovered</font>{{else}}<font color="warning">💔S{{$event.Severity}} Triggered</font>{{end}}             
**规则标题**: {{$event.RuleName}}{{if $event.RuleNote}}        
**规则备注**: {{$event.RuleNote}}{{end}}{{if $event.TargetIdent}}   
**监控对象**: {{$event.TargetIdent}}{{end}}   
**监控指标**: {{$event.TagsJSON}}{{if not $event.IsRecovered}}    
**触发时值**: {{$event.TriggerValue}}{{end}}   
{{if $event.IsRecovered}}**恢复时间**: {{timeformat $event.LastEvalTime}}{{else}}**首次触发时间**: {{timeformat $event.FirstTriggerTime}}{{end}}
{{- if $event.AnnotationsJSON.recovery_value}}
**恢复时值**: {{formatDecimal $event.AnnotationsJSON.recovery_value 4}}
{{- end}}
{{$time_duration := sub now.Unix $event.FirstTriggerTime }}{{if $event.IsRecovered}}{{$time_duration = sub $event.LastEvalTime $event.FirstTriggerTime }}{{end}}**距离首次告警**: {{humanizeDurationInterface $time_duration}}
**发送时间**: {{timestamp}}
{{$domain := "https://n9e.eeo-inc.com" }}   
[事件详情]({{$domain}}/alert-his-events/{{$event.Id}})|[屏蔽1小时]({{$domain}}/alert-mutes/add?busiGroup={{$event.GroupId}}&cate={{$event.Cate}}&datasource_ids={{$event.DatasourceId}}&prod={{$event.RuleProd}}{{range $key, $value := $event.TagsMap}}&tags={{$key}}%3D{{$value}}{{end}})|[查看曲线]({{$domain}}/metric/explorer?data_source_id={{$event.DatasourceId}}&data_source_name=prometheus&mode=graph&prom_ql={{$event.PromQl|escape}})`

	// 注册模板函数（模板中用到的自定义函数）
	funcMap := template.FuncMap{
		// 时间格式化：将时间戳（秒）转为YYYY-MM-DD HH:MM:SS
		"timeformat": func(timestamp int64) string {
			return time.Unix(timestamp, 0).Format("2006-01-02 15:04:05")
		},
		// 格式化小数：保留指定小数位
		"formatDecimal": func(value interface{}, precision int) string {
			switch v := value.(type) {
			case float64:
				return fmt.Sprintf("%0.*f", precision, v)
			case int:
				return fmt.Sprintf("%0.*f", precision, float64(v))
			case string:
				f, err := strconv.ParseFloat(v, 64)
				if err != nil {
					return v
				}
				return fmt.Sprintf("%0.*f", precision, f)
			default:
				return fmt.Sprintf("%v", v)
			}
		},
		// 减法函数：a - b
		"sub": func(a, b int64) int64 {
			return a - b
		},
		// 人性化时长：如 1h2m3s
		"humanizeDurationInterface": func(seconds int64) string {
			return humanize.Time(time.Now().Add(-time.Duration(seconds) * time.Second))
		},
		// 当前时间戳（秒）
		"timestamp": func() string {
			return strconv.FormatInt(time.Now().Unix(), 10)
		},
		// URL转义（适配PromQL）
		"escape": func(s string) string {
			return strings.ReplaceAll(strings.ReplaceAll(s, " ", "%20"), "=", "%3D")
		},
		// 当前时间对象（now.Unix）
		"now": func() time.Time {
			return time.Now()
		},
	}

	// 解析模板
	tpl, err := template.New("wecomTemplate").Funcs(funcMap).Parse(content)
	if err != nil {
		zaplog.Logger.Error("模板解析失败:%s", err.Error())
		return "", err
	}

	// 渲染模板
	var buf bytes.Buffer
	err = tpl.ExecuteTemplate(&buf, "wecomTemplate", map[string]interface{}{
		"event": alertEvent, // 模板中使用$event引用
	})
	if err != nil {
		zaplog.Logger.Error("模板渲染失败:%s", err.Error())
		return "", err
	}

	// 输出渲染结果
	zaplog.Logger.Info("模板渲染结果:%s", buf.String())

	return content, nil
}
