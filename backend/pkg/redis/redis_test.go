package redis

import "testing"

func TestDefaultConfig_Populates(t *testing.T) {
	c := DefaultConfig("localhost:6379")
	if c.Addr != "localhost:6379" {
		t.Errorf("addr=%s", c.Addr)
	}
	if c.PoolSize != 20 {
		t.Errorf("pool=%d", c.PoolSize)
	}
	if c.DialTimeout == 0 || c.ReadTimeout == 0 {
		t.Errorf("timeouts should be set")
	}
}

func TestNewClient_EmptyAddr_ReturnsNil(t *testing.T) {
	c, err := NewClient(Config{Addr: ""})
	if err != nil {
		t.Fatalf("err=%v", err)
	}
	if c != nil {
		t.Fatal("expected nil client when addr empty")
	}
}

func TestNewClient_BuildsClient(t *testing.T) {
	c, err := NewClient(Config{Addr: "127.0.0.1:6379"})
	if err != nil {
		t.Fatal(err)
	}
	if c == nil {
		t.Fatal("expected non-nil client")
	}
	if c.Options().Addr != "127.0.0.1:6379" {
		t.Errorf("addr=%s", c.Options().Addr)
	}
}
