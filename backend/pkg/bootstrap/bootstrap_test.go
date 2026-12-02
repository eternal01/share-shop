package bootstrap

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadServiceConfigEnvOverrides(t *testing.T) {
	dir := t.TempDir()
	configDir := filepath.Join(dir, "services", "test-service", "configs")
	if err := os.MkdirAll(filepath.Join(configDir, "sql"), 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(configDir, "config.yaml")
	body := []byte(`
app:
  name: test-service
server:
  grpc: {address: "0.0.0.0:9000"}
  http: {address: "0.0.0.0:8000"}
persistence:
  sql_dir: configs/sql
  db: {driver: mysql, dsn: yaml-dsn}
kafka:
  brokers: [yaml:9092]
`)
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("HTTP_ADDR", "127.0.0.1:18000")
	t.Setenv("GRPC_ADDR", "127.0.0.1:19000")
	t.Setenv("DATABASE_DSN", "env-dsn")
	t.Setenv("KAFKA_BROKERS", "kafka-1:9092, kafka-2:9092")

	cfg, err := LoadServiceConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.HTTP.Address != "127.0.0.1:18000" || cfg.Server.GRPC.Address != "127.0.0.1:19000" {
		t.Fatalf("server env overrides not applied: http=%q grpc=%q", cfg.Server.HTTP.Address, cfg.Server.GRPC.Address)
	}
	if cfg.Persistence.DB.DSN != "env-dsn" {
		t.Fatalf("database env override not applied: %q", cfg.Persistence.DB.DSN)
	}
	if want := []string{"kafka-1:9092", "kafka-2:9092"}; !reflect.DeepEqual(cfg.Kafka.Brokers, want) {
		t.Fatalf("kafka brokers=%v, want %v", cfg.Kafka.Brokers, want)
	}
	if want := filepath.Join(configDir, "sql"); cfg.Persistence.SQLDir != want {
		t.Fatalf("sql_dir=%q, want %q", cfg.Persistence.SQLDir, want)
	}
}

func TestLoadServiceConfigPathOverride(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("app: {name: overridden}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SHARE_SHOP_CONFIG", path)

	cfg, err := LoadServiceConfig("does-not-exist.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.App.Name != "overridden" {
		t.Fatalf("app name=%q", cfg.App.Name)
	}
}
