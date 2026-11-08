package service

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Load resolves defaults, optional YAML file, then environment (env wins on set keys).
func Load[T any](e Env) (T, error) {
	var zero T
	out := zero
	if err := applyDefaults(reflect.ValueOf(&out).Elem()); err != nil {
		return zero, err
	}
	path, _, err := discoverConfigPath(e)
	if err != nil {
		return zero, err
	}
	if path != "" {
		if err := mergeYAMLFile(&out, path); err != nil {
			return zero, err
		}
	}
	if err := applyEnvOverlay(reflect.ValueOf(&out).Elem(), e); err != nil {
		return zero, err
	}
	if err := validateRequired(reflect.ValueOf(&out).Elem()); err != nil {
		return zero, err
	}
	return out, nil
}

func mergeYAMLFile(dst any, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	dec := yaml.NewDecoder(strings.NewReader(string(data)))
	dec.KnownFields(true)
	if err := dec.Decode(dst); err != nil {
		if strings.Contains(err.Error(), "field") && strings.Contains(err.Error(), "not found") {
			return fmt.Errorf("config yaml: %w", err)
		}
		return fmt.Errorf("config yaml: %w", err)
	}
	return nil
}

func walkStruct(v reflect.Value, fn func(f reflect.Value, sf reflect.StructField) error) error {
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return nil
	}
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		sf := t.Field(i)
		if sf.PkgPath != "" {
			continue
		}
		fv := v.Field(i)
		if sf.Anonymous && fv.Kind() == reflect.Struct {
			if err := walkStruct(fv, fn); err != nil {
				return err
			}
			continue
		}
		if fv.Kind() == reflect.Struct {
			if err := walkStruct(fv, fn); err != nil {
				return err
			}
			continue
		}
		if err := fn(fv, sf); err != nil {
			return err
		}
	}
	return nil
}

func applyDefaults(v reflect.Value) error {
	return walkStruct(v, func(f reflect.Value, sf reflect.StructField) error {
		def := sf.Tag.Get("envDefault")
		if def == "" || !f.CanSet() {
			return nil
		}
		switch f.Kind() {
		case reflect.String:
			if f.String() == "" {
				f.SetString(def)
			}
		case reflect.Int, reflect.Int64:
			if f.Int() == 0 {
				n, err := strconv.ParseInt(def, 10, 64)
				if err != nil {
					return fmt.Errorf("%s envDefault: %w", sf.Name, err)
				}
				f.SetInt(n)
			}
		case reflect.Bool:
			if !f.Bool() {
				b, err := parseBoolDefault(def)
				if err != nil {
					return err
				}
				f.SetBool(b)
			}
		}
		return nil
	})
}

func parseBoolDefault(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes", "on":
		return true, nil
	case "0", "false", "no", "off":
		return false, nil
	default:
		return false, fmt.Errorf("invalid bool default %q", s)
	}
}

func applyEnvOverlay(v reflect.Value, e Env) error {
	return walkStruct(v, func(f reflect.Value, sf reflect.StructField) error {
		key := sf.Tag.Get("env")
		if key == "" || !f.CanSet() {
			return nil
		}
		val, ok := e.Lookup(key)
		if !ok {
			return nil
		}
		return setFieldFromEnv(f, sf, val)
	})
}

func setFieldFromEnv(f reflect.Value, sf reflect.StructField, val string) error {
	switch f.Kind() {
	case reflect.String:
		f.SetString(val)
		return nil
	case reflect.Bool:
		truthy := sf.Tag.Get("envTruthy")
		if truthy != "" {
			f.SetBool(strings.TrimSpace(val) == truthy || strings.EqualFold(val, "true"))
			return nil
		}
		b, err := parseBoolDefault(val)
		if err != nil && val != "" {
			return fmt.Errorf("%s: %w", sf.Name, err)
		}
		f.SetBool(b)
		return nil
	case reflect.Int, reflect.Int64:
		if val == "" {
			f.SetInt(0)
			return nil
		}
		n, err := strconv.ParseInt(val, 10, 64)
		if err != nil {
			return fmt.Errorf("%s: %w", sf.Name, err)
		}
		f.SetInt(n)
		return nil
	default:
		return nil
	}
}

func validateRequired(v reflect.Value) error {
	return walkStruct(v, func(f reflect.Value, sf reflect.StructField) error {
		if sf.Tag.Get("required") != "true" {
			return nil
		}
		if f.Kind() == reflect.String && f.String() == "" {
			envKey := sf.Tag.Get("env")
			if envKey == "" {
				envKey = sf.Name
			}
			return fmt.Errorf("%s is required", envKey)
		}
		return nil
	})
}
