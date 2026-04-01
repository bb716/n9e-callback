package config

import (
	"time"

	"github.com/spf13/viper"
)

var (
	ConfigFile                      = "./conf/config.yaml"
	Timeout           time.Duration = 10 * time.Second
	Version                         = "1.0.0"
	ServerConfig      Server
	FiberConfig       FiberConf
	CorsConfig        Cors
	Jwt               JWT
	LogConfig         Log
	Issuer            = "Damon Tech"
	ProvidersConfig   Providers
	AggregationConfig Aggregation
	RedisConfig       Redis
)

func InitConfig() {
	setupConfig()
}

type Config struct {
	Server           Server    `mapstructure:"server"`
	ChannelProviders Providers `mapstructure:"channel_providers"`
	Redis            Redis     `mapstructure:"redis"`
}

type Server struct {
	Listen      Listen      `mapstructure:"listen"`
	Log         Log         `mapstructure:"log"`
	JWT         JWT         `mapstructure:"jwt"`
	Cors        Cors        `mapstructure:"cors"`
	FiberConfig FiberConf   `mapstructure:"fiber_config"`
	Aggregation Aggregation `mapstructure:"aggregation"`
}

type Redis struct {
	Type     string   `mapstructure:"type"` // standalone or cluster
	Addr     []string `mapstructure:"addr"`
	Password string   `mapstructure:"password"`
	DB       int      `mapstructure:"db"`
}

type Aggregation struct {
	Window int    `mapstructure:"window"`  // 聚合窗口时间，单位秒
	N9eUrl string `mapstructure:"n9e_url"` // 夜莺系统详情链接基准地址
}

type Listen struct {
	Port string `mapstructure:"port"`
	Host string `mapstructure:"host"`
}

type Log struct {
	Level      string `mapstructure:"level"`
	ErrorPath  string `mapstructure:"error_path"`
	AccessPath string `mapstructure:"access_path"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
	Compress   bool   `mapstructure:"compress"`
	JsonFormat bool   `mapstructure:"json_format"`
	LocalTime  bool   `mapstructure:"local_time"`
}

type JWT struct {
	Secret  string `mapstructure:"secret"`
	Expired int    `mapstructure:"expired"`
}

type Cors struct {
	Enabled          bool   `mapstructure:"enabled"`
	AllowOrigins     string `mapstructure:"allow_origins"`
	AllowMethods     string `mapstructure:"allow_methods"`
	AllowHeaders     string `mapstructure:"allow_headers"`
	ExposeHeaders    string `mapstructure:"expose_headers"`
	AllowCredentials bool   `mapstructure:"allow_credentials"`
	MaxAge           int    `mapstructure:"max_age"`
}

type FiberConf struct {
	AppName          string        `mapstructure:"app_name"`
	BodyLimit        int           `mapstructure:"body_limit"`
	Concurrency      int           `mapstructure:"concurrency"`
	Network          string        `mapstructure:"network"`
	Prefork          bool          `mapstructure:"prefork"`
	ReadBufferSize   int           `mapstructure:"read_buffer_size"`
	WriteBufferSize  int           `mapstructure:"write_buffer_size"`
	ReadTimeout      time.Duration `mapstructure:"read_timeout"`
	WriteTimeout     time.Duration `mapstructure:"write_timeout"`
	IdleTimeout      time.Duration `mapstructure:"idle_timeout"`
	DisableKeepalive bool          `mapstructure:"disable_keepalive"`
}

type Providers struct {
	Wecom Wecom `mapstructure:"wecom"`
	Voice Voice `mapstructure:"voice"`
}

type Wecom struct {
	DefaultKey string        `mapstructure:"default_key"`
	Timeout    time.Duration `mapstructure:"timeout"`
}

type Voice struct {
	Tencent Tencent `mapstructure:"tencent"`
	Ali     Ali     `mapstructure:"ali"`
}

type Tencent struct {
	SecretID      string `mapstructure:"secret_id"`
	SecretKey     string `mapstructure:"secret_key"`
	VoiceSdkAppid string `mapstructure:"voice_sdk_appid"`
	TemplateID    string `mapstructure:"template_id"`
	Region        string `mapstructure:"region"`
}

type Ali struct {
	SecretID  string `mapstructure:"secret_id"`
	SecretKey string `mapstructure:"secret_key"`
	TtsCode   string `mapstructure:"tts_code"`
	Region    string `mapstructure:"region"`
}

func setupConfig() {
	if ConfigFile == "" {
		ConfigFile = "./conf/config.yaml"
	}
	viper.SetConfigFile(ConfigFile)

	if err := viper.ReadInConfig(); err != nil {
		panic(err)
	}
	// TODO: add config change listener
	/*
		viper.WatchConfig()
		viper.OnConfigChange(func(in fsnotify.Event) {
			fmt.Println("Config file changed: ", in.Name)
		})
	*/

	config := Config{}
	if err := viper.Unmarshal(&config); err != nil {
		panic(err)
	}

	if config.Server.Log.Level == "" {
		config.Server.Log.Level = "info"
	}

	if config.Server.Log.ErrorPath == "" {
		config.Server.Log.ErrorPath = "/dev/stderr"
	}

	if config.Server.Log.AccessPath == "" {
		config.Server.Log.AccessPath = "/dev/stdout"
	}

	ServerConfig = config.Server
	FiberConfig = config.Server.FiberConfig
	CorsConfig = config.Server.Cors
	Jwt = config.Server.JWT
	ProvidersConfig = config.ChannelProviders
	LogConfig = config.Server.Log
	AggregationConfig = config.Server.Aggregation
	RedisConfig = config.Redis
}
