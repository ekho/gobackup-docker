package render

import (
	"fmt"
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

// LoadEngineConfig reads the operator-owned settings for the GoBackup process.
// Model profiles are loaded separately and remain the only source of models.
func LoadEngineConfig(path, outputPath string) (map[string]any, error) {
	if path == "" {
		return nil, nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open engine config: %w", err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat engine config: %w", err)
	}
	if output, err := os.Stat(outputPath); err == nil && os.SameFile(info, output) {
		return nil, fmt.Errorf("engine config %q must be separate from the generated output", path)
	}

	var config map[string]any
	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(&config); err != nil && err != io.EOF {
		return nil, fmt.Errorf("parse engine config %q: %w", path, err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("engine config %q must contain a single YAML document", path)
	}
	for key, value := range config {
		switch key {
		case "web":
			web, ok := value.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("engine config %q: web must be a mapping", path)
			}
			if err := validateWebSettings(web); err != nil {
				return nil, fmt.Errorf("engine config %q: %w", path, err)
			}
		case "workdir":
			if _, ok := value.(string); !ok {
				return nil, fmt.Errorf("engine config %q: workdir must be a string", path)
			}
		default:
			return nil, fmt.Errorf("engine config %q: unsupported root key %q (allowed: web, workdir)", path, key)
		}
	}
	return config, nil
}

func validateWebSettings(web map[string]any) error {
	for key, value := range web {
		switch key {
		case "host", "username", "password":
			if _, ok := value.(string); !ok {
				return fmt.Errorf("web.%s must be a string", key)
			}
		case "enabled":
			switch value.(type) {
			case bool, string:
			default:
				return fmt.Errorf("web.enabled must be a boolean or string")
			}
		case "port":
			switch value.(type) {
			case int, string:
			default:
				return fmt.Errorf("web.port must be an integer or string")
			}
		}
	}
	return nil
}
