package config

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"unicode"
)

// UseCase holds configuration parameters for the use case layer.
type UseCase struct {
	AllowedHost   string
	AllowedScheme string
}

// Config aggregates all subconfigs.
type Config struct {
	UseCase UseCase
}

// NewConfig creates and fills a new [Config] instance or returns an error if some variable is missing.
func NewConfig() (*Config, error) {
	cfg := &Config{}

	if err := cfg.loadConfig(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// loadConfig fills [Config] subconfigs.
// It returns an error if any required variable is missing.
func (c *Config) loadConfig() error {
	quotes := []string{`"`, "'", "`"}

	for envKey, field := range c.getConfigMap() {
		val, ok := os.LookupEnv(envKey)
		if !ok {
			return fmt.Errorf("missing required env variable (%s)", envKey)
		}
		val = strings.TrimSpace(val)

		for _, quote := range quotes {
			if len(val) >= 2 && strings.HasPrefix(val, quote) && strings.HasSuffix(val, quote) {
				val = val[1 : len(val)-1]
				break
			}
		}

		field.SetString(val)
	}

	return nil
}

// getConfigMap returns [Config] map for filling variables.
func (c *Config) getConfigMap() map[string]reflect.Value {
	v := reflect.ValueOf(c).Elem()
	t := v.Type()

	configMap := make(map[string]reflect.Value)

	for i := range t.NumField() {
		subConfig := t.Field(i)
		if !subConfig.IsExported() || subConfig.Type.Kind() != reflect.Struct {
			continue
		}

		subConfigV := v.Field(i)
		subConfigT := subConfig.Type

		for j := range subConfigT.NumField() {
			configMap[toUpperSnakeCase(subConfigT.Field(j).Name)] = subConfigV.Field(j)
		}
	}

	return configMap
}

// toUpperSnakeCase formats string from CamelCase to UPPER_SNAKE_CASE.
func toUpperSnakeCase(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 4)

	runes := []rune(s)
	for i, r := range runes {
		if i > 0 && unicode.IsUpper(r) {
			prev := runes[i-1]
			nextIsLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])

			if unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && nextIsLower) {
				b.WriteByte('_')
			}
		}
		b.WriteRune(unicode.ToUpper(r))
	}

	return b.String()
}
