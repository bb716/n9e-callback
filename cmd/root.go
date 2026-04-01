package cmd

import (
	"fmt"
	"n9e-callback/internal/aggregation"
	"n9e-callback/internal/config"
	"n9e-callback/internal/handler/voice"
	"n9e-callback/internal/handler/wecom"
	"n9e-callback/internal/routers"
	"n9e-callback/internal/utils/tools"
	"n9e-callback/internal/utils/zaplog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "n9e-callback",
	Short: "n9e-callback is a callback for n9e alert",
	RunE: func(cmd *cobra.Command, args []string) error {
		return run()
	},
}

func init() {
	rootCmd.PersistentFlags().StringVar(&config.ConfigFile, "config", "", "config file (default is $HOME/conf/config.yaml)")
	rootCmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print the version number of n9e-callback",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintf(os.Stdout, "version: %s\n", config.Version)
		},
	})
	config.InitConfig()
	aggregation.Aggregator.InitRedis()
	ensureLogDirExists()
	zaplog.NewLogger()
}

func run() error {
	// 启动聚合器后台工作协程
	window := config.AggregationConfig.Window
	if window <= 5 {
		window = 5
	}
	go aggregation.Aggregator.StartWorker(
		time.Duration(window)*time.Second,
		wecom.SendAggregated,
		voice.SendAggregated,
	)

	printRunInfo()
	errSig := make(chan error, 2)
	app := routers.InitRouter()
	go func() {
		err := app.Listen(fmt.Sprintf(":%s", config.ServerConfig.Listen.Port))
		if err != nil {
			errSig <- err
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGINT)

	select {
	case <-quit:
		fmt.Println("app shutdown...")
		app.ShutdownWithTimeout(30 * time.Second)
	case err := <-errSig:
		fmt.Println("app start error: ", err)
		return err
	}

	return nil
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func printRunInfo() {
	msg := fmt.Sprintf("listen: %s, port: %s, log level: %s, config file: %s",
		config.ServerConfig.Listen.Host,
		config.ServerConfig.Listen.Port,
		config.ServerConfig.Log.Level,
		config.ConfigFile,
	)
	zaplog.Logger.Info(msg)
}

func ensureLogDirExists() error {
	if config.LogConfig.AccessPath != "/dev/stdout" {
		dir := filepath.Dir(config.LogConfig.AccessPath)
		if err := tools.EnsureDirectoryExists(dir); err != nil {
			return err
		}
	}
	if config.LogConfig.ErrorPath != "/dev/stderr" {
		dir := filepath.Dir(config.LogConfig.ErrorPath)
		if err := tools.EnsureDirectoryExists(dir); err != nil {
			return err
		}
	}
	return nil

}
