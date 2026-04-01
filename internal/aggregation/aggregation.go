package aggregation

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"n9e-callback/internal/config"
	"n9e-callback/internal/utils/tools"
	"n9e-callback/internal/utils/zaplog"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// 告警事件原始结构体
/*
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
	Tags             []string          `json:"tags"`
	TagsMap          map[string]string `json:"tags_map"`
	AnnotationsJson  map[string]string `json:"annotations_json"`
	TargetIdent      string            `json:"target_ident"`
	TargetNote       string            `json:"target_note"`
	NotifyRecoverd   int               `json:"notify_recoverd"`
	IsRecovered      bool              `json:"is_recovered"`
}
*/

// 顶层是数组，所以直接用切片接收
type AlertEvent []AlertEventItem

// 单个告警事件结构体
type AlertEventItem struct {
	ID                int               `json:"id"`
	Cate              string            `json:"cate"`
	Cluster           string            `json:"cluster"`
	DatasourceID      int               `json:"datasource_id"`
	GroupID           int               `json:"group_id"`
	GroupName         string            `json:"group_name"`
	Hash              string            `json:"hash"`
	RuleID            int               `json:"rule_id"`
	RuleName          string            `json:"rule_name"`
	RuleNote          string            `json:"rule_note"`
	RuleProd          string            `json:"rule_prod"`
	RuleAlgo          string            `json:"rule_algo"`
	Severity          int               `json:"severity"`
	PromForDuration   int               `json:"prom_for_duration"`
	PromQL            string            `json:"prom_ql"`
	RuleConfig        RuleConfig        `json:"rule_config"`
	PromEvalInterval  int               `json:"prom_eval_interval"`
	Callbacks         []any             `json:"callbacks"`
	RunbookURL        string            `json:"runbook_url"`
	NotifyRecovered   int               `json:"notify_recovered"`
	TargetIdent       string            `json:"target_ident"`
	TargetNote        string            `json:"target_note"`
	TriggerTime       int64             `json:"trigger_time"`
	TriggerValue      string            `json:"trigger_value"`
	TriggerValues     string            `json:"trigger_values"`
	TriggerValuesJSON TriggerValuesJSON `json:"trigger_values_json"`
	Tags              []string          `json:"tags"`
	TagsMap           map[string]string `json:"tags_map"`
	OriginalTags      []string          `json:"original_tags"`
	Annotations       map[string]string `json:"annotations"`
	IsRecovered       bool              `json:"is_recovered"`
	LastEvalTime      int64             `json:"last_eval_time"`
	LastSentTime      int64             `json:"last_sent_time"`
	FirstEvalTime     int64             `json:"first_eval_time"`
	NotifyCurNumber   int               `json:"notify_cur_number"`
	FirstTriggerTime  int64             `json:"first_trigger_time"`
	ExtraConfig       ExtraConfig       `json:"extra_config"`
	Status            int               `json:"status"`
	Claimant          string            `json:"claimant"`
	SubRuleID         int               `json:"sub_rule_id"`
	ExtraInfo         *any              `json:"extra_info"`
	Target            *any              `json:"target"`
	RecoverConfig     RecoverConfig     `json:"recover_config"`
	RuleHash          string            `json:"rule_hash"`
	ExtraInfoMap      *any              `json:"extra_info_map"`
	NotifyRuleIDs     []int             `json:"notify_rule_ids"`
	NotifyRuleID      int               `json:"notify_rule_id"`
	NotifyRuleName    string            `json:"notify_rule_name"`
	NotifyVersion     int               `json:"notify_version"`
	NotifyRules       *any              `json:"notify_rules"`
	RecoverTime       int64             `json:"recover_time"`
}

// rule_config 结构体
type RuleConfig struct {
	Queries []Query `json:"queries"`
}

type Query struct {
	PromQL   string `json:"prom_ql"`
	Severity int    `json:"severity"`
}

// trigger_values_json 结构体
type TriggerValuesJSON struct {
	ValuesWithUnit ValuesWithUnit `json:"values_with_unit"`
}

type ValuesWithUnit struct {
	V ValueItem `json:"v"`
}

type ValueItem struct {
	Value int    `json:"value"`
	Unit  string `json:"unit"`
	Text  string `json:"text"`
	Stat  int    `json:"stat"`
}

// extra_config
type ExtraConfig struct {
	EnrichQueries []any `json:"enrich_queries"`
}

// recover_config
type RecoverConfig struct {
	JudgeType  int    `json:"judge_type"`
	RecoverExp string `json:"recover_exp"`
}

// AggregationKey 定义了告警聚合的维度
type AggregationKey struct {
	RuleName       string
	Severity       int
	IsRecovered    bool
	ChannelType    string
	DispatchTarget string
}

func (k AggregationKey) Hash() string {
	data := fmt.Sprintf("%s_%d_%v_%s_%s", k.RuleName, k.Severity, k.IsRecovered, k.ChannelType, k.DispatchTarget)
	return fmt.Sprintf("%x", md5.Sum([]byte(data)))
}

// RenderData 用于模板渲染的数据结构
type RenderData struct {
	IsRecovered   bool
	Severity      int
	AlertCount    int
	RuleName      string
	TriggerTime   string
	RecoveredTime string
	CurrentValue  string
	DurationTime  string
	SendTime      string
	Clusters      []string
	Namespaces    []string
	Job           string
	Instances     []string
	Hostnames     []string
	Pods          []string
	N9eUrl        string
}

// ... (AlertAggregator and related methods)

// GetRenderData 计算并返回用于模板渲染的数据
func GetRenderData(key AggregationKey, events []AlertEventItem) RenderData {
	if len(events) == 0 {
		return RenderData{}
	}

	now := time.Now()
	data := RenderData{
		IsRecovered: key.IsRecovered,
		Severity:    key.Severity,
		AlertCount:  len(events),
		RuleName:    key.RuleName,
		SendTime:    now.Format("2006-01-02 15:04:05"),
		N9eUrl:      fmt.Sprintf("%s/%d", config.AggregationConfig.N9eUrl, events[0].ID),
	}

	var minTriggerTime int64 = 0
	var maxLastEvalTime int64 = 0
	var minFirstTriggerTime int64 = 0
	var values []float64

	for i, ev := range events {
		// 计算 TriggerTime (min of trigger_time)
		if i == 0 || ev.TriggerTime < minTriggerTime {
			minTriggerTime = ev.TriggerTime
		}

		// 计算 RecoveredTime (max of last_eval_time)
		if ev.LastEvalTime > maxLastEvalTime {
			maxLastEvalTime = ev.LastEvalTime
		}

		// 计算 FirstTriggerTime (min of first_trigger_time)
		if i == 0 || ev.FirstTriggerTime < minFirstTriggerTime {
			minFirstTriggerTime = ev.FirstTriggerTime
		}

		// 收集数值用于计算 RecoveredValue
		if val, err := strconv.ParseFloat(ev.TriggerValue, 64); err == nil {
			values = append(values, val)
		}

		// 提取对象信息，如果事件数超过10，则只取前10个事件
		if i < 10 {
			if ev.TagsMap["instance"] != "" {
				if !tools.IsContains(data.Instances, ev.TagsMap["instance"]) {
					data.Instances = append(data.Instances, ev.TagsMap["instance"])
				}
			}

			if ev.TagsMap["hostname"] != "" {
				if !tools.IsContains(data.Hostnames, ev.TagsMap["hostname"]) {
					data.Hostnames = append(data.Hostnames, ev.TagsMap["hostname"])
				}
			}
			if ev.TagsMap["pod"] != "" {
				if !tools.IsContains(data.Pods, ev.TagsMap["pod"]) {
					data.Pods = append(data.Pods, ev.TagsMap["pod"])
				}
			} else if ev.TagsMap["pod_name"] != "" {
				if !tools.IsContains(data.Pods, ev.TagsMap["pod_name"]) {
					data.Pods = append(data.Pods, ev.TagsMap["pod_name"])
				}
			}
		}

		// 提取所有事件的公共信息
		if ev.TagsMap["cluster"] != "" {
			if !tools.IsContains(data.Clusters, ev.TagsMap["cluster"]) {
				data.Clusters = append(data.Clusters, ev.TagsMap["cluster"])
			}
		}
		if ev.TagsMap["namespace"] != "" {
			if !tools.IsContains(data.Namespaces, ev.TagsMap["namespace"]) {
				data.Namespaces = append(data.Namespaces, ev.TagsMap["namespace"])
			}
		}
		if data.Job == "" {
			data.Job = ev.TagsMap["job"]
		}
	}

	data.TriggerTime = time.Unix(minTriggerTime, 0).Format("2006-01-02 15:04:05")
	data.RecoveredTime = time.Unix(maxLastEvalTime, 0).Format("2006-01-02 15:04:05")

	// 计算 CurrentValue
	if len(values) > 0 {
		finalVal := values[0]
		for _, v := range values {
			if key.IsRecovered {
				if v < finalVal {
					finalVal = v
				}
			} else {
				if v > finalVal {
					finalVal = v
				}
			}
		}
		data.CurrentValue = fmt.Sprintf("%.2f", finalVal)
	}

	// 计算持续时长
	var duration time.Duration
	if key.IsRecovered {
		duration = time.Duration(maxLastEvalTime-minFirstTriggerTime) * time.Second
	} else {
		duration = time.Since(time.Unix(minFirstTriggerTime, 0))
	}
	data.DurationTime = formatDuration(duration)

	return data
}

func formatDuration(d time.Duration) string {
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm %ds", days, hours, minutes, seconds)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
	}
	if minutes > 0 {
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}
	return fmt.Sprintf("%ds", seconds)
}

// AlertAggregator 是线程安全的告警聚合器，现在支持 Redis 分布式存储
type AlertAggregator struct {
	mu            sync.Mutex
	groupedAlerts map[AggregationKey][]AlertEventItem // 保留内存模式作为备选
	redisClient   redis.Cmdable                       // 使用 Cmdable 接口以兼容单实例和集群
	ctx           context.Context
}

var Aggregator = NewAlertAggregator()

// FlushHandler 定义了处理聚合告警的函数类型
type FlushHandler func(target string, events []AlertEventItem) error

// NewAlertAggregator 创建一个新的聚合器实例
func NewAlertAggregator() *AlertAggregator {
	return &AlertAggregator{
		groupedAlerts: make(map[AggregationKey][]AlertEventItem),
		ctx:           context.Background(),
	}
}

// InitRedis 初始化 Redis 客户端
func (a *AlertAggregator) InitRedis() {
	if len(config.RedisConfig.Addr) == 0 {
		zaplog.Logger.Warn("Redis address is empty, using memory mode for aggregation (not recommended for multi-instance)")
		return
	}

	switch config.RedisConfig.Type {
	case "cluster":
		a.redisClient = redis.NewClusterClient(&redis.ClusterOptions{
			Addrs:    config.RedisConfig.Addr,
			Password: config.RedisConfig.Password,
		})
		zaplog.Logger.Info("Connecting to Redis Cluster...")
	default: // 默认为 standalone
		a.redisClient = redis.NewClient(&redis.Options{
			Addr:     config.RedisConfig.Addr[0],
			Password: config.RedisConfig.Password,
			DB:       config.RedisConfig.DB,
		})
		zaplog.Logger.Info("Connecting to Standalone Redis...")
	}

	// 测试连接
	if err := a.redisClient.Ping(a.ctx).Err(); err != nil {
		zaplog.Logger.Errorf("Failed to connect to Redis: %v", err)
		a.redisClient = nil
		return
	}
	zaplog.Logger.Info("Connected to Redis for distributed aggregation")
}

// StartWorker 启动后台聚合刷新任务
func (a *AlertAggregator) StartWorker(interval time.Duration, wecomHandler, voiceHandler FlushHandler) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		if a.redisClient != nil {
			a.flushAndSendRedis(wecomHandler, voiceHandler)
		} else {
			a.flushAndSendMemory(wecomHandler, voiceHandler)
		}
	}
}

// flushAndSendMemory 内存模式的刷新和发送（原有逻辑）
func (a *AlertAggregator) flushAndSendMemory(wecomHandler, voiceHandler FlushHandler) {
	flushedGroups := a.Flush()
	if flushedGroups == nil {
		return
	}

	for key, events := range flushedGroups {
		a.sendEvents(key, events, wecomHandler, voiceHandler)
	}
}

// flushAndSendRedis Redis 分布式模式的刷新和发送
func (a *AlertAggregator) flushAndSendRedis(wecomHandler, voiceHandler FlushHandler) {
	// 1. 获取所有过期的 bucket
	now := time.Now().Unix()
	buckets, err := a.redisClient.ZRangeByScore(a.ctx, "agg_buckets", &redis.ZRangeBy{
		Min: "-inf",
		Max: strconv.FormatInt(now, 10),
	}).Result()

	if err != nil {
		zaplog.Logger.Errorf("Failed to get expired buckets from Redis: %v", err)
		return
	}

	for _, bucketKey := range buckets {
		// 2. 尝试抢占分布式锁
		lockKey := fmt.Sprintf("lock:%s", bucketKey)
		ok, err := a.redisClient.SetNX(a.ctx, lockKey, "1", 30*time.Second).Result()
		if err != nil || !ok {
			continue // 抢锁失败，说明其他实例正在处理
		}

		// 3. 抢锁成功，处理该 bucket
		go func(bKey string) {
			defer a.redisClient.Del(a.ctx, lockKey)

			// 获取该 bucket 的元数据（聚合维度信息）
			metaKey := fmt.Sprintf("meta:%s", bKey)
			metaData, err := a.redisClient.Get(a.ctx, metaKey).Result()
			if err != nil {
				zaplog.Logger.Errorf("Failed to get bucket metadata: %v", err)
				return
			}

			var key AggregationKey
			if err := json.Unmarshal([]byte(metaData), &key); err != nil {
				zaplog.Logger.Errorf("Failed to unmarshal bucket metadata: %v", err)
				return
			}

			// 原子地弹出所有事件并删除相关键
			eventsKey := fmt.Sprintf("events:%s", bKey)

			// 使用管道确保原子性
			pipe := a.redisClient.Pipeline()
			eventsCmd := pipe.LRange(a.ctx, eventsKey, 0, -1)
			pipe.Del(a.ctx, eventsKey, metaKey)
			pipe.ZRem(a.ctx, "agg_buckets", bKey)
			_, err = pipe.Exec(a.ctx)
			if err != nil {
				zaplog.Logger.Errorf("Failed to flush bucket data from Redis: %v", err)
				return
			}

			eventStrings := eventsCmd.Val()
			if len(eventStrings) == 0 {
				return
			}

			var events []AlertEventItem
			for _, s := range eventStrings {
				var ev AlertEventItem
				if err := json.Unmarshal([]byte(s), &ev); err == nil {
					events = append(events, ev)
				}
			}

			if len(events) > 0 {
				a.sendEvents(key, events, wecomHandler, voiceHandler)
			}
		}(bucketKey)
	}
}

// sendEvents 发送告警逻辑
func (a *AlertAggregator) sendEvents(k AggregationKey, evs []AlertEventItem, wecomHandler, voiceHandler FlushHandler) {
	var err error
	switch k.ChannelType {
	case "wecom":
		if wecomHandler != nil {
			err = wecomHandler(k.DispatchTarget, evs)
		}
	case "voice":
		if voiceHandler != nil {
			err = voiceHandler(k.DispatchTarget, evs)
		}
	}
	if err != nil {
		zaplog.Logger.Errorf("Failed to send aggregated alerts for %s channel (%s): %v\n", k.ChannelType, k.DispatchTarget, err)
	}
}

// Add 将一个告警事件添加到聚合器中
func (a *AlertAggregator) Add(key AggregationKey, event AlertEventItem) {
	if a.redisClient != nil {
		a.addRedis(key, event)
	} else {
		a.addMemory(key, event)
	}
}

func (a *AlertAggregator) addMemory(key AggregationKey, event AlertEventItem) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.groupedAlerts[key] = append(a.groupedAlerts[key], event)
}

func (a *AlertAggregator) addRedis(key AggregationKey, event AlertEventItem) {
	h := key.Hash()
	eventJSON, _ := json.Marshal(event)
	metaJSON, _ := json.Marshal(key)

	pipe := a.redisClient.Pipeline()
	// 存储事件
	pipe.RPush(a.ctx, fmt.Sprintf("events:%s", h), eventJSON)
	// 存储元数据（聚合维度）
	pipe.SetNX(a.ctx, fmt.Sprintf("meta:%s", h), metaJSON, 1*time.Hour)
	// 如果是该 bucket 的第一条告警，设置过期时间（聚合窗口结束时间）
	score := float64(time.Now().Unix() + int64(config.AggregationConfig.Window))
	pipe.ZAddNX(a.ctx, "agg_buckets", redis.Z{
		Score:  score,
		Member: h,
	})
	_, err := pipe.Exec(a.ctx)
	if err != nil {
		zaplog.Logger.Errorf("Failed to add alert to Redis: %v", err)
	}
}

// Flush 取出当前所有分组的告警并清空聚合器（仅用于内存模式）
func (a *AlertAggregator) Flush() map[AggregationKey][]AlertEventItem {
	a.mu.Lock()
	defer a.mu.Unlock()

	if len(a.groupedAlerts) == 0 {
		return nil
	}

	flushedAlerts := a.groupedAlerts
	a.groupedAlerts = make(map[AggregationKey][]AlertEventItem)

	return flushedAlerts
}
