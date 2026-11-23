package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrAvatarLimit   = errors.New("avatar change limit")
	ErrAvatarMissing = errors.New("avatar not found")
)

type PrivacySettings struct {
	ShowAvatar    bool
	ShowLastSeen  bool
	ShowOnline    bool
	Hides         []PrivacyHide
}

type PrivacyHide struct {
	TargetUserID  uuid.UUID
	HideAvatar    bool
	HideLastSeen  bool
	HideOnline    bool
}

type AvatarMeta struct {
	UserID    uuid.UUID
	ObjectKey string
	Version   int64
	ByteSize  int
	SHA256    string
	UpdatedAt time.Time
}

type PrivacyView struct {
	UserID         uuid.UUID
	ShowAvatar     bool
	AvatarVersion  int64
	ShowLastSeen   bool
	ShowOnline     bool
}

func defaultPrivacy() PrivacySettings {
	return PrivacySettings{ShowAvatar: true, ShowLastSeen: true, ShowOnline: true}
}

func (p *Postgres) GetPrivacy(ctx context.Context, userID uuid.UUID) (PrivacySettings, error) {
	s := defaultPrivacy()
	err := p.pool.QueryRow(ctx, `
		SELECT show_avatar, show_last_seen, show_online
		FROM privacy_settings WHERE user_id = $1`, userID).Scan(&s.ShowAvatar, &s.ShowLastSeen, &s.ShowOnline)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return PrivacySettings{}, err
	}
	rows, err := p.pool.Query(ctx, `
		SELECT target_user_id, hide_avatar, hide_last_seen, hide_online
		FROM privacy_hides WHERE owner_user_id = $1`, userID)
	if err != nil {
		return PrivacySettings{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var h PrivacyHide
		if err := rows.Scan(&h.TargetUserID, &h.HideAvatar, &h.HideLastSeen, &h.HideOnline); err != nil {
			return PrivacySettings{}, err
		}
		s.Hides = append(s.Hides, h)
	}
	return s, rows.Err()
}

func (p *Postgres) UpsertPrivacy(ctx context.Context, userID uuid.UUID, s PrivacySettings) (PrivacySettings, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return PrivacySettings{}, err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `
		INSERT INTO privacy_settings (user_id, show_avatar, show_last_seen, show_online, updated_at)
		VALUES ($1,$2,$3,$4,now())
		ON CONFLICT (user_id) DO UPDATE SET
			show_avatar = EXCLUDED.show_avatar,
			show_last_seen = EXCLUDED.show_last_seen,
			show_online = EXCLUDED.show_online,
			updated_at = now()`,
		userID, s.ShowAvatar, s.ShowLastSeen, s.ShowOnline)
	if err != nil {
		return PrivacySettings{}, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM privacy_hides WHERE owner_user_id = $1`, userID); err != nil {
		return PrivacySettings{}, err
	}
	for _, h := range s.Hides {
		if h.TargetUserID == userID || (!h.HideAvatar && !h.HideLastSeen && !h.HideOnline) {
			continue
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO privacy_hides (owner_user_id, target_user_id, hide_avatar, hide_last_seen, hide_online)
			VALUES ($1,$2,$3,$4,$5)`,
			userID, h.TargetUserID, h.HideAvatar, h.HideLastSeen, h.HideOnline); err != nil {
			return PrivacySettings{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return PrivacySettings{}, err
	}
	return p.GetPrivacy(ctx, userID)
}

func (p *Postgres) GetAvatarMeta(ctx context.Context, userID uuid.UUID) (AvatarMeta, error) {
	var m AvatarMeta
	err := p.pool.QueryRow(ctx, `
		SELECT user_id, object_key, version, byte_size, sha256, updated_at
		FROM profile_avatars WHERE user_id = $1`, userID).Scan(
		&m.UserID, &m.ObjectKey, &m.Version, &m.ByteSize, &m.SHA256, &m.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return AvatarMeta{}, ErrAvatarMissing
	}
	return m, err
}

func (p *Postgres) CountAvatarChanges(ctx context.Context, userID uuid.UUID, since time.Time) (int, error) {
	var n int
	err := p.pool.QueryRow(ctx, `
		SELECT count(*) FROM avatar_change_events
		WHERE user_id = $1 AND changed_at >= $2`, userID, since).Scan(&n)
	return n, err
}

func (p *Postgres) RecordAvatar(ctx context.Context, m AvatarMeta) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `
		INSERT INTO profile_avatars (user_id, object_key, version, byte_size, sha256, updated_at)
		VALUES ($1,$2,$3,$4,$5,now())
		ON CONFLICT (user_id) DO UPDATE SET
			object_key = EXCLUDED.object_key,
			version = EXCLUDED.version,
			byte_size = EXCLUDED.byte_size,
			sha256 = EXCLUDED.sha256,
			updated_at = now()`,
		m.UserID, m.ObjectKey, m.Version, m.ByteSize, m.SHA256)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO avatar_change_events (user_id, changed_at) VALUES ($1, now())`, m.UserID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (p *Postgres) DeleteAvatarMeta(ctx context.Context, userID uuid.UUID) (AvatarMeta, error) {
	var m AvatarMeta
	err := p.pool.QueryRow(ctx, `
		DELETE FROM profile_avatars WHERE user_id = $1
		RETURNING user_id, object_key, version, byte_size, sha256, updated_at`, userID).Scan(
		&m.UserID, &m.ObjectKey, &m.Version, &m.ByteSize, &m.SHA256, &m.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return AvatarMeta{}, ErrAvatarMissing
	}
	return m, err
}

func (p *Postgres) EvaluatePrivacy(ctx context.Context, viewer uuid.UUID, targets []uuid.UUID) ([]PrivacyView, error) {
	out := make([]PrivacyView, 0, len(targets))
	viewerSet, err := p.GetPrivacy(ctx, viewer)
	if err != nil {
		return nil, err
	}
	for _, tid := range targets {
		view := PrivacyView{UserID: tid}
		if tid == viewer {
			if meta, err := p.GetAvatarMeta(ctx, tid); err == nil {
				view.ShowAvatar = true
				view.AvatarVersion = meta.Version
			}
			view.ShowLastSeen = true
			view.ShowOnline = true
			out = append(out, view)
			continue
		}
		ts, err := p.GetPrivacy(ctx, tid)
		if err != nil {
			return nil, err
		}
		targetHide := PrivacyHide{}
		for _, h := range ts.Hides {
			if h.TargetUserID == viewer {
				targetHide = h
				break
			}
		}
		view.ShowLastSeen = viewerSet.ShowLastSeen && ts.ShowLastSeen && !targetHide.HideLastSeen
		view.ShowOnline = viewerSet.ShowOnline && ts.ShowOnline && !targetHide.HideOnline
		if ts.ShowAvatar && !targetHide.HideAvatar {
			if meta, err := p.GetAvatarMeta(ctx, tid); err == nil {
				view.ShowAvatar = true
				view.AvatarVersion = meta.Version
			}
		}
		out = append(out, view)
	}
	return out, nil
}
