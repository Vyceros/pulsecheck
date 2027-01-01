package config

import (
	"errors"
	"fmt"
	"github.com/goccy/go-yaml"
	"os"
)

type Check struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

type Config struct {
	Checks []Check `yaml:"checks"`
}

func Load(path string) (Config, error) {
	// 1. READ: os.ReadFile(path) gives you data and err
	//    on error: return Config{}, fmt.Errorf("read config: %w", err)

	// 2. PARSE: declare var cfg Config, then call yaml.Unmarshal(data, &cfg)
	//    on error: same pattern, with "parse config: %w"

	// 3. VALIDATE: if len(cfg.Checks) == 0
	//    return Config{}, errors.New("no checks defined")

	// 4. return cfg, nil
}
