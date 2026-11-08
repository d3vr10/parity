package server

import (
	"context"
	"os"
	"strconv"
	"time"

	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	commonv1 "github.com/parity/parity/gen/go/parity/common/v1"
	presencev1 "github.com/parity/parity/gen/go/parity/presence/v1"
	"github.com/parity/parity/services/calls/internal/lifecycle"
	"github.com/parity/parity/services/calls/internal/signaling"
	"github.com/parity/parity/services/calls/internal/turn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	callsv1.UnimplementedCallsServiceServer

	hub        signaling.HubPort
	Lifecycle  *lifecycle.Service
	Presence   presencev1.PresenceServiceClient
	turnSecret string
	turnURLs   []string
	turnTTL    time.Duration
}

func NewFromEnv() *Server {
	return NewWithLifecycle(nil, signaling.NewHub())
}

func NewWithLifecycle(lc *lifecycle.Service, hub signaling.HubPort) *Server {
	if hub == nil {
		hub = signaling.NewHub()
	}
	secret := os.Getenv("PARITY_TURN_SECRET")
	if secret == "" {
		secret = "parity-dev-secret"
	}
	urls := turn.ParseURLs(os.Getenv("PARITY_TURN_URLS"))
	if len(urls) == 0 {
		urls = []string{"stun:127.0.0.1:3478", "turn:127.0.0.1:3478?transport=udp"}
	}
	ttl := time.Duration(intEnv("PARITY_TURN_TTL_SECONDS", 3600)) * time.Second
	return &Server{
		hub:        hub,
		Lifecycle:  lc,
		turnSecret: secret,
		turnURLs:   urls,
		turnTTL:    ttl,
	}
}

func intEnv(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func (s *Server) Ping(_ context.Context, _ *commonv1.PingRequest) (*commonv1.PingResponse, error) {
	return &commonv1.PingResponse{Service: "calls"}, nil
}

func (s *Server) GetTurnCredentials(_ context.Context, req *callsv1.GetTurnCredentialsRequest) (*callsv1.GetTurnCredentialsResponse, error) {
	if req.GetRoomId() == "" || req.GetPeerId() == "" {
		return nil, status.Error(codes.InvalidArgument, "room_id and peer_id required")
	}
	user, cred, _ := turn.MintCredentials(s.turnSecret, s.turnTTL)
	return &callsv1.GetTurnCredentialsResponse{
		Urls:       s.turnURLs,
		Username:   user,
		Credential: cred,
		TtlSeconds: int64(s.turnTTL.Seconds()),
	}, nil
}
