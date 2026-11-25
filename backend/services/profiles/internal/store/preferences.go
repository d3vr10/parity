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
	UserID           uuid.UUID
	CatalogVersion   int32
	PrimaryIntent    string
	SecondaryIntents []string
	TopicsLove       []string
	TopicsInto       []string
	Languages        []string
	MatchWith        string
	Gender           string
	NeedsOnboarding  bool
	UpdatedAt        time.Time
}

var (
	ErrInvalidIntent    = errors.New("invalid intent")
	ErrInvalidTopic     = errors.New("invalid topic")
	ErrInvalidMatchWith = errors.New("invalid match_with")
	ErrInvalidGender    = errors.New("invalid gender")
)

func (p *Postgres) GetPreferences(ctx context.Context, userID uuid.UUID) (UserPreferences, error) {
	var row UserPreferences
	var sec, love, into, langs []string
	err := p.pool.QueryRow(ctx, `
		SELECT user_id, catalog_version, primary_intent, secondary_intents,
			topics_love, topics_into, languages,
			match_with, gender, needs_onboarding, updated_at
		FROM user_preferences WHERE user_id = $1`, userID,
	).Scan(
		&row.UserID, &row.CatalogVersion, &row.PrimaryIntent, &sec,
		&love, &into, &langs,
		&row.MatchWith, &row.Gender, &row.NeedsOnboarding, &row.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		_, insErr := p.pool.Exec(ctx, `
			INSERT INTO user_preferences (user_id, catalog_version, primary_intent, languages, needs_onboarding, updated_at)
			VALUES ($1, $2, $3, $4, false, now())
			ON CONFLICT (user_id) DO NOTHING`,
			userID, matchprefs.CatalogVersion, matchprefs.IntentOpen, []string{"en"},
		)
		if insErr != nil {
			return UserPreferences{}, insErr
		}
		return p.GetPreferences(ctx, userID)
	}
	if err != nil {
		return UserPreferences{}, err
	}
	row.SecondaryIntents = sec
	row.TopicsLove = love
	row.TopicsInto = into
	row.Languages = langs
	return row, nil
}

// UpdatePreferences validates and upserts. Edits are not blocked while queued or in-call (apply at next join, server-side).
func (p *Postgres) UpdatePreferences(ctx context.Context, userID uuid.UUID, in UserPreferences, _ bool, _ bool, now time.Time) (UserPreferences, error) {
	primary, sec := matchprefs.NormalizeIntentSelection(in.PrimaryIntent, in.SecondaryIntents)
	love := matchprefs.NormalizeStringSlice(in.TopicsLove)
	into := matchprefs.NormalizeStringSlice(in.TopicsInto)
	langs := matchprefs.NormalizeStringSlice(in.Languages)
	if len(langs) == 0 {
		langs = []string{"en"}
	}

	if err := matchprefs.ValidateIntentSelection(primary, sec); err != nil {
		return UserPreferences{}, err
	}
	if err := matchprefs.ValidateInterestTopics(love, into); err != nil {
		return UserPreferences{}, err
	}
	if err := matchprefs.ValidateLanguages(langs); err != nil {
		return UserPreferences{}, err
	}
	if err := validatePrefPayload(in.MatchWith, in.Gender); err != nil {
		return UserPreferences{}, err
	}

	needs := in.NeedsOnboarding
	if primary != matchprefs.IntentOpen || len(sec) > 0 || len(love) > 0 || len(into) > 0 {
		needs = false
	}

	catalog := in.CatalogVersion
	if catalog == 0 {
		catalog = matchprefs.CatalogVersion
	}

	_, err := p.pool.Exec(ctx, `
		UPDATE user_preferences SET
			catalog_version = $2,
			primary_intent = $3,
			secondary_intents = $4,
			topics_love = $5,
			topics_into = $6,
			languages = $7,
			match_with = $8,
			gender = $9,
			needs_onboarding = $10,
			updated_at = $11
		WHERE user_id = $1`,
		userID, catalog, primary, sec, love, into, langs,
		in.MatchWith, in.Gender, needs, now,
	)
	if err != nil {
		return UserPreferences{}, err
	}
	return p.GetPreferences(ctx, userID)
}

func validatePrefPayload(matchWith, gender string) error {
	if !matchprefs.ValidateMatchWith(matchWith) {
		return ErrInvalidMatchWith
	}
	if !matchprefs.ValidateGender(gender) {
		return ErrInvalidGender
	}
	if gender == matchprefs.GenderUnspecified && matchWith != matchprefs.MatchAnyone {
		return errors.New("match_with requires gender to be set")
	}
	return nil
}