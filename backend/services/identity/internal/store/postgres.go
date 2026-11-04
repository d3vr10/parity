package store

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/parity/parity/services/identity/internal/refresh"
)

var ErrNotFound = errors.New("not found")

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(ctx context.Context, url string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	return &Postgres{pool: pool}, nil
}

func (p *Postgres) Close() { p.pool.Close() }

func (p *Postgres) Ping(ctx context.Context) error {
	return p.pool.Ping(ctx)
}

func (p *Postgres) CreateUser(ctx context.Context, ageVerified bool) (uuid.UUID, error) {
	id := uuid.New()
	_, err := p.pool.Exec(ctx, `INSERT INTO users (id, age_verified) VALUES ($1, $2)`, id, ageVerified)
	return id, err
}

func (p *Postgres) IsAgeVerified(ctx context.Context, userID uuid.UUID) (bool, error) {
	var v bool
	err := p.pool.QueryRow(ctx, `SELECT age_verified FROM users WHERE id = $1`, userID).Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, ErrNotFound
	}
	return v, err
}

func (p *Postgres) ConsumeInvite(ctx context.Context, code string, userID uuid.UUID) error {
	hash := sha256.Sum256([]byte(code))
	tag, err := p.pool.Exec(ctx, `
		UPDATE invite_codes SET consumed_at = now(), consumed_by = $2
		WHERE code_hash = $1 AND consumed_at IS NULL`, hash[:], userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *Postgres) InsertInvite(ctx context.Context, code string) error {
	hash := sha256.Sum256([]byte(code))
	_, err := p.pool.Exec(ctx, `INSERT INTO invite_codes (id, code_hash) VALUES ($1, $2)`, uuid.New(), hash[:])
	return err
}

func (p *Postgres) SavePasskey(ctx context.Context, userID uuid.UUID, credentialID, publicKey, aaguid []byte, signCount uint32, backupEligible bool) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO passkeys (id, user_id, credential_id, public_key, sign_count, aaguid, backup_eligible)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		uuid.New(), userID, credentialID, publicKey, signCount, aaguid, backupEligible)
	return err
}

func (p *Postgres) ListPasskeys(ctx context.Context, userID uuid.UUID) ([]Passkey, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT credential_id, public_key, sign_count, aaguid, backup_eligible FROM passkeys WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Passkey
	for rows.Next() {
		var pk Passkey
		if err := rows.Scan(&pk.CredentialID, &pk.PublicKey, &pk.SignCount, &pk.AAGUID, &pk.BackupEligible); err != nil {
			return nil, err
		}
		out = append(out, pk)
	}
	return out, rows.Err()
}

func (p *Postgres) ListPasskeyDescriptors(ctx context.Context) ([][]byte, error) {
	rows, err := p.pool.Query(ctx, `SELECT credential_id FROM passkeys`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out [][]byte
	for rows.Next() {
		var id []byte
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (p *Postgres) UpdateSignCount(ctx context.Context, credentialID []byte, signCount uint32) error {
	_, err := p.pool.Exec(ctx, `UPDATE passkeys SET sign_count = $2 WHERE credential_id = $1`, credentialID, signCount)
	return err
}

type Passkey struct {
	CredentialID   []byte
	PublicKey      []byte
	SignCount      uint32
	AAGUID         []byte
	BackupEligible bool
}

func (p *Postgres) SaveWebAuthnSession(ctx context.Context, data []byte, ttl time.Duration) (uuid.UUID, error) {
	id := uuid.New()
	_, err := p.pool.Exec(ctx, `
		INSERT INTO webauthn_sessions (id, session_data, expires_at) VALUES ($1, $2, $3)`,
		id, data, time.Now().Add(ttl))
	return id, err
}

func (p *Postgres) LoadWebAuthnSession(ctx context.Context, id uuid.UUID) ([]byte, error) {
	var data []byte
	err := p.pool.QueryRow(ctx, `
		SELECT session_data FROM webauthn_sessions WHERE id = $1 AND expires_at > now()`, id).Scan(&data)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return data, err
}

func (p *Postgres) DeleteWebAuthnSession(ctx context.Context, id uuid.UUID) error {
	_, err := p.pool.Exec(ctx, `DELETE FROM webauthn_sessions WHERE id = $1`, id)
	return err
}

func (p *Postgres) CreateFamily(ctx context.Context, userID uuid.UUID) (uuid.UUID, error) {
	id := uuid.New()
	_, err := p.pool.Exec(ctx, `INSERT INTO refresh_token_families (id, user_id) VALUES ($1, $2)`, id, userID)
	return id, err
}

func (p *Postgres) InsertToken(ctx context.Context, familyID, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) (uuid.UUID, error) {
	id := uuid.New()
	_, err := p.pool.Exec(ctx, `
		INSERT INTO refresh_tokens (id, family_id, user_id, token_hash, expires_at) VALUES ($1, $2, $3, $4, $5)`,
		id, familyID, userID, tokenHash, expiresAt)
	return id, err
}

func (p *Postgres) InviteAvailable(ctx context.Context, code string) (bool, error) {
	hash := sha256.Sum256([]byte(code))
	var one int
	err := p.pool.QueryRow(ctx, `
		SELECT 1 FROM invite_codes WHERE code_hash = $1 AND consumed_at IS NULL`, hash[:]).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (p *Postgres) LookupToken(ctx context.Context, tokenHash []byte) (refresh.TokenRecord, error) {
	var rec refresh.TokenRecord
	var replaced bool
	err := p.pool.QueryRow(ctx, `
		SELECT id, family_id, user_id, expires_at, replaced_by IS NOT NULL
		FROM refresh_tokens WHERE token_hash = $1`, tokenHash).Scan(
		&rec.ID, &rec.FamilyID, &rec.UserID, &rec.ExpiresAt, &replaced)
	rec.Replaced = replaced
	if errors.Is(err, pgx.ErrNoRows) {
		return rec, ErrNotFound
	}
	return rec, err
}

func (p *Postgres) MarkReplaced(ctx context.Context, tokenID, replacementID uuid.UUID) error {
	_, err := p.pool.Exec(ctx, `UPDATE refresh_tokens SET replaced_by = $2 WHERE id = $1`, tokenID, replacementID)
	return err
}

func (p *Postgres) RevokeFamily(ctx context.Context, familyID uuid.UUID) error {
	_, err := p.pool.Exec(ctx, `UPDATE refresh_token_families SET revoked_at = now() WHERE id = $1`, familyID)
	return err
}

func (p *Postgres) IsFamilyRevoked(ctx context.Context, familyID uuid.UUID) (bool, error) {
	var ts *time.Time
	err := p.pool.QueryRow(ctx, `SELECT revoked_at FROM refresh_token_families WHERE id = $1`, familyID).Scan(&ts)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, ErrNotFound
	}
	return ts != nil, err
}

func (p *Postgres) CreateWSTicket(ctx context.Context, userID uuid.UUID, raw string, ttl time.Duration) error {
	hash := sha256.Sum256([]byte(raw))
	_, err := p.pool.Exec(ctx, `
		INSERT INTO ws_tickets (id, ticket_hash, user_id, expires_at) VALUES ($1, $2, $3, $4)`,
		uuid.New(), hash[:], userID, time.Now().Add(ttl))
	return err
}

func (p *Postgres) RedeemWSTicket(ctx context.Context, raw string) (uuid.UUID, error) {
	hash := sha256.Sum256([]byte(raw))
	var userID uuid.UUID
	err := p.pool.QueryRow(ctx, `
		UPDATE ws_tickets SET used_at = now()
		WHERE ticket_hash = $1 AND used_at IS NULL AND expires_at > now()
		RETURNING user_id`, hash[:]).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrNotFound
	}
	return userID, err
}

var _ refresh.Store = (*Postgres)(nil)
