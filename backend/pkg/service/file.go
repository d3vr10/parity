package service

import (
	"fmt"
	"os"
)

func discoverConfigPath(e Env) (path string, explicit bool, err error) {
	for _, key := range []string{"PARITY_CONFIG", "PARITY_CONFIG_FILE"} {
		if v, ok := e.Lookup(key); ok && v != "" {
			if _, statErr := os.Stat(v); statErr != nil {
				return "", true, fmt.Errorf("%s: %w", key, statErr)
			}
			return v, true, nil
		}
	}
	for _, c := range []string{"/etc/parity/config.yaml", "config.yaml"} {
		if st, statErr := os.Stat(c); statErr == nil && !st.IsDir() {
			return c, false, nil
		}
	}
	return "", false, nil
}
