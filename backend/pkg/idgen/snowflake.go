package idgen

import (
	"sync"
	"time"
)

type Snowflake struct {
	mutex     sync.Mutex
	epoch     int64
	nodeID    int64
	sequence  int64
	lastStamp int64
}

const (
	nodeIDBits     = 10
	sequenceBits   = 12
	maxNodeID      = -1 ^ (-1 << nodeIDBits)
	maxSequence    = -1 ^ (-1 << sequenceBits)
	nodeIDShift    = sequenceBits
	timestampShift = sequenceBits + nodeIDBits
)

func NewSnowflake(nodeID int64) (*Snowflake, error) {
	if nodeID < 0 || nodeID > maxNodeID {
		return nil, ErrInvalidNodeID
	}
	return &Snowflake{
		epoch:     1672531200000,
		nodeID:    nodeID,
		sequence:  0,
		lastStamp: -1,
	}, nil
}

func (s *Snowflake) Generate() int64 {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	now := time.Now().UnixMilli()
	if now == s.lastStamp {
		s.sequence = (s.sequence + 1) & maxSequence
		if s.sequence == 0 {
			now = s.waitNextMillis(now)
		}
	} else {
		s.sequence = 0
	}
	s.lastStamp = now
	id := ((now - s.epoch) << timestampShift) | (s.nodeID << nodeIDShift) | s.sequence
	return id
}

func (s *Snowflake) waitNextMillis(current int64) int64 {
	for current == s.lastStamp {
		current = time.Now().UnixMilli()
	}
	return current
}
