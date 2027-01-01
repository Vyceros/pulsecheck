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

	return cfg, nil

}
