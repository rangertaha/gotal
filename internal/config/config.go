// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// Package config keeps the options an indicator is called with.
package config

import (
	"maps"
	"slices"
	"time"

	"github.com/rangertaha/gotal/internal"
)

// Config implements gotal.Configurator.
type Config struct {
	kv map[string]any
}

// New returns the values that opts set.
func New(opts ...internal.ConfigOption) (*Config, error) {
	c := &Config{kv: map[string]any{}}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// With returns an option that sets key to value.
func With(key string, value any) internal.ConfigOption {
	return func(c internal.Configurator) error {
		c.Set(key, value)
		return nil
	}
}

func (c *Config) Set(key string, value any) { c.kv[key] = value }

// Keys returns the names that are set, sorted.
func (c *Config) Keys() []string { return slices.Sorted(maps.Keys(c.kv)) }

func (c *Config) Get(key string, defaults ...any) any { return get(c, key, defaults) }

func (c *Config) GetStr(key string, defaults ...string) string { return get(c, key, defaults) }

func (c *Config) GetBool(key string, defaults ...bool) bool { return get(c, key, defaults) }

func (c *Config) GetTime(key string, defaults ...time.Time) time.Time { return get(c, key, defaults) }

func (c *Config) GetDuration(key string, defaults ...time.Duration) time.Duration {
	return get(c, key, defaults)
}

func (c *Config) GetSeries(key string, defaults ...internal.TimeSeries) internal.TimeSeries {
	return get(c, key, defaults)
}

// GetInt also accepts other number types, when they have a whole number.
func (c *Config) GetInt(key string, defaults ...int) int {
	if f, ok := Number(c.kv[key]); ok && f == float64(int(f)) {
		return int(f)
	}
	return first(defaults)
}

// GetFloat accepts every number type.
func (c *Config) GetFloat(key string, defaults ...float64) float64 {
	if f, ok := Number(c.kv[key]); ok {
		return f
	}
	return first(defaults)
}

// get returns the value of key when it has type T, or the default.
func get[T any](c *Config, key string, defaults []T) T {
	if v, ok := c.kv[key].(T); ok {
		return v
	}
	return first(defaults)
}

func first[T any](defaults []T) T {
	var zero T
	if len(defaults) > 0 {
		return defaults[0]
	}
	return zero
}

// Number converts any Go number to a float64.
func Number(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int8:
		return float64(n), true
	case int16:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	case uint:
		return float64(n), true
	case uint8:
		return float64(n), true
	case uint16:
		return float64(n), true
	case uint32:
		return float64(n), true
	case uint64:
		return float64(n), true
	}
	return 0, false
}

var _ internal.Configurator = (*Config)(nil)
