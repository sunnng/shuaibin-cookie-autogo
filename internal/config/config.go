package config

// SchedulerTask 单个定时任务
type SchedulerTask struct {
	Name string `toml:"name"`
	Cron string `toml:"cron"`
}

// EngineConfig Engine 配置
type EngineConfig struct {
	LogLevel                     string `toml:"log_level"`
	LogRetentionDays             int    `toml:"log_retention_days"`
	ErrorScreenshotRetentionDays int    `toml:"error_screenshot_retention_days"`
	WatchdogTimeoutSeconds       int    `toml:"watchdog_timeout_seconds"`
	RecoveryMaxRetries           int    `toml:"recovery_max_retries"`
}

// SchedulerConfig 调度器配置
type SchedulerConfig struct {
	Tasks      []SchedulerTask `toml:"tasks"`
	RunOnStart []string        `toml:"run_on_start"`
}

// UIConfig UI 配置
type UIConfig struct {
	HUDEnabled bool `toml:"hud_enabled"`
	WebEnabled bool `toml:"web_enabled"`
	WebPort    int  `toml:"web_port"`
}

// TaskConfigs 各任务配置
type TaskConfigs struct {
	Daily  map[string]any `toml:"daily"`
	Gather map[string]any `toml:"gather"`
	Arena  map[string]any `toml:"arena"`
}

// Config 总配置
type Config struct {
	Engine    EngineConfig    `toml:"engine"`
	Scheduler SchedulerConfig `toml:"scheduler"`
	UI        UIConfig        `toml:"ui"`
	Tasks     TaskConfigs     `toml:"tasks"`
}
