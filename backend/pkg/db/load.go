package db

import (
	"os"

	"gopkg.in/yaml.v3"
)

// LoadConfigFile parses a YAML file and returns the top-level db configuration.
func LoadConfigFile(path string) (Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	var wrapper struct {
		DB Config `yaml:"db"`
	}
	if err := yaml.Unmarshal(raw, &wrapper); err != nil {
		return Config{}, err
	}

	return wrapper.DB, nil
}

// LoadServiceConfigFile parses a YAML file and returns unified persistence settings.
func LoadServiceConfigFile(path string) (ServiceConfig, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ServiceConfig{}, err
	}

	var wrapper struct {
		Persistence ServiceConfig `yaml:"persistence"`
	}
	if err := yaml.Unmarshal(raw, &wrapper); err != nil {
		return ServiceConfig{}, err
	}

	return wrapper.Persistence, nil
}
