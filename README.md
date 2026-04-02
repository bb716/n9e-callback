# n9e-callback

夜莺告警回调，支持企微、语音告警，聚合告警

详细描述

- 企业微信渠道，请求uri中有key参数，请求体{{ jsonMarshal $events }}，原始告警信息
- 语音告警渠道，只有请求体，请求体为{"AliCalledNumber":"{{$sendto}}","AlertEvent":{{ jsonMarshal $events }}}
- 将发送到相同企业微信bot_key或者手机号phone的告警，以规则名称rulename、级别severity、是否恢复IsRecovered的维度聚合后发送
- 聚合窗口时间默认为5秒，可以在callback服务配置文件中配置，小于5s则重置为5秒


聚合模版
```
**聚合告警**：{{if .IsRecovered }}<font color="info">💚S{{ .Severity }} Recovered</font>{{else}}<font color="warning">💔S{{ .Severity }} Triggered</font>{{end}} 聚合告警 ({{ .AlertCount }}个)
**告警规则**：{{ .RuleName }}
**当前取值**：{{ .CurrentValue }} 
**持续时长**：{{ .DurationTime }}{{if not .IsRecovered}} 
**触发时间**：{{ .TriggerTime }}{{else}} 
**恢复时间**：{{ .RecoveredTime }}{{end}} 
**发送时间**：{{ .SendTime }}{{if .Cluster }}
**所属集群**：{{ .Cluster }}{{end}}{{if .Namespace }}
**命名空间**：{{ .Namespace }}{{end}}{{if .Hostnames }}
**主机**：{{range $i, $h := .Hostnames}}{{if $i}}, {{end}}{{$h}}{{end}}{{else if .Instances }}
**实例**：{{range $i, $ins := .Instances}}{{if $i}}, {{end}}{{$ins}}{{end}}{{end}} {{if .Pods }}
**Pods**：{{range $i, $p := .Pods}}{{if $i}}, {{end}}{{$p}}{{end}}{{end}}

[详情链接]({{ .N9eUrl }})`
```

聚合模版字段说明
```
- 当前取值，如果是告警恢复，该值为聚合告警中所有告警条目中的最小值，如果是告警未恢复，该值为聚合告警中所有告警条目中的最大值
- 触发时间，取聚合告警中告警原始信息中的triggerTime最小值
- 恢复时间，取聚合告警中告警原始信息中的lastEvalTime最大值
- 发送时间，取聚合告警信息发送的时间
- 持续时长，如果告警已恢复，本批次聚合告警中原始告警条目中最大的lastEvalTime减去firstTriggerTime，如果告警未恢复，使用当前时间减去firtTriggerTime
- 详情链接，{{.N9eUrl}}是常量值
- 其他信息，标签中至少要包含hostname或者instance，没有则为空，聚合后的告警看不出出问题的实例
```
