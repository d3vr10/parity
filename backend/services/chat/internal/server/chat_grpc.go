package server

import (
	"context"

	chatv1 "github.com/parity/parity/gen/go/parity/chat/v1"
	"github.com/google/uuid"
	"github.com/parity/parity/services/chat/internal/moderation"
	"github.com/parity/parity/services/chat/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	chatv1.UnimplementedChatServiceServer
	Store      *store.Postgres
	Moderation *moderation.Client
}

func (s *Server) EnsureThreadFromMutualLike(ctx context.Context, req *chatv1.EnsureThreadFromMutualLikeRequest) (*chatv1.EnsureThreadFromMutualLikeResponse, error) {
	if s.Store == nil {
		return nil, status.Error(codes.Unimplemented, "store unavailable")
	}
	callID, err := uuid.Parse(req.GetCallId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid call_id")
	}
	userA, err := uuid.Parse(req.GetUserA())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_a")
	}
	userB, err := uuid.Parse(req.GetUserB())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_b")
	}
	threadID, err := s.Store.EnsureThreadFromMutualLike(ctx, callID, userA, userB, req.GetIdempotencyKey())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &chatv1.EnsureThreadFromMutualLikeResponse{ThreadId: threadID.String()}, nil
}

func (s *Server) ListThreads(ctx context.Context, req *chatv1.ListThreadsRequest) (*chatv1.ListThreadsResponse, error) {
	if s.Store == nil {
		return nil, status.Error(codes.Unimplemented, "store unavailable")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	rows, err := s.Store.ListThreads(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := make([]*chatv1.Thread, 0, len(rows))
	for _, t := range rows {
		partner := t.UserB
		if partner == userID {
			partner = t.UserA
		}
		ok, err := s.pairAllowed(ctx, userID, partner)
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
		if !ok {
			continue
		}
		out = append(out, &chatv1.Thread{
			ThreadId:       t.ID.String(),
			CallId:         t.CallID.String(),
			PartnerUserId:  partner.String(),
			CreatedAt:      timestamppb.New(t.CreatedAt),
		})
	}
	return &chatv1.ListThreadsResponse{Threads: out}, nil
}

func (s *Server) SendMessage(ctx context.Context, req *chatv1.SendMessageRequest) (*chatv1.SendMessageResponse, error) {
	if s.Store == nil {
		return nil, status.Error(codes.Unimplemented, "store unavailable")
	}
	threadID, err := uuid.Parse(req.GetThreadId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid thread_id")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	body := req.GetBody()
	if body == "" {
		return nil, status.Error(codes.InvalidArgument, "body required")
	}
	partner, err := s.Store.ThreadPartner(ctx, threadID, userID)
	if err != nil {
		if err == store.ErrNotFound {
			return nil, status.Error(codes.NotFound, "thread not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	ok, err := s.pairAllowed(ctx, userID, partner)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !ok {
		return nil, status.Error(codes.FailedPrecondition, "conversation not allowed")
	}
	msgID, err := s.Store.SendMessage(ctx, threadID, userID, body, req.GetIdempotencyKey())
	if err != nil {
		if err == store.ErrNotFound {
			return nil, status.Error(codes.NotFound, "thread not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &chatv1.SendMessageResponse{MessageId: msgID.String()}, nil
}

func (s *Server) ListMessages(ctx context.Context, req *chatv1.ListMessagesRequest) (*chatv1.ListMessagesResponse, error) {
	if s.Store == nil {
		return nil, status.Error(codes.Unimplemented, "store unavailable")
	}
	threadID, err := uuid.Parse(req.GetThreadId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid thread_id")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	partner, err := s.Store.ThreadPartner(ctx, threadID, userID)
	if err != nil {
		if err == store.ErrNotFound {
			return nil, status.Error(codes.NotFound, "thread not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	ok, err := s.pairAllowed(ctx, userID, partner)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if !ok {
		return nil, status.Error(codes.FailedPrecondition, "conversation not allowed")
	}
	rows, err := s.Store.ListMessages(ctx, threadID, userID, int(req.GetLimit()))
	if err != nil {
		if err == store.ErrNotFound {
			return nil, status.Error(codes.NotFound, "thread not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := make([]*chatv1.Message, 0, len(rows))
	for _, m := range rows {
		out = append(out, &chatv1.Message{
			Id:             m.ID.String(),
			SenderUserId:   m.SenderUserID.String(),
			Body:           m.Body,
			CreatedAt:      timestamppb.New(m.CreatedAt),
		})
	}
	return &chatv1.ListMessagesResponse{Messages: out}, nil
}
