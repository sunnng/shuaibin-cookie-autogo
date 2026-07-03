package config

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Engine: EngineConfig{
			LogLevel:                     "info",
			LogRetentionDays:             7,
			ErrorScreenshotRetentionDays: 30,
			WatchdogTimeoutSeconds:       60,
			RecoveryMaxRetries:           3,
		},
		Scheduler: SchedulerConfig{
			Tasks: []SchedulerTask{
				{Name: "daily", Cron: "0 8 * * *"},
				{Name: "gather", Cron: "0 */2 * * *"},
				{Name: "arena", Cron: "0 12,20 * * *"},
			},
			RunOnStart: []string{"daily"},
		},
		UI: UIConfig{
			HUDEnabled: true,
			WebEnabled: true,
			WebPort:    8080,
		},
		Tasks: TaskConfigs{
			Daily:  map[string]any{"enabled": true},
			Gather: map[string]any{"enabled": true},
			Arena:  map[string]any{"enabled": true},
		},
	}
}
