package server

import (
	"context"
	"log/slog"
	"strings"

	chatv1 "github.com/parity/parity/gen/go/parity/chat/v1"
	"github.com/parity/parity/services/chat/backfill"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) AdminBackfillContacts(ctx context.Context, _ *chatv1.AdminBackfillContactsRequest) (*chatv1.AdminBackfillContactsResponse, error) {
	if s.Store == nil {
		return nil, status.Error(codes.Unavailable, "store unavailable")
	}
	rep, err := backfill.Run(ctx, s.Store.Pool(), backfill.Options{Log: slog.Default()})
	if err != nil {
		st := codes.Internal
		if strings.Contains(err.Error(), "connect") || strings.Contains(err.Error(), "connection refused") {
			st = codes.Unavailable
		}
		return nil, status.Errorf(st, "backfill: %v", err)
	}
	return &chatv1.AdminBackfillContactsResponse{
		PairsProcessed:  int32(rep.PairsProcessed),
		ContactsCreated: int32(rep.ContactsCreated),
		ThreadsMerged:   int32(rep.ThreadsMerged),
		MessagesMoved:   int32(rep.MessagesMoved),
	}, nil
}
