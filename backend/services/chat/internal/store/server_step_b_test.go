package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	chatv1 "github.com/parity/parity/gen/go/parity/chat/v1"
	"github.com/parity/parity/services/chat/internal/server"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type stubModeration struct {
	allowed bool
	err     error
}

func (s stubModeration) PairAllowed(_ context.Context, _, _ string) (bool, error) {
	if s.err != nil {
		return false, s.err
	}
	return s.allowed, nil
}

func grpcCode(err error) codes.Code {
	if err == nil {
		return codes.OK
	}
	return status.Code(err)
}

func TestGRPCDenialsIndistinguishable(t *testing.T) {
	pg, _ := freshStore(t)
	ctx := context.Background()
	a, b := uuid.New(), uuid.New()
	call1 := uuid.New()
	threadID, err := pg.EnsureThreadFromMutualLike(ctx, call1, a, b, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	srv := &server.Server{Store: pg, Moderation: stubModeration{allowed: true}}

	stranger := uuid.New()
	_, err = srv.ListMessages(ctx, &chatv1.ListMessagesRequest{
		ThreadId: threadID.String(),
		UserId:   stranger.String(),
	})
	if grpcCode(err) != codes.NotFound {
		t.Fatalf("stranger list: %v", err)
	}

	srvBlocked := &server.Server{Store: pg, Moderation: stubModeration{allowed: false}}
	_, err = srvBlocked.ListMessages(ctx, &chatv1.ListMessagesRequest{
		ThreadId: threadID.String(),
		UserId:   a.String(),
	})
	if grpcCode(err) != codes.NotFound {
		t.Fatalf("blocked list: %v", err)
	}

	srvModErr := &server.Server{Store: pg, Moderation: stubModeration{err: errors.New("moderation down")}}
	_, err = srvModErr.ListMessages(ctx, &chatv1.ListMessagesRequest{
		ThreadId: threadID.String(),
		UserId:   a.String(),
	})
	if grpcCode(err) != codes.Internal {
		t.Fatalf("moderation err: %v", err)
	}

	if err := pg.RemoveContact(ctx, a, b); err != nil {
		t.Fatal(err)
	}
	_, err = srv.ListMessages(ctx, &chatv1.ListMessagesRequest{
		ThreadId: threadID.String(),
		UserId:   a.String(),
	})
	if grpcCode(err) != codes.NotFound {
		t.Fatalf("removed contact: %v", err)
	}
}

func TestAreContactsGRPC(t *testing.T) {
	pg, _ := freshStore(t)
	ctx := context.Background()
	a, b := uuid.New(), uuid.New()
	_, err := pg.EnsureThreadFromMutualLike(ctx, uuid.New(), a, b, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	srv := &server.Server{Store: pg, Moderation: stubModeration{allowed: true}}
	resp, err := srv.AreContacts(ctx, &chatv1.AreContactsRequest{UserA: a.String(), UserB: b.String()})
	if err != nil || !resp.GetContacts() {
		t.Fatalf("active contacts=%v err=%v", resp.GetContacts(), err)
	}
	srvBlocked := &server.Server{Store: pg, Moderation: stubModeration{allowed: false}}
	resp, err = srvBlocked.AreContacts(ctx, &chatv1.AreContactsRequest{UserA: a.String(), UserB: b.String()})
	if err != nil || resp.GetContacts() {
		t.Fatalf("blocked contacts=%v err=%v", resp.GetContacts(), err)
	}
}
