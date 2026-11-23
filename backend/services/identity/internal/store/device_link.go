package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const deviceLinkTTL = 10 * time.Minute

func randomLinkCode(n int) (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	out := make([]byte, n)
	for i := range b {
		out[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(out), nil
}

func (p *Postgres) CreateDeviceLinkCode(ctx context.Context, userID uuid.UUID) (code string, expiresAt time.Time, err error) {
	_, err = p.pool.Exec(ctx, `DELETE FROM device_link_codes WHERE user_id = $1 AND used_at IS NULL`, userID)
	if err != nil {
		return "", time.Time{}, err
	}
	code, err = randomLinkCode(8)
	if err != nil {
		return "", time.Time{}, err
	}
	hash := sha256.Sum256([]byte(code))
	expiresAt = time.Now().UTC().Add(deviceLinkTTL)
	_, err = p.pool.Exec(ctx, `
		INSERT INTO device_link_codes (id, user_id, code_hash, expires_at)
		VALUES ($1, $2, $3, $4)`,
		uuid.New(), userID, hash[:], expiresAt)
	return code, expiresAt, err
}

func (p *Postgres) RedeemDeviceLinkCode(ctx context.Context, code string) (uuid.UUID, error) {
	hash := sha256.Sum256([]byte(code))
	var userID uuid.UUID
	err := p.pool.QueryRow(ctx, `
		UPDATE device_link_codes SET used_at = now()
		WHERE code_hash = $1 AND used_at IS NULL AND expires_at > now()
		RETURNING user_id`, hash[:]).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrNotFound
	}
	return userID, err
}