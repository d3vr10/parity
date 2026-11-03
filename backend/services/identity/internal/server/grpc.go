package server

import (
	"context"
	"errors"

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
	userID, age, err := s.Verifier.Parse(req.GetAccessToken())
	if err != nil {
		return nil, err
	}
	return &identityv1.ValidateAccessTokenResponse{UserId: userID, AgeVerified: age}, nil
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
