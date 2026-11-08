package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/parity/parity/pkg/matchprefs"
)

type UserPreferences struct {
	UserID              uuid.UUID
	CatalogVersion      int32
	PrimaryIntent       string
	SecondaryIntents    []string
	Topics              []string
	MatchWith           string
	Gender              string
	IntentChangedAt     *time.Time
	MatchWithChangedAt  *time.Time
	NeedsOnboarding     bool
	UpdatedAt           time.Time
}

var (
	ErrInvalidIntent     = errors.New("invalid intent")
	ErrInvalidTopic      = errors.New("invalid topic")
	ErrInvalidMatchWith  = errors.New("invalid match_with")
	ErrInvalidGender     = errors.New("invalid gender")
	ErrIntentLocked      = errors.New("intent change locked")
	ErrMatchWithLocked   = errors.New("match_with change locked")
	ErrBlockedInQueue    = errors.New("cannot change while in queue")
	ErrBlockedInCall     = errors.New("cannot change while in call")
)

func (p *Postgres) GetPreferences(ctx context.Context, userID uuid.UUID) (UserPreferences, error) {
	var row UserPreferences
	var sec, topics []string
	var intentAt, matchAt *time.Time
	err := p.pool.QueryRow(ctx, `
		SELECT user_id, catalog_version, primary_intent, secondary_intents, topics,
			match_with, gender, intent_changed_at, match_with_changed_at, needs_onboarding, updated_at
		FROM user_preferences WHERE user_id = $1`, userID,
	).Scan(
		&row.UserID, &row.CatalogVersion, &row.PrimaryIntent, &sec, &topics,
		&row.MatchWith, &row.Gender, &intentAt, &matchAt, &row.NeedsOnboarding, &row.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		_, insErr := p.pool.Exec(ctx, `
			INSERT INTO user_preferences (user_id, catalog_version, primary_intent, needs_onboarding, updated_at)
			VALUES ($1, $2, $3, false, now())
			ON CONFLICT (user_id) DO NOTHING`,
			userID, matchprefs.CatalogVersion, matchprefs.IntentChitchat,
		)
		if insErr != nil {
			return UserPreferences{}, insErr
		}
		err = p.pool.QueryRow(ctx, `
			SELECT user_id, catalog_version, primary_intent, secondary_intents, topics,
				match_with, gender, intent_changed_at, match_with_changed_at, needs_onboarding, updated_at
			FROM user_preferences WHERE user_id = $1`, userID,
		).Scan(
			&row.UserID, &row.CatalogVersion, &row.PrimaryIntent, &sec, &topics,
			&row.MatchWith, &row.Gender, &intentAt, &matchAt, &row.NeedsOnboarding, &row.UpdatedAt,
		)
		if err != nil {
			return UserPreferences{}, err
		}
	} else if err != nil {
		return UserPreferences{}, err
	}
	row.SecondaryIntents = sec
	row.Topics = topics
	row.IntentChangedAt = intentAt
	row.MatchWithChangedAt = matchAt
	return row, nil
}

// UpdatePreferences validates and upserts. lockCheck returns whether user is in queue or active call (blocking intent/match_with).
func (p *Postgres) UpdatePreferences(ctx context.Context, userID uuid.UUID, in UserPreferences, inQueue, inCall bool, now time.Time) (UserPreferences, error) {
	if err := validatePrefPayload(in); err != nil {
		return UserPreferences{}, err
	}
	prev, err := p.GetPreferences(ctx, userID)
	if err != nil {
		return UserPreferences{}, err
	}

	sec := matchprefs.NormalizeStringSlice(in.SecondaryIntents)
	topics := matchprefs.NormalizeStringSlice(in.Topics)
	if len(sec) > 2 {
		return UserPreferences{}, errors.New("too many secondary intents")
	}
	if len(topics) > 8 {
		return UserPreferences{}, errors.New("too many topics")
	}
	for _, s := range sec {
		if s == in.PrimaryIntent {
			return UserPreferences{}, errors.New("secondary repeats primary")
		}
	}

	intentChange := prefersChanged(prev.PrimaryIntent, in.PrimaryIntent, prev.SecondaryIntents, sec)
	matchWithChange := prev.MatchWith != in.MatchWith
	if inQueue && (intentChange || matchWithChange) {
		return UserPreferences{}, ErrBlockedInQueue
	}
	if inCall && (intentChange || matchWithChange) {
		return UserPreferences{}, ErrBlockedInCall
	}
	if intentChange && prev.IntentChangedAt != nil && now.Sub(*prev.IntentChangedAt) < 24*time.Hour {
		return UserPreferences{}, ErrIntentLocked
	}
	if matchWithChange && prev.MatchWithChangedAt != nil && now.Sub(*prev.MatchWithChangedAt) < 24*time.Hour {
		return UserPreferences{}, ErrMatchWithLocked
	}

	intentAt := prev.IntentChangedAt
	matchAt := prev.MatchWithChangedAt
	if intentChange {
		t := now
		intentAt = &t
	}
	if matchWithChange {
		t := now
		matchAt = &t
	}

	needs := in.NeedsOnboarding
	// Clear onboarding once primary intent is valid non-default or user filled something meaningful
	if in.PrimaryIntent != "" && in.PrimaryIntent != matchprefs.IntentChitchat {
		needs = false
	}
	if len(sec) > 0 || len(topics) > 0 {
		needs = false
	}

	_, err = p.pool.Exec(ctx, `
		UPDATE user_preferences SET
			catalog_version = $2,
			primary_intent = $3,
			secondary_intents = $4,
			topics = $5,
			match_with = $6,
			gender = $7,
			intent_changed_at = $8,
			match_with_changed_at = $9,
			needs_onboarding = $10,
			updated_at = $11
		WHERE user_id = $1`,
		userID, matchprefs.CatalogVersion, in.PrimaryIntent, sec, topics,
		in.MatchWith, in.Gender, intentAt, matchAt, needs, now,
	)
	if err != nil {
		return UserPreferences{}, err
	}
	return p.GetPreferences(ctx, userID)
}

func validatePrefPayload(in UserPreferences) error {
	if !matchprefs.ValidateIntent(in.PrimaryIntent) {
		return ErrInvalidIntent
	}
	for _, s := range in.SecondaryIntents {
		if !matchprefs.ValidateIntent(s) {
			return ErrInvalidIntent
		}
	}
	for _, t := range in.Topics {
		if !matchprefs.ValidateTopic(t) {
			return ErrInvalidTopic
		}
	}
	if !matchprefs.ValidateMatchWith(in.MatchWith) {
		return ErrInvalidMatchWith
	}
	if !matchprefs.ValidateGender(in.Gender) {
		return ErrInvalidGender
	}
	if in.Gender == matchprefs.GenderUnspecified && in.MatchWith != matchprefs.MatchAnyone {
		return errors.New("match_with requires gender to be set")
	}
	return nil
}

func prefersChanged(p1 string, p2 string, s1, s2 []string) bool {
	if p1 != p2 {
		return true
	}
	a := matchprefs.NormalizeStringSlice(s1)
	b := matchprefs.NormalizeStringSlice(s2)
	if len(a) != len(b) {
		return true
	}
	for i := range a {
		if a[i] != b[i] {
			return true
		}
	}
	return false
}
