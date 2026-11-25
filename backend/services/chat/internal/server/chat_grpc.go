package server

import (
	"context"

	chatv1 "github.com/parity/parity/gen/go/parity/chat/v1"
	"github.com/google/uuid"
	"github.com/parity/parity/services/chat/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type InviterProfiles interface {
	InviterEligible(ctx context.Context, userID string) (bool, error)
}

type Server struct {
	chatv1.UnimplementedChatServiceServer
	Store      *store.Postgres
	Moderation PairModeration
	Profiles   InviterProfiles
	Matching   ContactMatching

	inviteCreateLimiter  *rateLimiter
	invitePreviewLimiter *rateLimiter
	inviteRedeemLimiter  *rateLimiter
}

// PairModeration checks whether two users may interact (blocks).
type PairModeration interface {
	PairAllowed(ctx context.Context, userA, userB string) (bool, error)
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
	threadID, err := s.Store.EnsureThreadFromMutualLike(ctx, callID, userA, userB, req.GetIdempotencyKey(), req.GetSourceLow(), req.GetSourceHigh())
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	s.syncActiveContact(ctx, userA, userB)
	return &chatv1.EnsureThreadFromMutualLikeResponse{ThreadId: threadID.String()}, nil
}

func (s *Server) ListContacts(ctx context.Context, req *chatv1.ListContactsRequest) (*chatv1.ListContactsResponse, error) {
	if s.Store == nil {
		return nil, status.Error(codes.Unimplemented, "store unavailable")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	rows, err := s.Store.ListContacts(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	out := make([]*chatv1.ContactEntry, 0, len(rows))
	for _, c := range rows {
		ok, err := s.pairAllowed(ctx, userID, c.PartnerID)
		if err != nil {
			return nil, status.Error(codes.Internal, "internal")
		}
		if !ok {
			continue
		}
		out = append(out, &chatv1.ContactEntry{
			ContactId:     c.ContactID.String(),
			PartnerUserId: c.PartnerID.String(),
			ThreadId:      c.ThreadID.String(),
			CreatedAt:     timestamppb.New(c.CreatedAt),
		})
	}
	return &chatv1.ListContactsResponse{Contacts: out}, nil
}

func (s *Server) ListThreads(ctx context.Context, req *chatv1.ListThreadsRequest) (*chatv1.ListThreadsResponse, error) {
	if s.Store == nil {
		return nil, status.Error(codes.Unimplemented, "store unavailable")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	rows, err := s.Store.ListThreadsForUser(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	out := make([]*chatv1.Thread, 0, len(rows))
	for _, t := range rows {
		ok, err := s.pairAllowed(ctx, userID, t.PartnerID)
		if err != nil {
			return nil, status.Error(codes.Internal, "internal")
		}
		if !ok {
			continue
		}
		out = append(out, &chatv1.Thread{
			ThreadId:      t.ID.String(),
			CallId:        callIDString(t.CallID),
			PartnerUserId: t.PartnerID.String(),
			CreatedAt:     timestamppb.New(t.CreatedAt),
			State:         stateToProto(t.State),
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
	if err := s.assertCanMessage(ctx, threadID, userID); err != nil {
		return nil, err
	}
	msgID, err := s.Store.SendMessageActive(ctx, threadID, userID, body, req.GetIdempotencyKey())
	if err != nil {
		return nil, mapStoreErr(err)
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
	if err := s.assertCanMessage(ctx, threadID, userID); err != nil {
		return nil, err
	}
	rows, err := s.Store.ListMessagesFiltered(ctx, threadID, userID, int(req.GetLimit()))
	if err != nil {
		return nil, mapStoreErr(err)
	}
	out := make([]*chatv1.Message, 0, len(rows))
	for _, m := range rows {
		out = append(out, messageToProto(m))
	}
	return &chatv1.ListMessagesResponse{Messages: out}, nil
}

func (s *Server) AckThreadReceipts(ctx context.Context, req *chatv1.AckThreadReceiptsRequest) (*chatv1.AckThreadReceiptsResponse, error) {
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
	if err := s.assertCanMessage(ctx, threadID, userID); err != nil {
		return nil, err
	}
	ack, err := s.Store.AckReceipts(ctx, threadID, userID, req.GetDelivered(), req.GetRead())
	if err != nil {
		return nil, mapStoreErr(err)
	}
	return &chatv1.AckThreadReceiptsResponse{
		DeliveredIds: uuidsToStrings(ack.DeliveredIDs),
		ReadIds:      uuidsToStrings(ack.ReadIDs),
	}, nil
}

func (s *Server) UpdateConversationUserState(ctx context.Context, req *chatv1.UpdateConversationUserStateRequest) (*chatv1.UpdateConversationUserStateResponse, error) {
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
	if err := s.assertCanMessage(ctx, threadID, userID); err != nil {
		return nil, err
	}
	patch := store.StatePatch{
		Pinned:       req.Pinned,
		Muted:        req.Muted,
		Archived:     req.Archived,
		Hidden:       req.Hidden,
		ClearHistory: req.GetClearHistory(),
	}
	st, err := s.Store.UpsertConversationState(ctx, threadID, userID, patch)
	if err != nil {
		return nil, mapStoreErr(err)
	}
	return &chatv1.UpdateConversationUserStateResponse{State: stateToProto(st)}, nil
}

func (s *Server) OpenConversation(ctx context.Context, req *chatv1.OpenConversationRequest) (*chatv1.OpenConversationResponse, error) {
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
	if err := s.assertCanMessage(ctx, threadID, userID); err != nil {
		return nil, err
	}
	if err := s.Store.OpenConversation(ctx, threadID, userID); err != nil {
		return nil, mapStoreErr(err)
	}
	return &chatv1.OpenConversationResponse{}, nil
}

func (s *Server) RemoveContact(ctx context.Context, req *chatv1.RemoveContactRequest) (*chatv1.RemoveContactResponse, error) {
	if s.Store == nil {
		return nil, status.Error(codes.Unimplemented, "store unavailable")
	}
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	partnerID, err := uuid.Parse(req.GetPartnerUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid partner_user_id")
	}
	ok, err := s.pairAllowed(ctx, userID, partnerID)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	if !ok {
		return nil, status.Error(codes.NotFound, "not found")
	}
	if err := s.Store.RemoveContact(ctx, userID, partnerID); err != nil {
		return nil, mapStoreErr(err)
	}
	s.syncContactRemoved(ctx, userID, partnerID)
	return &chatv1.RemoveContactResponse{}, nil
}

func (s *Server) AreContacts(ctx context.Context, req *chatv1.AreContactsRequest) (*chatv1.AreContactsResponse, error) {
	if s.Store == nil {
		return nil, status.Error(codes.Unimplemented, "store unavailable")
	}
	userA, err := uuid.Parse(req.GetUserA())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_a")
	}
	userB, err := uuid.Parse(req.GetUserB())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_b")
	}
	ok, err := s.Store.AreContacts(ctx, userA, userB)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	if !ok {
		return &chatv1.AreContactsResponse{Contacts: false}, nil
	}
	allowed, err := s.pairAllowed(ctx, userA, userB)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal")
	}
	return &chatv1.AreContactsResponse{Contacts: allowed}, nil
}

func messageToProto(m store.Message) *chatv1.Message {
	out := &chatv1.Message{
		Id:           m.ID.String(),
		SenderUserId: m.SenderUserID.String(),
		Body:         m.Body,
		CreatedAt:    timestamppb.New(m.CreatedAt),
	}
	if m.DeliveredAt != nil {
		out.DeliveredAt = timestamppb.New(*m.DeliveredAt)
	}
	if m.ReadAt != nil {
		out.ReadAt = timestamppb.New(*m.ReadAt)
	}
	return out
}

func uuidsToStrings(ids []uuid.UUID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.String())
	}
	return out
}

func callIDString(id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return id.String()
}

func stateToProto(st store.ConversationState) *chatv1.ConversationUserState {
	out := &chatv1.ConversationUserState{
		Pinned:   st.Pinned,
		Muted:    st.Muted,
		Archived: st.Archived,
		Hidden:   st.Hidden,
	}
	if st.ClearedAt != nil {
		out.ClearedAt = timestamppb.New(*st.ClearedAt)
	}
	return out
}
