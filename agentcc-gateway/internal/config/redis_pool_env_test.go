package config

import (
	"os"
	"path/filepath"
	"testing"
)

// The compose file and the Helm chart turn Redis on with the address alone.
func TestRedisPoolSizeDefaultsWhenTheEnvironmentTurnsRedisOn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("server:\n  port: 8080\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		address, size string
		want          int
	}{
		{"127.0.0.1:6379", "", DefaultRedisPoolSize()},
		{"127.0.0.1:6379", "20", 20},
		{"", "", 0},
	} {
		t.Setenv("AGENTCC_REDIS_ADDRESS", tc.address)
		t.Setenv("AGENTCC_REDIS_POOL_SIZE", tc.size)
		cfg, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Redis.PoolSize != tc.want {
			t.Errorf("address %q, size %q: pool of %d, want %d", tc.address, tc.size, cfg.Redis.PoolSize, tc.want)
		}
	}
}
