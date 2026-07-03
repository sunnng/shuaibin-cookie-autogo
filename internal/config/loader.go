package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/fsnotify/fsnotify"
	"github.com/pelletier/go-toml/v2"
)

// Loader 配置加载器接口
type Loader interface {
	Load() (*Config, error)
	Watch(callback func(*Config)) error
	Stop()
}

type fileLoader struct {
	path     string
	mu       sync.RWMutex
	cfg      *Config
	watcher  *fsnotify.Watcher
	stopChan chan struct{}
}

// NewLoader 创建基于文件的配置加载器
func NewLoader(path string) Loader {
	return &fileLoader{
		path:     path,
		stopChan: make(chan struct{}),
	}
}

func (f *fileLoader) Load() (*Config, error) {
	data, err := os.ReadFile(f.path)
	if err != nil {
		if os.IsNotExist(err) {
			cfg := DefaultConfig()
			if werr := f.writeDefault(); werr != nil {
				return nil, fmt.Errorf("write default config: %w", werr)
			}
			f.cfg = cfg
			return cfg, nil
		}
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if err := validate(&cfg); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	f.mu.Lock()
	f.cfg = &cfg
	f.mu.Unlock()
	return &cfg, nil
}

func (f *fileLoader) Watch(callback func(*Config)) error {
	if callback == nil {
		return fmt.Errorf("callback is nil")
	}

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("create watcher: %w", err)
	}
	f.watcher = watcher

	dir := filepath.Dir(f.path)
	if err := watcher.Add(dir); err != nil {
		return fmt.Errorf("watch config dir: %w", err)
	}

	go func() {
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				if event.Op&fsnotify.Write == fsnotify.Write || event.Op&fsnotify.Create == fsnotify.Create {
					if event.Name == f.path {
						cfg, err := f.Load()
						if err == nil {
							callback(cfg)
						}
					}
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				_ = err
			case <-f.stopChan:
				return
			}
		}
	}()
	return nil
}

func (f *fileLoader) Stop() {
	close(f.stopChan)
	if f.watcher != nil {
		_ = f.watcher.Close()
	}
}

func (f *fileLoader) writeDefault() error {
	if err := os.MkdirAll(filepath.Dir(f.path), 0755); err != nil {
		return err
	}
	data, err := toml.Marshal(DefaultConfig())
	if err != nil {
		return err
	}
	return os.WriteFile(f.path, data, 0644)
}

func validate(cfg *Config) error {
	if cfg.Engine.WatchdogTimeoutSeconds <= 0 {
		cfg.Engine.WatchdogTimeoutSeconds = 60
	}
	if cfg.Engine.RecoveryMaxRetries < 0 {
		cfg.Engine.RecoveryMaxRetries = 3
	}
	if cfg.UI.WebPort <= 0 {
		cfg.UI.WebPort = 8080
	}
	return nil
}
