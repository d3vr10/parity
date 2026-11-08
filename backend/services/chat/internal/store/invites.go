package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var ErrInviteUnavailable = errors.New("invite unavailable")

type InvitePreview struct {
	Valid               bool
	InviterDisplayName  *string
}

type InviteRedeemResult struct {
	InviterID uuid.UUID
	ThreadID  uuid.UUID
	ContactID uuid.UUID
}

func inviteTTL() time.Duration {
	d := 7
	if v := os.Getenv("PARITY_INVITE_TTL_DAYS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			d = n
		}
	}
	return time.Duration(d) * 24 * time.Hour
}

func inviteMaxUses() int {
	n := 10
	if v := os.Getenv("PARITY_INVITE_MAX_USES"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			n = parsed
		}
	}
	return n
}

func inviteSignupMonthlyQuota() int {
	n := 5
	if v := os.Getenv("PARITY_INVITE_NEW_USER_MONTHLY_QUOTA"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			n = parsed
		}
	}
	return n
}

func hashInviteToken(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

func newInviteToken() (string, []byte, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", nil, err
	}
	raw := base64.RawURLEncoding.EncodeToString(buf)
	return raw, hashInviteToken(raw), nil
}

func monthKey(t time.Time) string {
	return t.UTC().Format("2006-01")
}

func (p *Postgres) CreateOrResetInvite(ctx context.Context, inviterID uuid.UUID, displayOverride *string) (rawToken string, expiresAt time.Time, err error) {
	expiresAt = p.now().Add(inviteTTL())
	rawToken, tokenHash, err := newInviteToken()
	if err != nil {
		return "", time.Time{}, err
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return "", time.Time{}, err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `
		UPDATE contact_invites SET revoked_at = $2
		WHERE inviter_id = $1 AND revoked_at IS NULL`, inviterID, p.now())
	if err != nil {
		return "", time.Time{}, err
	}
	id := uuid.New()
	_, err = tx.Exec(ctx, `
		INSERT INTO contact_invites (id, token_hash, inviter_id, expires_at, max_uses, uses, display_name_override, created_at)
		VALUES ($1, $2, $3, $4, $5, 0, $6, $7)`,
		id, tokenHash, inviterID, expiresAt, inviteMaxUses(), displayOverride, p.now())
	if err != nil {
		return "", time.Time{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", time.Time{}, err
	}
	incInviteCreated()
	return rawToken, expiresAt, nil
}

func (p *Postgres) loadInviteByToken(ctx context.Context, tx pgx.Tx, rawToken string) (inviteID uuid.UUID, inviterID uuid.UUID, displayOverride *string, err error) {
	hash := hashInviteToken(rawToken)
	var revoked *time.Time
	var expires time.Time
	var uses, maxUses int
	err = tx.QueryRow(ctx, `
		SELECT id, inviter_id, expires_at, uses, max_uses, revoked_at, display_name_override
		FROM contact_invites WHERE token_hash = $1`, hash).Scan(
		&inviteID, &inviterID, &expires, &uses, &maxUses, &revoked, &displayOverride)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, uuid.Nil, nil, ErrInviteUnavailable
	}
	if err != nil {
		return uuid.Nil, uuid.Nil, nil, err
	}
	if revoked != nil || p.now().After(expires) || uses >= maxUses {
		return uuid.Nil, uuid.Nil, nil, ErrInviteUnavailable
	}
	return inviteID, inviterID, displayOverride, nil
}

func (p *Postgres) InviteInviterForActiveToken(ctx context.Context, rawToken string) (uuid.UUID, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback(ctx)
	_, inviterID, _, err := p.loadInviteByToken(ctx, tx, rawToken)
	if err != nil {
		return uuid.Nil, err
	}
	return inviterID, nil
}

func (p *Postgres) PreviewInvite(ctx context.Context, rawToken string) (InvitePreview, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return InvitePreview{}, err
	}
	defer tx.Rollback(ctx)
	_, _, displayOverride, err := p.loadInviteByToken(ctx, tx, rawToken)
	if err != nil {
		incInvitePreviewRejected()
		return InvitePreview{Valid: false}, nil
	}
	incInvitePreviewed()
	out := InvitePreview{Valid: true}
	if displayOverride != nil && *displayOverride != "" {
		out.InviterDisplayName = displayOverride
	}
	return out, nil
}

func (p *Postgres) AuthorizeSignupFromInvite(ctx context.Context, rawToken string, pendingUserID uuid.UUID) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	inviteID, inviterID, _, err := p.loadInviteByToken(ctx, tx, rawToken)
	if err != nil {
		incInviteSignupAuthRejected()
		return ErrInviteUnavailable
	}
	if inviterID == pendingUserID {
		incInviteSignupAuthRejected()
		return ErrInviteUnavailable
	}
	key := monthKey(p.now())
	var count int
	err = tx.QueryRow(ctx, `
		SELECT signup_count FROM invite_signup_quota WHERE inviter_id = $1 AND month_key = $2`,
		inviterID, key).Scan(&count)
	if errors.Is(err, pgx.ErrNoRows) {
		count = 0
	} else if err != nil {
		return err
	}
	if count >= inviteSignupMonthlyQuota() {
		incInviteSignupAuthRejected()
		return ErrInviteUnavailable
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO invite_signup_pending (pending_user_id, invite_id, created_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (pending_user_id) DO UPDATE SET invite_id = EXCLUDED.invite_id, created_at = EXCLUDED.created_at`,
		pendingUserID, inviteID, p.now())
	if err != nil {
		return err
	}
	incInviteSignupAuthorized()
	return tx.Commit(ctx)
}

func (p *Postgres) RedeemInvite(ctx context.Context, rawToken string, redeemerID uuid.UUID) (InviteRedeemResult, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return InviteRedeemResult{}, err
	}
	defer tx.Rollback(ctx)

	inviteID, inviterID, _, err := p.loadInviteByToken(ctx, tx, rawToken)
	if err != nil {
		incInviteRedeemRejected()
		return InviteRedeemResult{}, ErrInviteUnavailable
	}
	if inviterID == redeemerID {
		incInviteRedeemRejected()
		return InviteRedeemResult{}, ErrInviteUnavailable
	}

	userLow, userHigh := canonicalPair(inviterID, redeemerID)
	if _, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(hashtext($1::text), hashtext($2::text))`,
		userLow.String(), userHigh.String()); err != nil {
		return InviteRedeemResult{}, err
	}

	var pendingInviteID *uuid.UUID
	err = tx.QueryRow(ctx, `SELECT invite_id FROM invite_signup_pending WHERE pending_user_id = $1`, redeemerID).Scan(&pendingInviteID)
	if errors.Is(err, pgx.ErrNoRows) {
		pendingInviteID = nil
	} else if err != nil {
		return InviteRedeemResult{}, err
	}
	isSignupRedeem := pendingInviteID != nil && *pendingInviteID == inviteID

	contactID, createdContact, err := p.getOrCreateActiveContactTxWithSource(ctx, tx, userLow, userHigh, "invite_link")
	if err != nil {
		return InviteRedeemResult{}, err
	}
	if createdContact {
		incContactsCreated()
	}

	var threadID uuid.UUID
	err = tx.QueryRow(ctx, `SELECT id FROM chat_threads WHERE contact_id = $1`, contactID).Scan(&threadID)
	if errors.Is(err, pgx.ErrNoRows) {
		threadID = uuid.New()
		_, err = tx.Exec(ctx, `
			INSERT INTO chat_threads (id, call_id, user_a, user_b, contact_id, created_at)
			VALUES ($1, NULL, $2, $3, $4, $5)
			ON CONFLICT (contact_id) WHERE (contact_id IS NOT NULL) DO NOTHING`,
			threadID, userLow, userHigh, contactID, p.now())
		if err != nil {
			return InviteRedeemResult{}, err
		}
		err = tx.QueryRow(ctx, `SELECT id FROM chat_threads WHERE contact_id = $1`, contactID).Scan(&threadID)
	}
	if err != nil {
		return InviteRedeemResult{}, err
	}

	tag, err := tx.Exec(ctx, `
		UPDATE contact_invites SET uses = uses + 1
		WHERE id = $1 AND uses < max_uses AND revoked_at IS NULL AND expires_at > $2`,
		inviteID, p.now())
	if err != nil {
		return InviteRedeemResult{}, err
	}
	if tag.RowsAffected() == 0 {
		incInviteRedeemRejected()
		return InviteRedeemResult{}, ErrInviteUnavailable
	}

	if isSignupRedeem {
		key := monthKey(p.now())
		_, err = tx.Exec(ctx, `
			INSERT INTO invite_signup_quota (inviter_id, month_key, signup_count)
			VALUES ($1, $2, 1)
			ON CONFLICT (inviter_id, month_key) DO UPDATE SET signup_count = invite_signup_quota.signup_count + 1`,
			inviterID, key)
		if err != nil {
			return InviteRedeemResult{}, err
		}
		_, _ = tx.Exec(ctx, `DELETE FROM invite_signup_pending WHERE pending_user_id = $1`, redeemerID)
	}

	if err := tx.Commit(ctx); err != nil {
		return InviteRedeemResult{}, err
	}
	incInviteRedeemed()
	return InviteRedeemResult{
		InviterID: inviterID,
		ThreadID:  threadID,
		ContactID: contactID,
	}, nil
}

func (p *Postgres) getOrCreateActiveContactTxWithSource(ctx context.Context, tx pgx.Tx, userLow, userHigh uuid.UUID, source string) (uuid.UUID, bool, error) {
	var contactID uuid.UUID
	err := tx.QueryRow(ctx, `
		SELECT id FROM contacts
		WHERE user_low = $1 AND user_high = $2 AND status = 'active'`, userLow, userHigh).Scan(&contactID)
	if err == nil {
		return contactID, false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, false, err
	}
	contactID = uuid.New()
	_, err = tx.Exec(ctx, `
		INSERT INTO contacts (id, user_low, user_high, status, source, created_at)
		VALUES ($1, $2, $3, 'active', $4, $5)`,
		contactID, userLow, userHigh, source, p.now())
	if err != nil {
		return uuid.Nil, false, err
	}
	return contactID, true, nil
}
