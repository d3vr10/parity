package server

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"

	commonv1 "github.com/parity/parity/gen/go/parity/common/v1"
	identityv1 "github.com/parity/parity/gen/go/parity/identity/v1"
	"github.com/google/uuid"
	"github.com/parity/parity/pkg/usertoken"
	"github.com/parity/parity/services/identity/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GRPC struct {
	identityv1.UnimplementedIdentityServiceServer
	Store    *store.Postgres
	Verifier *usertoken.Verifier
}

func (s *GRPC) Ping(_ context.Context, _ *commonv1.PingRequest) (*commonv1.PingResponse, error) {
	return &commonv1.PingResponse{Service: "identity"}, nil
}

func (s *GRPC) IsAgeVerified(ctx context.Context, req *identityv1.IsAgeVerifiedRequest) (*identityv1.IsAgeVerifiedResponse, error) {
	uid, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return &identityv1.IsAgeVerifiedResponse{Verified: false}, nil
	}
	ok, err := s.Store.IsAgeVerified(ctx, uid)
	if errors.Is(err, store.ErrNotFound) {
		return &identityv1.IsAgeVerifiedResponse{Verified: false}, nil
	}
	if err != nil {
		return nil, err
	}
	return &identityv1.IsAgeVerifiedResponse{Verified: ok}, nil
}

func (s *GRPC) ValidateAccessToken(_ context.Context, req *identityv1.ValidateAccessTokenRequest) (*identityv1.ValidateAccessTokenResponse, error) {
	claims, err := s.Verifier.ParseClaims(req.GetAccessToken())
	if err != nil {
		return nil, err
	}
	if claims.Scope != "" {
		return nil, status.Error(codes.Unauthenticated, "limited token")
	}
	return &identityv1.ValidateAccessTokenResponse{UserId: claims.Subject, AgeVerified: claims.AgeVerified}, nil
}

func (s *GRPC) RedeemWSTicket(ctx context.Context, req *identityv1.RedeemWSTicketRequest) (*identityv1.RedeemWSTicketResponse, error) {
	uid, err := s.Store.RedeemWSTicket(ctx, req.GetTicket())
	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "ticket invalid")
	}
	if err != nil {
		return nil, err
	}
	return &identityv1.RedeemWSTicketResponse{UserId: uid.String()}, nil
}

func (s *GRPC) AdminCreateInvite(ctx context.Context, req *identityv1.AdminCreateInviteRequest) (*identityv1.AdminCreateInviteResponse, error) {
	if s.Store == nil {
		return nil, status.Error(codes.Unavailable, "store unavailable")
	}
	code := req.GetCode()
	if code == "" {
		code = randomInviteCode(10)
	}
	if err := s.Store.InsertInvite(ctx, code); err != nil {
		code := codes.Internal
		if strings.Contains(err.Error(), "connect") || strings.Contains(err.Error(), "connection refused") {
			code = codes.Unavailable
		}
		return nil, status.Errorf(code, "create invite: %v", err)
	}
	return &identityv1.AdminCreateInviteResponse{Code: code}, nil
}

func randomInviteCode(n int) string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	out := make([]byte, n)
	for i := range b {
		out[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(out)
}
