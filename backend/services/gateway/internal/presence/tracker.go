package presence

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	presencev1 "github.com/parity/parity/gen/go/parity/presence/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const rpcTimeout = 200 * time.Millisecond

type Tracker struct {
	API  presencev1.PresenceServiceClient
	Log  *slog.Logger
	Beat time.Duration

	mu    sync.Mutex
	conns map[string]int

	drops atomic.Uint64
}

func NewTracker(api presencev1.PresenceServiceClient, log *slog.Logger, beat time.Duration) *Tracker {
	if beat <= 0 {
		beat = 15 * time.Second
	}
	t := &Tracker{
		API:   api,
		Log:   log,
		Beat:  beat,
		conns: make(map[string]int),
	}
	go t.loop()
	return t
}

func (t *Tracker) Drops() uint64 { return t.drops.Load() }

func (t *Tracker) drop() { t.drops.Add(1) }

func (t *Tracker) SocketOpened(userID string) {
	if userID == "" || t.API == nil {
		return
	}
	first := false
	t.mu.Lock()
	t.conns[userID]++
	if t.conns[userID] == 1 {
		first = true
	}
	t.mu.Unlock()
	if first {
		t.fireConnected(userID)
	}
}

func (t *Tracker) SocketClosed(userID string) {
	if userID == "" || t.API == nil {
		return
	}
	last := false
	t.mu.Lock()
	if n, ok := t.conns[userID]; ok {
		n--
		if n <= 0 {
			delete(t.conns, userID)
			last = true
		} else {
			t.conns[userID] = n
		}
	}
	t.mu.Unlock()
	if last {
		t.fireDisconnected(userID)
	}
}

func (t *Tracker) fireConnected(userID string) {
	ctx, cancel := context.WithTimeout(context.Background(), rpcTimeout)
	defer cancel()
	if _, err := t.API.Connected(ctx, &presencev1.ConnectedRequest{UserId: userID}); err != nil {
		t.drop()
		if t.Log != nil {
			t.Log.Debug("presence connected drop", "err", err)
		}
	}
}

func (t *Tracker) fireDisconnected(userID string) {
	ctx, cancel := context.WithTimeout(context.Background(), rpcTimeout)
	defer cancel()
	if _, err := t.API.Disconnected(ctx, &presencev1.DisconnectedRequest{
		UserId: userID,
		At:     timestamppb.Now(),
	}); err != nil {
		t.drop()
		if t.Log != nil {
			t.Log.Debug("presence disconnected drop", "err", err)
		}
	}
}

func (t *Tracker) loop() {
	ticker := time.NewTicker(t.Beat)
	defer ticker.Stop()
	for range ticker.C {
		t.mu.Lock()
		ids := make([]string, 0, len(t.conns))
		for id, n := range t.conns {
			if n > 0 {
				ids = append(ids, id)
			}
		}
		t.mu.Unlock()
		if len(ids) == 0 {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), rpcTimeout)
		_, err := t.API.Heartbeat(ctx, &presencev1.HeartbeatRequest{UserIds: ids})
		cancel()
		if err != nil {
			t.drop()
			if t.Log != nil {
				t.Log.Debug("presence heartbeat drop", "err", err)
			}
		}
	}
}
