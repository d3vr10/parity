package server

import (
	"testing"

	"github.com/google/uuid"
	profilesv1 "github.com/parity/parity/gen/go/parity/profiles/v1"
	"github.com/parity/parity/services/profiles/internal/store"
	"google.golang.org/protobuf/proto"
)

func TestGetProfileRedactedShapeIndistinguishable(t *testing.T) {
	target := uuid.New()
	viewer := uuid.New()
	v := &Visibility{}

	redacted := toProto(v.RedactedProfile(target), viewer, false, nil, nil)

	user := "alice"
	display := "Alice"
	bio := "hello"
	rich := store.Profile{
		UserID:            target,
		CoarseArea:        "default",
		RelaxationEnabled: true,
		Username:          &user,
		DisplayName:       &display,
		Bio:               &bio,
	}
	deniedRich := toProto(rich, viewer, false, nil, nil)

	if !proto.Equal(redacted, deniedRich) {
		t.Fatalf("redacted and denied rich profile should match")
	}
	if deniedRich.GetUsername() != "" || deniedRich.GetDisplayName() != "" || deniedRich.GetBio() != "" {
		t.Fatalf("social fields must be empty when canSocial is false")
	}
	if deniedRich.GetUsernameSet() {
		t.Fatalf("username_set must not leak for denied viewers")
	}
}

func TestGetProfileSocialVisibleToContact(t *testing.T) {
	target := uuid.New()
	viewer := uuid.New()
	user := "bob"
	prof := store.Profile{
		UserID:            target,
		CoarseArea:        "default",
		RelaxationEnabled: true,
		Username:          &user,
	}
	out := toProto(prof, viewer, true, nil, nil)
	if out.GetUsername() != user {
		t.Fatalf("username=%q", out.GetUsername())
	}
	if out.GetUsernameSet() {
		t.Fatal("username_set is only exposed to the profile owner")
	}
}

func TestGetProfileSelfShowsSocial(t *testing.T) {
	userID := uuid.New()
	user := "self"
	prof := store.Profile{
		UserID:            userID,
		CoarseArea:        "default",
		RelaxationEnabled: true,
		Username:          &user,
	}
	out := toProto(prof, userID, false, nil, nil)
	if out.GetUsername() != user {
		t.Fatalf("self view username=%q", out.GetUsername())
	}
}

func TestRedactedProfileStableFields(t *testing.T) {
	target := uuid.New()
	v := &Visibility{}
	p := v.RedactedProfile(target)
	if p.UserID != target {
		t.Fatal("user id mismatch")
	}
	if p.CoarseArea == "" {
		t.Fatal("coarse area required")
	}
	_ = profilesv1.Profile{}
}
