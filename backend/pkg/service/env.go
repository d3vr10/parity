package service

import "os"

// Env reads configuration keys (legacy PARITY_* / VALKEY_* names).
type Env interface {
	Get(key string) string
	Lookup(key string) (string, bool)
}

// OSEnv uses the process environment.
type OSEnv struct{}

func (OSEnv) Get(key string) string {
	v, _ := os.LookupEnv(key)
	return v
}

func (OSEnv) Lookup(key string) (string, bool) {
	return os.LookupEnv(key)
}

// MapEnv is for tests.
type MapEnv map[string]string

func (m MapEnv) Get(key string) string {
	v, ok := m[key]
	if !ok {
		return ""
	}
	return v
}

func (m MapEnv) Lookup(key string) (string, bool) {
	v, ok := m[key]
	return v, ok
}
