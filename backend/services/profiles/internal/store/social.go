package store

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/parity/parity/services/profiles/internal/username"
)

const (
	ReservationTTL   = 10 * time.Minute
	UsernameCooldown = 30 * 24 * time.Hour
)

var (
	ErrUsernameTaken     = errors.New("username taken")
	ErrUsernameInvalid   = errors.New("username invalid")
	ErrUsernameReserved  = errors.New("username reserved")
	ErrUsernameCooldown  = errors.New("username cooldown")
	ErrTooManyTargets    = errors.New("too many targets")
)

type SocialPatch struct {
	Username    *string
	DisplayName *string
	Bio         *string
}

func (p *Postgres) ReserveUsername(ctx context.Context, userID uuid.UUID, raw string) error {
	name, err := username.Normalize(raw)
	if err != nil {
		switch {
		case errors.Is(err, username.ErrReserved):
			return ErrUsernameReserved
		default:
			return ErrUsernameInvalid
		}
	}
	_, _ = p.pool.Exec(ctx, `DELETE FROM username_reservations WHERE expires_at < now()`)
	var taken bool
	if err := p.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM profiles WHERE username = $1)`, name).Scan(&taken); err != nil {
		return err
	}
	if taken {
		incUsernameConflicts()
		return ErrUsernameTaken
	}
	var holder uuid.UUID
	err = p.pool.QueryRow(ctx, `
		SELECT user_id FROM username_reservations
		WHERE username = $1 AND expires_at > now()`, name).Scan(&holder)
	if err == nil && holder != userID {
		incUsernameConflicts()
		return ErrUsernameTaken
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	expires := p.now().Add(ReservationTTL)
	_, err = p.pool.Exec(ctx, `
		INSERT INTO username_reservations (username, user_id, expires_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (username) DO UPDATE SET user_id = EXCLUDED.user_id, expires_at = EXCLUDED.expires_at`,
		name, userID, expires)
	return err
}

// SocialDisplayLabel is the name shown to contacts: custom display name, else username.
func SocialDisplayLabel(prof Profile) string {
	if prof.DisplayName != nil {
		if dn := strings.TrimSpace(*prof.DisplayName); dn != "" {
			return dn
		}
	}
	if prof.Username != nil {
		if u := strings.TrimSpace(*prof.Username); u != "" {
			return u
		}
	}
	return "Someone"
}

func (p *Postgres) ConfirmUsername(ctx context.Context, userID uuid.UUID, raw string) error {
	name, err := username.Normalize(raw)
	if err != nil {
		return ErrUsernameInvalid
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var resUser uuid.UUID
	var exp time.Time
	err = tx.QueryRow(ctx, `
		SELECT user_id, expires_at FROM username_reservations WHERE username = $1 FOR UPDATE`, name).Scan(&resUser, &exp)
	if errors.Is(err, pgx.ErrNoRows) {
		var existing *string
		_ = tx.QueryRow(ctx, `SELECT username FROM profiles WHERE user_id = $1`, userID).Scan(&existing)
		if existing != nil && *existing == name {
			return tx.Commit(ctx)
		}
		return ErrUsernameTaken
	}
	if err != nil {
		return err
	}
	if resUser != userID || exp.Before(p.now()) {
		incUsernameConflicts()
		return ErrUsernameTaken
	}
	var cur *string
	if err := tx.QueryRow(ctx, `SELECT username FROM profiles WHERE user_id = $1`, userID).Scan(&cur); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if cur != nil && *cur == name {
		_, _ = tx.Exec(ctx, `DELETE FROM username_reservations WHERE username = $1`, name)
		return tx.Commit(ctx)
	}
	if cur != nil && *cur != "" {
		return ErrUsernameTaken
	}
	tag, err := tx.Exec(ctx, `
		UPDATE profiles SET username = $2, username_changed_at = $3, updated_at = $3
		WHERE user_id = $1 AND username IS NULL`, userID, name, p.now())
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		_, _ = tx.Exec(ctx, `
			UPDATE profiles SET display_name = $2
			WHERE user_id = $1 AND (display_name IS NULL OR trim(display_name) = '')`,
			userID, name)
	}
	if tag.RowsAffected() == 0 {
		_, err = tx.Exec(ctx, `
			INSERT INTO profiles (user_id, want_preset, offer_preset, coarse_area, relaxation_enabled, username, display_name, username_changed_at, updated_at)
			VALUES ($1, 1, 1, 'default', true, $2, $2, $3, $3)`, userID, name, p.now())
		if err != nil {
			if strings.Contains(err.Error(), "profiles_username_uidx") {
				incUsernameConflicts()
				return ErrUsernameTaken
			}
			return err
		}
	}
	_, _ = tx.Exec(ctx, `DELETE FROM username_reservations WHERE username = $1`, name)
	return tx.Commit(ctx)
}

func (p *Postgres) CheckUsernameAvailable(ctx context.Context, raw string) error {
	name, err := username.Normalize(raw)
	if err != nil {
		switch {
		case errors.Is(err, username.ErrReserved):
			return ErrUsernameReserved
		default:
			return ErrUsernameInvalid
		}
	}
	var taken bool
	if err := p.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM profiles WHERE username = $1)`, name).Scan(&taken); err != nil {
		return err
	}
	if taken {
		return ErrUsernameTaken
	}
	var reserved bool
	if err := p.pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM username_reservations
			WHERE username = $1 AND expires_at > now()
		)`, name).Scan(&reserved); err != nil {
		return err
	}
	if reserved {
		return ErrUsernameTaken
	}
	return nil
}

func (p *Postgres) UpdateSocial(ctx context.Context, userID uuid.UUID, patch SocialPatch) (Profile, error) {
	prof, err := p.GetProfileRow(ctx, userID)
	if errors.Is(err, ErrNotFound) {
		prof = Profile{UserID: userID, CoarseArea: "default", RelaxationEnabled: true}
		if err := p.UpsertProfile(ctx, prof); err != nil {
			return Profile{}, err
		}
		prof, err = p.GetProfileRow(ctx, userID)
	}
	if err != nil {
		return Profile{}, err
	}
	if patch.Username != nil {
		name, nerr := username.Normalize(*patch.Username)
		if nerr != nil {
			return Profile{}, ErrUsernameInvalid
		}
		if prof.Username != nil && *prof.Username == name {
			// no-op
		} else {
			if prof.Username != nil && prof.UsernameChangedAt != nil {
				if p.now().Before(prof.UsernameChangedAt.Add(UsernameCooldown)) {
					return Profile{}, ErrUsernameCooldown
				}
			}
			if err := p.CheckUsernameAvailable(ctx, name); err != nil {
				return Profile{}, err
			}
			tag, err := p.pool.Exec(ctx, `
				UPDATE profiles SET username = $2, username_changed_at = $3, updated_at = $3
				WHERE user_id = $1`, userID, name, p.now())
			if err != nil {
				if strings.Contains(err.Error(), "profiles_username_uidx") {
					incUsernameConflicts()
					return Profile{}, ErrUsernameTaken
				}
				return Profile{}, err
			}
			if tag.RowsAffected() == 0 {
				return Profile{}, ErrNotFound
			}
			_, _ = p.pool.Exec(ctx, `
				UPDATE profiles SET display_name = $2
				WHERE user_id = $1 AND (display_name IS NULL OR trim(display_name) = '')`,
				userID, name)
		}
	}
	if patch.DisplayName != nil {
		dn := strings.TrimSpace(*patch.DisplayName)
		if dn != "" && (utf8.RuneCountInString(dn) < 1 || utf8.RuneCountInString(dn) > 30) {
			return Profile{}, ErrUsernameInvalid
		}
		var v *string
		if dn != "" {
			v = &dn
		}
		if _, err := p.pool.Exec(ctx, `UPDATE profiles SET display_name = $2, updated_at = now() WHERE user_id = $1`, userID, v); err != nil {
			return Profile{}, err
		}
	}
	if patch.Bio != nil {
		bio := strings.TrimSpace(*patch.Bio)
		if utf8.RuneCountInString(bio) > 160 {
			return Profile{}, ErrUsernameInvalid
		}
		var v *string
		if bio != "" {
			v = &bio
		}
		if _, err := p.pool.Exec(ctx, `UPDATE profiles SET bio = $2, updated_at = now() WHERE user_id = $1`, userID, v); err != nil {
			return Profile{}, err
		}
	}
	return p.GetProfileRow(ctx, userID)
}

func (p *Postgres) BatchLabels(ctx context.Context, viewer uuid.UUID, targets []uuid.UUID, contactsOnly bool, canSee func(viewer, target uuid.UUID) (bool, error)) ([]DisplayLabel, error) {
	if len(targets) > 50 {
		return nil, ErrTooManyTargets
	}
	out := make([]DisplayLabel, 0, len(targets))
	for _, tid := range targets {
		label := "Someone"
		visible := tid == viewer || contactsOnly
		if !visible {
			ok, err := canSee(viewer, tid)
			if err != nil {
				return nil, err
			}
			visible = ok
		}
		if visible {
			prof, err := p.GetProfileRow(ctx, tid)
			if err == nil {
				label = SocialDisplayLabel(prof)
			}
		}
		out = append(out, DisplayLabel{UserID: tid, Label: label})
	}
	return out, nil
}

type DisplayLabel struct {
	UserID uuid.UUID
	Label  string
}
