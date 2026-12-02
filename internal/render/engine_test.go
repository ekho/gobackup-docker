package render

import (
	"strings"
	"testing"
)

func TestEngineConfigFromEnv(t *testing.T) {
	t.Run("unset options defer to GoBackup defaults", func(t *testing.T) {
		settings, err := EngineConfigFromEnv(func(string) string { return "" })
		if err != nil {
			t.Fatal(err)
		}
		config := map[string]any{"models": map[string]any{}}
		settings.Apply(config)
		if len(config) != 1 {
			t.Fatalf("unexpected root settings: %v", config)
		}
	})
	for _, tc := range []struct{ name, value string }{
		{"GOBACKUP_DOCKER_WEB_ENABLED", "maybe"},
		{"GOBACKUP_DOCKER_WEB_PORT", "65536"},
		{"GOBACKUP_DOCKER_WEB_PASSWORD_ENV", "SECRET}{OTHER"},
		{"GOBACKUP_DOCKER_ENGINE_CONFIG", "/old-engine.yml"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lookup := map[string]string{tc.name: tc.value}
			_, err := EngineConfigFromEnv(func(name string) string { return lookup[name] })
			if err == nil || !strings.Contains(err.Error(), tc.name) {
				t.Fatalf("want an error naming %s, got %v", tc.name, err)
			}
			if strings.Contains(err.Error(), tc.value) {
				t.Fatalf("error contains the input value: %v", err)
			}
		})
	}
}
