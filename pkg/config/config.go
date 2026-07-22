// Package config loads and validates service configuration from
// environment variables (12-Factor III. Config), struct-tag-based
// (06-monorepo-structure.md §3.4). Each service defines its own config
// struct and loads it via MustLoad[T] — failing fast at startup on a
// missing required value, never at first request.
package config

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
)

// MustLoad reads T's fields from environment variables using `env:"NAME"`
// struct tags, with an optional `envDefault:"value"` fallback and an
// optional `envRequired:"true"` marker for values with no sane default.
func MustLoad[T any]() T {
	var cfg T
	v := reflect.ValueOf(&cfg).Elem()
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		envKey := field.Tag.Get("env")
		if envKey == "" {
			continue
		}
		raw, ok := os.LookupEnv(envKey)
		if !ok {
			if def, hasDefault := field.Tag.Lookup("envDefault"); hasDefault {
				raw = def
			} else if field.Tag.Get("envRequired") == "true" {
				panic(fmt.Sprintf("config: required env var %s is not set", envKey))
			} else {
				continue
			}
		}
		if err := setField(v.Field(i), raw); err != nil {
			panic(fmt.Sprintf("config: env var %s: %v", envKey, err))
		}
	}
	return cfg
}

func setField(f reflect.Value, raw string) error {
	switch f.Kind() {
	case reflect.String:
		f.SetString(raw)
	case reflect.Int, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return err
		}
		f.SetInt(n)
	case reflect.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return err
		}
		f.SetBool(b)
	case reflect.Slice:
		if f.Type().Elem().Kind() == reflect.String {
			f.Set(reflect.ValueOf(strings.Split(raw, ",")))
			return nil
		}
		return fmt.Errorf("unsupported slice element kind %s", f.Type().Elem().Kind())
	default:
		return fmt.Errorf("unsupported config field kind %s", f.Kind())
	}
	return nil
}
