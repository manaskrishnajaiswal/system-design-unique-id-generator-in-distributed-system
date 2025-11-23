package snowflake

import (
	"errors"
	"sync"
	"time"
)

const (
	timestampBits   = 41
	datacenterBits  = 5
	workerBits      = 5
	sequenceBits    = 12

	maxDatacenterID = -1 ^ (-1 << datacenterBits) // 31
	maxWorkerID     = -1 ^ (-1 << workerBits)     // 31
	maxSequence     = -1 ^ (-1 << sequenceBits)   // 4095

	workerShift     = sequenceBits
	datacenterShift = workerBits + sequenceBits
	timestampShift  = datacenterBits + workerBits + sequenceBits
)

// Twitter epoch (Nov 04 2010)
var epoch int64 = 1288834974657

type Generator struct {
	mu           sync.Mutex
	lastTs       int64
	sequence     int64
	datacenterID int64
	workerID     int64
}

func NewGenerator(dcID, workerID int64) (*Generator, error) {
	if dcID < 0 || dcID > maxDatacenterID {
		return nil, errors.New("datacenter ID out of range")
	}
	if workerID < 0 || workerID > maxWorkerID {
		return nil, errors.New("worker ID out of range")
	}
	return &Generator{
		datacenterID: dcID,
		workerID:     workerID,
		lastTs:       -1,
	}, nil
}

func (g *Generator) NextID() (int64, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := time.Now().UnixMilli()

	if now < g.lastTs {
		now = g.lastTs
	}

	if now == g.lastTs {
		g.sequence = (g.sequence + 1) & maxSequence
		if g.sequence == 0 {
			for now <= g.lastTs {
				now = time.Now().UnixMilli()
			}
		}
	} else {
		g.sequence = 0
	}

	g.lastTs = now

	timestampValue := now - epoch

	// Optional safety check
	if timestampValue >= (1 << timestampBits) {
		return 0, errors.New("timestamp value overflow")
	}

	timestampPart := timestampValue << timestampShift
	dcPart := g.datacenterID << datacenterShift
	workerPart := g.workerID << workerShift
	seqPart := g.sequence

	return timestampPart | dcPart | workerPart | seqPart, nil
}
