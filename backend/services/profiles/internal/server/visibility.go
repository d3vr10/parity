package server

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/parity/parity/services/profiles/internal/clients"
	"github.com/parity/parity/services/profiles/internal/store"
)

type Visibility struct {
	Chat       *clients.Chat
	Moderation *clients.Moderation
}

func (v *Visibility) CanSeeSocial(ctx context.Context, viewer, target uuid.UUID) (bool, error) {
	if viewer == target {
		return true, nil
	}
	if v == nil {
		return false, nil
	}
	ok, err := v.Chat.AreContacts(ctx, viewer.String(), target.String())
	if err != nil || !ok {
		return false, err
	}
	allowed, err := v.Moderation.PairAllowed(ctx, viewer.String(), target.String())
	if err != nil {
		return false, err
	}
	return allowed, nil
}

func (v *Visibility) RedactedProfile(target uuid.UUID) store.Profile {
	return store.Profile{
		UserID:            target,
		CoarseArea:        "default",
		RelaxationEnabled: true,
	}
}

func UsernameChangeAvailable(p store.Profile, now time.Time) *time.Time {
	if p.Username == nil || p.UsernameChangedAt == nil {
		return nil
	}
	t := p.UsernameChangedAt.Add(store.UsernameCooldown)
	if now.Before(t) {
		return &t
	}
	return nil
}
