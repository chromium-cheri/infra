package conf

import (
	"gopkg.in/yaml.v2"

	"infra/statsui/backend/model"
)

type Config struct {
	// Address for the server to listen on
	Address string `yaml:"address"`

	// Whether to log debug statements
	LogDebug bool `yaml:"log_debug"`

	DataSources map[string]DataSourceConfig `yaml:"data_sources"`
}

type DataSourceConfig struct {
	Queries map[model.Period]string `yaml:"queries,flow"`
}

func DefaultConfig() *Config {
	return &Config{
		Address:  "localhost:8080",
		LogDebug: true,
	}
}

func LoadConfig(defaultValues *Config, yamlConfig []byte) (*Config, error) {
	var config Config
	if defaultValues == nil {
		config = Config{}
	} else {
		config = *defaultValues
	}
	err := yaml.Unmarshal(yamlConfig, &config)
	if err != nil {
		return nil, err
	}
	return &config, nil
}
