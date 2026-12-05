package timeout

import (
	"os"
	"time"
)

func GetInitTimeout() time.Duration {
	if v := os.Getenv("INIT_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return 5 * time.Second // default for production
}
