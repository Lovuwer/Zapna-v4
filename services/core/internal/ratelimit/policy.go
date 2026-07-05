package ratelimit

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

var (
	ErrPolicyMissing = errors.New("rate.limit_policy_missing")
	ErrPolicyInvalid = errors.New("rate.limit_policy_invalid")
)

const DefaultConfigFileName = "api_rate_limit_policy.v1.json"

type Config struct {
	SchemaVersion string   `json:"schema_version"`
	Policies      []Policy `json:"policies"`
}

type Policy struct {
	PolicyKey             string `json:"policy_key"`
	PolicyVersion         int    `json:"policy_version"`
	RoutePattern          string `json:"route_pattern"`
	Method                string `json:"method"`
	BucketKeyTemplate     string `json:"bucket_key_template"`
	Limit                 int    `json:"limit"`
	WindowSeconds         int    `json:"window_seconds"`
	Burst                 int    `json:"burst"`
	Scope                 string `json:"scope"`
	Owner                 string `json:"owner"`
	Production            bool   `json:"production"`
	CounterSource         string `json:"counter_source,omitempty"`
	RedisUnavailable      string `json:"redis_unavailable,omitempty"`
	ProblemCode           string `json:"problem_code,omitempty"`
	RetryAfterCapSeconds  int    `json:"retry_after_cap_seconds,omitempty"`
	StagingDrillPerMinute int    `json:"staging_drill_per_minute,omitempty"`
	WindowSource          string `json:"window_source,omitempty"`
}

func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- caller selects the configured policy file path; content is schema validated before use.
	if err != nil {
		return Config{}, err
	}
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, err
	}
	return config, ValidateConfig(config)
}

func LoadDefaultConfig() (Config, error) {
	path, err := ResolveDefaultConfigPath()
	if err != nil {
		return Config{}, err
	}
	return LoadConfig(path)
}

func ResolveDefaultConfigPath() (string, error) {
	workingDirectory, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for directory := workingDirectory; ; directory = filepath.Dir(directory) {
		candidates := []string{
			filepath.Join(directory, "config", DefaultConfigFileName),
			filepath.Join(directory, "services", "core", "config", DefaultConfigFileName),
		}
		for _, candidate := range candidates {
			info, err := os.Stat(candidate)
			if err == nil && !info.IsDir() {
				return candidate, nil
			}
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			break
		}
	}
	return "", ErrPolicyMissing
}

func ValidateConfig(config Config) error {
	seen := map[string]bool{}
	for _, policy := range config.Policies {
		if policy.PolicyKey == "" || policy.PolicyVersion <= 0 || policy.RoutePattern == "" || policy.Method == "" || policy.Limit <= 0 || policy.Owner == "" {
			return ErrPolicyInvalid
		}
		if policy.WindowSource == "" && policy.WindowSeconds <= 0 {
			return ErrPolicyInvalid
		}
		if policy.WindowSource != "" && policy.WindowSeconds < 0 {
			return ErrPolicyInvalid
		}
		if policy.RetryAfterCapSeconds < 0 || policy.StagingDrillPerMinute < 0 {
			return ErrPolicyInvalid
		}
		if seen[policy.PolicyKey] {
			return ErrPolicyInvalid
		}
		seen[policy.PolicyKey] = true
	}
	return nil
}

func (c Config) ByKey(key string) (Policy, bool) {
	for _, policy := range c.Policies {
		if policy.PolicyKey == key {
			return policy, true
		}
	}
	return Policy{}, false
}

func (p Policy) Window() time.Duration {
	return time.Duration(p.WindowSeconds) * time.Second
}

func (p Policy) ExceededProblemCode() string {
	if p.ProblemCode != "" {
		return p.ProblemCode
	}
	return "rate.limit_exceeded"
}
