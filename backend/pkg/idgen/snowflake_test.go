package idgen

import (
	"sync"
	"testing"
)

func TestNewSnowflake_ValidNodeID(t *testing.T) {
	cases := []int64{0, 1, 100, maxNodeID}
	for _, n := range cases {
		s, err := NewSnowflake(n)
		if err != nil {
			t.Errorf("node=%d: unexpected err=%v", n, err)
			continue
		}
		if s == nil {
			t.Errorf("node=%d: nil snowflake", n)
		}
	}
}

func TestNewSnowflake_InvalidNodeID(t *testing.T) {
	cases := []int64{-1, maxNodeID + 1, 100000}
	for _, n := range cases {
		s, err := NewSnowflake(n)
		if err == nil {
			t.Errorf("node=%d: expected err, got snowflake=%v", n, s)
		}
		if s != nil {
			t.Errorf("node=%d: expected nil snowflake on error", n)
		}
	}
}

func TestSnowflake_Generate_Monotonic(t *testing.T) {
	s, err := NewSnowflake(7)
	if err != nil {
		t.Fatal(err)
	}
	const N = 1000
	prev := int64(0)
	for i := 0; i < N; i++ {
		id := s.Generate()
		if id <= prev {
			t.Fatalf("non-monotonic at %d: prev=%d id=%d", i, prev, id)
		}
		prev = id
	}
}

func TestSnowflake_Generate_ConcurrentSafe(t *testing.T) {
	s, err := NewSnowflake(1)
	if err != nil {
		t.Fatal(err)
	}
	const Goroutines = 16
	const Each = 200
	var wg sync.WaitGroup
	seen := make(chan int64, Goroutines*Each)
	for g := 0; g < Goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < Each; i++ {
				seen <- s.Generate()
			}
		}()
	}
	wg.Wait()
	close(seen)

	set := make(map[int64]struct{}, Goroutines*Each)
	for id := range seen {
		if _, dup := set[id]; dup {
			t.Fatalf("duplicate id: %d", id)
		}
		set[id] = struct{}{}
	}
	if len(set) != Goroutines*Each {
		t.Fatalf("got %d unique ids, want %d", len(set), Goroutines*Each)
	}
}

func TestSnowflake_NodeIDEncoded(t *testing.T) {
	// 同一个 timestamp 下不同 nodeID 应给出不同 ID。
	// 这里只校验：两个 snowflake 的输出"绝大多数不同"。
	a, _ := NewSnowflake(1)
	b, _ := NewSnowflake(2)
	same := 0
	for i := 0; i < 100; i++ {
		if a.Generate() == b.Generate() {
			same++
		}
	}
	if same > 5 {
		t.Fatalf("nodeID not encoded: same=%d/100", same)
	}
}
