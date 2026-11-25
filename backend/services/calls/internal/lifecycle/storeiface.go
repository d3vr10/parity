package lifecycle

import (
	"context"
	"time"

	"github.com/google/uuid"
	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	eventsv1 "github.com/parity/parity/gen/go/parity/events/v1"
	"github.com/parity/parity/services/calls/internal/store"
)

// Store is the persistence surface used by lifecycle (implemented by *store.Postgres).
type Store interface {
	StartCall(ctx context.Context, caller, partner uuid.UUID, proposalID *uuid.UUID, idempotencyKey string, startLevel int, now time.Time) (store.Call, string, error)
	ReportConnected(ctx context.Context, callID, userID uuid.UUID, now time.Time) (store.Call, error)
	EndCall(ctx context.Context, callID, userID uuid.UUID, now time.Time) (store.Call, bool, error)
	EndCallIfActive(ctx context.Context, callID uuid.UUID, now time.Time) (store.Call, bool, error)
	SubmitDecision(ctx context.Context, callID, userID uuid.UUID, decision, idempotencyKey string, now time.Time) (store.Call, bool, error)
	CloseFromInCallPass(ctx context.Context, callID, userID uuid.UUID, now time.Time) (store.Call, error)
	CloseResolvedCall(ctx context.Context, callID uuid.UUID, now time.Time) error
	WriteMutualLikeOutbox(ctx context.Context, callID uuid.UUID, ev *eventsv1.MutualLikeConfirmed) error
	GetCall(ctx context.Context, id uuid.UUID) (store.Call, error)
	HasActiveCall(ctx context.Context, userID uuid.UUID) (bool, error)
	UserIDForPeer(ctx context.Context, callID uuid.UUID, peerID string) (uuid.UUID, error)
	GetMediaState(ctx context.Context, callID uuid.UUID) (store.MediaState, error)
	ParticipantCheck(ctx context.Context, callID, userID uuid.UUID) error
	GetDecision(ctx context.Context, callID, userID uuid.UUID) (string, bool, error)
	SaveResumeToken(ctx context.Context, callID, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) error
	RedeemResumeToken(ctx context.Context, tokenHash []byte, now time.Time) (uuid.UUID, uuid.UUID, string, string, error)
	CloseExpiredLikeWindows(ctx context.Context, now time.Time) (int, error)
	ParticipantPeerIDs(ctx context.Context, callID uuid.UUID) (map[uuid.UUID]string, error)
	GetMediaStateProto(ctx context.Context, callID, viewer uuid.UUID, now time.Time) (*callsv1.ServerMediaState, error)
	ProposeEscalation(ctx context.Context, callID, userID uuid.UUID, k callsv1.EscalationKind, level int32, now time.Time) (uuid.UUID, bool, error)
	RespondEscalation(ctx context.Context, callID, userID uuid.UUID, proposalID uuid.UUID, accept bool, now time.Time) (store.RespondEscalationResult, error)
	GetEscalation(ctx context.Context, id uuid.UUID) (store.EscalationRow, error)
	CancelEscalation(ctx context.Context, callID, userID uuid.UUID, proposalID uuid.UUID, now time.Time) error
	LowerMediaLevel(ctx context.Context, callID, userID uuid.UUID, dir callsv1.LowerDirection, level int32, now time.Time) error
	ExpireStaleEscalations(ctx context.Context, callID uuid.UUID, now time.Time) ([]store.ExpiredEscalationRow, error)
	ClearDecisionsBetweenUsers(ctx context.Context, userA, userB uuid.UUID) error
}
