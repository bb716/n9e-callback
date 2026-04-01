package n9e

type Event struct {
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
	IsRecoverd       bool              `json:"is_recoverd"`
}
