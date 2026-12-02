package render

import (
	"fmt"
	"maps"
	"strconv"
)

// EngineConfig holds the operator's process settings for the generated YAML.
type EngineConfig struct {
	web     map[string]any
	workdir string
}

// EngineConfigFromEnv reads the supervisor's GoBackup settings. Missing
// values are omitted so GoBackup can apply its own defaults.
func EngineConfigFromEnv(getenv func(string) string) (EngineConfig, error) {
	if getenv("GOBACKUP_DOCKER_ENGINE_CONFIG") != "" {
		return EngineConfig{}, fmt.Errorf("GOBACKUP_DOCKER_ENGINE_CONFIG has been replaced by GOBACKUP_DOCKER_WEB_* and GOBACKUP_DOCKER_WORKDIR")
	}
	web := map[string]any{}
	if value := getenv("GOBACKUP_DOCKER_WEB_ENABLED"); value != "" {
		enabled, err := strconv.ParseBool(value)
		if err != nil {
			return EngineConfig{}, fmt.Errorf("GOBACKUP_DOCKER_WEB_ENABLED must be a boolean")
		}
		web["enabled"] = enabled
	}
	if value := getenv("GOBACKUP_DOCKER_WEB_PORT"); value != "" {
		port, err := strconv.ParseUint(value, 10, 16)
		if err != nil {
			return EngineConfig{}, fmt.Errorf("GOBACKUP_DOCKER_WEB_PORT must be an integer from 0 to 65535")
		}
		web["port"] = int(port)
	}
	if host := getenv("GOBACKUP_DOCKER_WEB_HOST"); host != "" {
		web["host"] = host
	}
	if username := getenv("GOBACKUP_DOCKER_WEB_USERNAME"); username != "" {
		web["username"] = username
	}
	if name := getenv("GOBACKUP_DOCKER_WEB_PASSWORD_ENV"); name != "" {
		ref := "{" + name + "}"
		if refPrefixLen(ref) != len(ref) {
			return EngineConfig{}, fmt.Errorf("GOBACKUP_DOCKER_WEB_PASSWORD_ENV must name a GoBackup environment variable matching [A-Za-z][A-Za-z0-9_]+")
		}
		web["password"] = "$" + ref
	}
	return EngineConfig{web: web, workdir: getenv("GOBACKUP_DOCKER_WORKDIR")}, nil
}

// Apply adds root settings to a freshly generated config. The web settings are
// copied because the reconciler escapes dollar signs in the resulting YAML.
func (c EngineConfig) Apply(config map[string]any) {
	if len(c.web) > 0 {
		config["web"] = maps.Clone(c.web)
	}
	if c.workdir != "" {
		config["workdir"] = c.workdir
	}
}
