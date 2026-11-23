package store

import (
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type OAuthState struct {
	InviteCode  string
	InviteToken string
	Username    string
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (p *Postgres) FindUserByEmail(ctx context.Context, email string) (uuid.UUID, error) {
	email = NormalizeEmail(email)
	var id uuid.UUID
	err := p.pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, email).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrNotFound
	}
	return id, err
}

func (p *Postgres) FindUserByGoogleSub(ctx context.Context, sub string) (uuid.UUID, error) {
	var id uuid.UUID
	err := p.pool.QueryRow(ctx, `SELECT id FROM users WHERE google_sub = $1`, sub).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrNotFound
	}
	return id, err
}

func (p *Postgres) SetUserEmail(ctx context.Context, userID uuid.UUID, email string) error {
	email = NormalizeEmail(email)
	if email == "" {
		return nil
	}
	_, err := p.pool.Exec(ctx, `UPDATE users SET email = $2 WHERE id = $1 AND email IS NULL`, userID, email)
	return err
}

func (p *Postgres) SetUserGoogleSub(ctx context.Context, userID uuid.UUID, sub string) error {
	if sub == "" {
		return nil
	}
	_, err := p.pool.Exec(ctx, `UPDATE users SET google_sub = $2 WHERE id = $1 AND google_sub IS NULL`, userID, sub)
	return err
}

func (p *Postgres) SaveOAuthState(ctx context.Context, state string, st OAuthState, ttl time.Duration) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO oauth_states (id, state, invite_code, invite_token, username, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		uuid.New(), state, nullIfEmpty(st.InviteCode), nullIfEmpty(st.InviteToken), nullIfEmpty(st.Username), time.Now().Add(ttl))
	return err
}

func (p *Postgres) TakeOAuthState(ctx context.Context, state string) (OAuthState, error) {
	var st OAuthState
	var code, tok, user *string
	err := p.pool.QueryRow(ctx, `
		DELETE FROM oauth_states WHERE state = $1 AND expires_at > now()
		RETURNING invite_code, invite_token, username`, state).Scan(&code, &tok, &user)
	if errors.Is(err, pgx.ErrNoRows) {
		return OAuthState{}, ErrNotFound
	}
	if err != nil {
		return OAuthState{}, err
	}
	st.InviteCode = deref(code)
	st.InviteToken = deref(tok)
	st.Username = deref(user)
	return st, nil
}

func (p *Postgres) CreateEmailLoginToken(ctx context.Context, email, rawToken string, st OAuthState, ttl time.Duration) error {
	email = NormalizeEmail(email)
	hash := sha256.Sum256([]byte(rawToken))
	_, err := p.pool.Exec(ctx, `
		INSERT INTO email_login_tokens (id, email, token_hash, invite_code, invite_token, username, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		uuid.New(), email, hash[:], nullIfEmpty(st.InviteCode), nullIfEmpty(st.InviteToken), nullIfEmpty(st.Username), time.Now().Add(ttl))
	return err
}

func (p *Postgres) RedeemEmailLoginToken(ctx context.Context, rawToken string) (email string, st OAuthState, err error) {
	hash := sha256.Sum256([]byte(rawToken))
	var code, tok, user *string
	err = p.pool.QueryRow(ctx, `
		UPDATE email_login_tokens SET used_at = now()
		WHERE token_hash = $1 AND used_at IS NULL AND expires_at > now()
		RETURNING email, invite_code, invite_token, username`, hash[:]).Scan(&email, &code, &tok, &user)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", OAuthState{}, ErrNotFound
	}
	st.InviteCode = deref(code)
	st.InviteToken = deref(tok)
	st.Username = deref(user)
	return email, st, err
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
