package server

import (
	"context"
	"errors"
	"strings"
	"time"

	chatv1 "github.com/parity/parity/gen/go/parity/chat/v1"
	"github.com/google/uuid"
	"github.com/parity/parity/services/chat/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *Server) CreateOrResetInvite(ctx context.Context, req *chatv1.CreateOrResetInviteRequest) (*chatv1.CreateOrResetInviteResponse, error) {
	if s.Store == nil {
		return nil, status.Error(codes.Unimplemented, "store unavailable")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	if s.inviteCreateLimiter != nil && !s.inviteCreateLimiter.allow(userID.String(), 10, time.Minute) {
		return nil, status.Error(codes.ResourceExhausted, "rate limited")
	}
	if s.Profiles != nil {
		ok, err := s.Profiles.InviterEligible(ctx, userID.String())
		if err != nil {
			return nil, status.Errorf(codes.Internal, "inviter check failed")
		}
		if !ok {
			return nil, status.Error(codes.FailedPrecondition, "inviter not eligible")
		}
	}
	var override *string
	if req.DisplayNameOverride != nil {
		v := strings.TrimSpace(req.GetDisplayNameOverride())
		if v != "" {
			override = &v
		}
	}
	raw, expires, err := s.Store.CreateOrResetInvite(ctx, userID, override)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	return &chatv1.CreateOrResetInviteResponse{
		Token:     raw,
		ExpiresAt: timestamppb.New(expires),
	}, nil
}

func (s *Server) PreviewInvite(ctx context.Context, req *chatv1.PreviewInviteRequest) (*chatv1.PreviewInviteResponse, error) {
	if s.Store == nil {
		return nil, status.Error(codes.Unimplemented, "store unavailable")
	}
	token := strings.TrimSpace(req.GetToken())
	if token == "" {
		return neutralPreview(nil), nil
	}
	if s.invitePreviewLimiter != nil && !s.invitePreviewLimiter.allow("preview", 120, time.Minute) {
		return neutralPreview(nil), nil
	}
	prev, err := s.Store.PreviewInvite(ctx, token)
	if err != nil {
		return neutralPreview(nil), nil
	}
	return neutralPreview(prev.InviterDisplayName), nil
}

func neutralPreview(display *string) *chatv1.PreviewInviteResponse {
	out := &chatv1.PreviewInviteResponse{
		Message: "A Parity member invited you to connect.",
	}
	if display != nil && *display != "" {
		out.InviterDisplayName = display
	}
	return out
}

func (s *Server) RedeemInvite(ctx context.Context, req *chatv1.RedeemInviteRequest) (*chatv1.RedeemInviteResponse, error) {
	if s.Store == nil {
		return nil, status.Error(codes.Unimplemented, "store unavailable")
	}
	token := strings.TrimSpace(req.GetToken())
	redeemerID, err := uuid.Parse(req.GetRedeemerUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid redeemer_user_id")
	}
	if token == "" {
		return nil, status.Error(codes.NotFound, "not found")
	}
	if s.inviteRedeemLimiter != nil && !s.inviteRedeemLimiter.allow(redeemerID.String(), 20, time.Minute) {
		return nil, status.Error(codes.NotFound, "not found")
	}
	inviterID, err := s.Store.InviteInviterForActiveToken(ctx, token)
	if err != nil {
		return nil, status.Error(codes.NotFound, "not found")
	}
	if inviterID == redeemerID {
		return nil, status.Error(codes.NotFound, "not found")
	}
	ok, err := s.pairAllowed(ctx, redeemerID, inviterID)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	if !ok {
		return nil, status.Error(codes.NotFound, "not found")
	}
	result, err := s.Store.RedeemInvite(ctx, token, redeemerID)
	if err != nil {
		if errors.Is(err, store.ErrInviteUnavailable) {
			return nil, status.Error(codes.NotFound, "not found")
		}
		return nil, status.Error(codes.Internal, "internal")
	}
	s.syncActiveContact(ctx, inviterID, redeemerID)
	return &chatv1.RedeemInviteResponse{
		InviterUserId: result.InviterID.String(),
		ThreadId:      result.ThreadID.String(),
		ContactId:     result.ContactID.String(),
	}, nil
}

func (s *Server) AuthorizeSignupFromInvite(ctx context.Context, req *chatv1.AuthorizeSignupFromInviteRequest) (*chatv1.AuthorizeSignupFromInviteResponse, error) {
	if s.Store == nil {
		return nil, status.Error(codes.Unimplemented, "store unavailable")
	}
	token := strings.TrimSpace(req.GetToken())
	pendingID, err := uuid.Parse(req.GetPendingUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid pending_user_id")
	}
	if token == "" {
		return nil, status.Error(codes.NotFound, "not found")
	}
	if s.inviteRedeemLimiter != nil && !s.inviteRedeemLimiter.allow("signup:"+pendingID.String(), 5, time.Minute) {
		return nil, status.Error(codes.NotFound, "not found")
	}
	inviterID, err := s.Store.InviteInviterForActiveToken(ctx, token)
	if err != nil {
		return nil, status.Error(codes.NotFound, "not found")
	}
	if inviterID == pendingID {
		return nil, status.Error(codes.NotFound, "not found")
	}
	if err := s.Store.AuthorizeSignupFromInvite(ctx, token, pendingID); err != nil {
		if errors.Is(err, store.ErrInviteUnavailable) {
			return nil, status.Error(codes.NotFound, "not found")
		}
		return nil, status.Error(codes.Internal, "internal")
	}
	return &chatv1.AuthorizeSignupFromInviteResponse{}, nil
}
