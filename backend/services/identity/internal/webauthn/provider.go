package webauthn

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"github.com/parity/parity/services/identity/internal/store"
)

type Provider struct {
	wa    *webauthn.WebAuthn
	store *store.Postgres
}

func NewProvider(st *store.Postgres) (*Provider, error) {
	rpID := os.Getenv("PARITY_WEBAUTHN_RP_ID")
	if rpID == "" {
		rpID = "localhost"
	}
	origin := os.Getenv("PARITY_WEBAUTHN_ORIGIN")
	if origin == "" {
		origin = "http://localhost:5173"
	}
	wa, err := webauthn.New(&webauthn.Config{
		RPDisplayName: "Parity",
		RPID:          rpID,
		RPOrigins:     []string{origin},
	})
	if err != nil {
		return nil, err
	}
	return &Provider{wa: wa, store: st}, nil
}

type User struct {
	ID          uuid.UUID
	Credentials []webauthn.Credential
}

func (u User) WebAuthnID() []byte                         { return u.ID[:] }
func (u User) WebAuthnName() string                         { return u.ID.String() }
func (u User) WebAuthnDisplayName() string                  { return u.ID.String() }
func (u User) WebAuthnCredentials() []webauthn.Credential { return u.Credentials }

func (p *Provider) BeginRegistration(ctx context.Context, userID uuid.UUID) (any, uuid.UUID, error) {
	user, err := p.loadUser(ctx, userID)
	if err != nil {
		return nil, uuid.Nil, err
	}
	// Discoverable login (empty allowCredentials) only finds credentials created as resident keys.
	opts, session, err := p.wa.BeginRegistration(
		user,
		webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementRequired),
	)
	if err != nil {
		return nil, uuid.Nil, err
	}
	sid, err := p.saveSession(ctx, session)
	return opts, sid, err
}

func (p *Provider) FinishRegistration(ctx context.Context, userID uuid.UUID, sessionID uuid.UUID, r *http.Request) (*webauthn.Credential, error) {
	user, err := p.loadUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	session, err := p.loadSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	cred, err := p.wa.FinishRegistration(user, *session, r)
	if err != nil {
		return nil, err
	}
	_ = p.store.DeleteWebAuthnSession(ctx, sessionID)
	aaguid := cred.Authenticator.AAGUID
	return cred, p.store.SavePasskey(ctx, userID, cred.ID, cred.PublicKey, aaguid, cred.Authenticator.SignCount, cred.Flags.BackupEligible)
}

func (p *Provider) BeginLogin(ctx context.Context) (*protocol.CredentialAssertion, uuid.UUID, error) {
	ids, err := p.store.ListPasskeyDescriptors(ctx)
	if err != nil {
		return nil, uuid.Nil, err
	}
	allow := make([]protocol.CredentialDescriptor, 0, len(ids))
	for _, id := range ids {
		allow = append(allow, protocol.CredentialDescriptor{
			Type:         protocol.PublicKeyCredentialType,
			CredentialID: id,
		})
	}
	// The allow list is only a hint for the authenticator (Bitwarden will not
	// offer passkeys when it is empty). It must not be stored on the session:
	// go-webauthn then requires the chosen user to own every listed credential.
	opts, session, err := p.wa.BeginDiscoverableLogin(
		webauthn.WithUserVerification(protocol.VerificationPreferred),
	)
	if err != nil {
		return nil, uuid.Nil, err
	}
	opts.Response.AllowedCredentials = allow
	sid, err := p.saveSession(ctx, session)
	return opts, sid, err
}

func (p *Provider) FinishLogin(ctx context.Context, sessionID uuid.UUID, r *http.Request) (uuid.UUID, error) {
	session, err := p.loadSession(ctx, sessionID)
	if err != nil {
		return uuid.Nil, err
	}
	var userID uuid.UUID
	handler := func(rawID, userHandle []byte) (webauthn.User, error) {
		_ = rawID
		id, err := uuid.FromBytes(userHandle)
		if err != nil {
			return nil, err
		}
		userID = id
		return p.loadUser(ctx, userID)
	}
	cred, err := p.wa.FinishDiscoverableLogin(handler, *session, r)
	if err != nil {
		return uuid.Nil, err
	}
	_ = p.store.DeleteWebAuthnSession(ctx, sessionID)
	if err := p.store.UpdateSignCount(ctx, cred.ID, cred.Authenticator.SignCount); err != nil {
		return uuid.Nil, err
	}
	return userID, nil
}

func (p *Provider) loadUser(ctx context.Context, userID uuid.UUID) (User, error) {
	pks, err := p.store.ListPasskeys(ctx, userID)
	if err != nil {
		return User{}, err
	}
	creds := make([]webauthn.Credential, 0, len(pks))
	for _, pk := range pks {
		creds = append(creds, webauthn.Credential{
			ID:            pk.CredentialID,
			PublicKey:     pk.PublicKey,
			Authenticator: webauthn.Authenticator{SignCount: pk.SignCount, AAGUID: pk.AAGUID},
			Flags:         webauthn.CredentialFlags{BackupEligible: pk.BackupEligible},
		})
	}
	return User{ID: userID, Credentials: creds}, nil
}

func (p *Provider) saveSession(ctx context.Context, session *webauthn.SessionData) (uuid.UUID, error) {
	raw, err := json.Marshal(session)
	if err != nil {
		return uuid.Nil, err
	}
	return p.store.SaveWebAuthnSession(ctx, raw, 5*time.Minute)
}

func (p *Provider) loadSession(ctx context.Context, id uuid.UUID) (*webauthn.SessionData, error) {
	raw, err := p.store.LoadWebAuthnSession(ctx, id)
	if err != nil {
		return nil, err
	}
	var session webauthn.SessionData
	if err := json.Unmarshal(raw, &session); err != nil {
		return nil, err
	}
	return &session, nil
}

// NewUserForInviteSignup creates a user row for invite-link signup (no legacy invite code).
func (p *Provider) NewUserForInviteSignup(ctx context.Context) (uuid.UUID, error) {
	return p.store.CreateUser(ctx, true)
}

// NewUserForRegistration creates a user row before passkey enrollment.
func (p *Provider) NewUserForRegistration(ctx context.Context, inviteCode string) (uuid.UUID, error) {
	ok, err := p.store.InviteAvailable(ctx, inviteCode)
	if err != nil {
		return uuid.Nil, err
	}
	if !ok {
		return uuid.Nil, store.ErrNotFound
	}
	userID, err := p.store.CreateUser(ctx, true)
	if err != nil {
		return uuid.Nil, err
	}
	if err := p.store.ConsumeInvite(ctx, inviteCode, userID); err != nil {
		return uuid.Nil, err
	}
	return userID, nil
}
