package config

import "testing"

func setBaseEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/tuitio?sslmode=disable")
	t.Setenv("SOROBAN_RPC_URL", "https://soroban-testnet.stellar.org")
	t.Setenv("REGISTRY_CONTRACT", "CREG")
	t.Setenv("ESCROW_CONTRACT", "CESC")
}

func TestLoadRateLimitDefaults(t *testing.T) {
	setBaseEnv(t)
	t.Setenv("RATE_LIMIT_PER_MINUTE", "")
	t.Setenv("RATE_LIMIT_BURST", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.RateLimitPerMinute != 300 || cfg.RateLimitBurst != 60 {
		t.Errorf("rate limit defaults = %d/%d, want 300/60", cfg.RateLimitPerMinute, cfg.RateLimitBurst)
	}
}

func TestLoadRateLimitCanDisable(t *testing.T) {
	setBaseEnv(t)
	t.Setenv("RATE_LIMIT_PER_MINUTE", "0")
	t.Setenv("RATE_LIMIT_BURST", "0")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.RateLimitPerMinute != 0 || cfg.RateLimitBurst != 0 {
		t.Errorf("disabled rate limit = %d/%d, want 0/0", cfg.RateLimitPerMinute, cfg.RateLimitBurst)
	}
}

func TestLoadRateLimitValidation(t *testing.T) {
	setBaseEnv(t)
	t.Setenv("RATE_LIMIT_PER_MINUTE", "-1")
	if _, err := Load(); err == nil {
		t.Error("negative RATE_LIMIT_PER_MINUTE should fail")
	}

	setBaseEnv(t)
	t.Setenv("RATE_LIMIT_PER_MINUTE", "60")
	t.Setenv("RATE_LIMIT_BURST", "0")
	if _, err := Load(); err == nil {
		t.Error("zero RATE_LIMIT_BURST with limiting enabled should fail")
	}

	setBaseEnv(t)
	t.Setenv("RATE_LIMIT_PER_MINUTE", "60")
	t.Setenv("RATE_LIMIT_BURST", "nope")
	if _, err := Load(); err == nil {
		t.Error("non-integer RATE_LIMIT_BURST should fail")
	}
}
