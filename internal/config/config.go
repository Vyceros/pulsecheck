package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/goccy/go-yaml"
)

type Check struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

type Config struct {
	Checks  []Check       `yaml:"checks"`
	Timeout time.Duration `yaml:"timeout"`
}

func Load(path string) (Config, error) {

	data, err := os.ReadFile(path)

	if err != nil {
		return Config{}, fmt.Errorf("Read config : %w", err)
	}

	var cfg Config

	err = yaml.Unmarshal(data, &cfg)

	if err != nil {
		return Config{}, fmt.Errorf("Parse config: %w", err)

	}

	if len(cfg.Checks) == 0 {
		return Config{}, errors.New("No checks defined")

	}

	if cfg.Timeout == 0 {
		cfg.Timeout = 10 * time.Second
	}

	for i, c := range cfg.Checks {
		if c.URL == "" {
			return Config{}, fmt.Errorf("check %d (%q) has no url", i+1, c.Name)
		}
	}

	return cfg, nil

}
