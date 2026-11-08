package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/parity/parity/services/calls/internal/domain"
)

// MediaState is canonical (user_a / user_b).
type MediaState struct {
	ASend, ARecv, BSend, BRecv int
	Version                   int
}

func (p *Postgres) EnsureMediaState(ctx context.Context, callID uuid.UUID, defaultLevel int) error {
	defaultLevel = clampMediaLevel(defaultLevel)
	_, err := p.pool.Exec(ctx, `
		INSERT INTO call_media_state (call_id, a_send, a_recv, b_send, b_recv, version)
		VALUES ($1, $2, $2, $2, $2, 0)
		ON CONFLICT (call_id) DO NOTHING`, callID, defaultLevel)
	return err
}

func (p *Postgres) GetMediaState(ctx context.Context, callID uuid.UUID) (MediaState, error) {
	var m MediaState
	err := p.pool.QueryRow(ctx, `
		SELECT a_send, a_recv, b_send, b_recv, version FROM call_media_state WHERE call_id = $1`,
		callID).Scan(&m.ASend, &m.ARecv, &m.BSend, &m.BRecv, &m.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return MediaState{}, ErrNotFound
	}
	return m, err
}

func effectiveSendTo(fromSend, toRecv int) int {
	if fromSend < toRecv {
		return fromSend
	}
	return toRecv
}

// ApplyEscalationAccept updates levels for accepted proposal (locked row).
func ApplyEscalationAccept(ctx context.Context, tx pgx.Tx, c Call, proposer uuid.UUID, kind string, level int) error {
	var m MediaState
	err := tx.QueryRow(ctx, `
		SELECT a_send, a_recv, b_send, b_recv, version FROM call_media_state WHERE call_id = $1 FOR UPDATE`,
		c.ID).Scan(&m.ASend, &m.ARecv, &m.BSend, &m.BRecv, &m.Version)
	if err != nil {
		return err
	}
	aSend, aRecv, bSend, bRecv := m.ASend, m.ARecv, m.BSend, m.BRecv
	switch kind {
	case domain.EscalationKindOffer:
		if proposer == c.UserA {
			aSend = level
			bRecv = level
		} else {
			bSend = level
			aRecv = level
		}
	case domain.EscalationKindRequest:
		if proposer == c.UserA {
			aRecv = level
			bSend = level
		} else {
			bRecv = level
			aSend = level
		}
	case domain.EscalationKindBoth:
		aSend, aRecv, bSend, bRecv = level, level, level, level
	}
	_, err = tx.Exec(ctx, `
		UPDATE call_media_state
		SET a_send = $2, a_recv = $3, b_send = $4, b_recv = $5, version = version + 1, updated_at = now()
		WHERE call_id = $1`,
		c.ID, aSend, aRecv, bSend, bRecv)
	return err
}

// ApplyLower lowers one user's send or recv if current value is above level.
func ApplyLower(ctx context.Context, tx pgx.Tx, c Call, user uuid.UUID, send bool, level int) error {
	var m MediaState
	err := tx.QueryRow(ctx, `
		SELECT a_send, a_recv, b_send, b_recv, version FROM call_media_state WHERE call_id = $1 FOR UPDATE`,
		c.ID).Scan(&m.ASend, &m.ARecv, &m.BSend, &m.BRecv, &m.Version)
	if err != nil {
		return err
	}
	aSend, aRecv, bSend, bRecv := m.ASend, m.ARecv, m.BSend, m.BRecv
	if user == c.UserA {
		if send {
			if aSend > level {
				aSend = level
			}
		} else {
			if aRecv > level {
				aRecv = level
			}
		}
	} else {
		if send {
			if bSend > level {
				bSend = level
			}
		} else {
			if bRecv > level {
				bRecv = level
			}
		}
	}
	_, err = tx.Exec(ctx, `
		UPDATE call_media_state
		SET a_send = $2, a_recv = $3, b_send = $4, b_recv = $5, version = version + 1, updated_at = now()
		WHERE call_id = $1`,
		c.ID, aSend, aRecv, bSend, bRecv)
	return err
}

// ProposeValid checks business rules before insert.
func ProposeValid(m MediaState, c Call, proposer uuid.UUID, kind string, level int) bool {
	if level != domain.MediaLevelVoice && level != domain.MediaLevelFull {
		return false
	}
	isA := proposer == c.UserA
	aSend, aRecv, bSend, bRecv := m.ASend, m.ARecv, m.BSend, m.BRecv
	switch kind {
	case domain.EscalationKindOffer:
		if isA {
			return aSend < level
		}
		return bSend < level
	case domain.EscalationKindRequest:
		var pSend, selfRecv int
		if isA {
			pSend, selfRecv = bSend, aRecv
		} else {
			pSend, selfRecv = aSend, bRecv
		}
		effPartnerSendTowardUs := effectiveSendTo(pSend, selfRecv)
		return selfRecv < level && level > effPartnerSendTowardUs
	case domain.EscalationKindBoth:
		return level > aSend || level > bSend || level > aRecv || level > bRecv
	default:
		return false
	}
}

// ParticipantPeerIDs returns user_id -> peer_id for the call.
func (p *Postgres) ParticipantPeerIDs(ctx context.Context, callID uuid.UUID) (map[uuid.UUID]string, error) {
	rows, err := p.pool.Query(ctx, `SELECT user_id, peer_id FROM call_participants WHERE call_id = $1`, callID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[uuid.UUID]string)
	for rows.Next() {
		var uid uuid.UUID
		var peer string
		if err := rows.Scan(&uid, &peer); err != nil {
			return nil, err
		}
		out[uid] = peer
	}
	return out, rows.Err()
}
