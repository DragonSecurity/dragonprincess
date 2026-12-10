// Package auth is passkey-only, single-owner authentication.
//
// There are no passwords. The first passkey is enrolled with a one-time token
// minted from the CLI (`dragonprincess owner enroll`), which requires shell
// access to the server; further passkeys can be added from a signed-in
// session. Sessions are random bearer tokens in an HttpOnly cookie, stored
// server-side only as sha256 hashes so a leaked database cannot be replayed.
package auth

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/DragonSecurity/dragonprincess/internal/config"
	"github.com/DragonSecurity/dragonprincess/internal/store"
)

const (
	SessionTTL   = 7 * 24 * time.Hour
	ceremonyTTL  = 5 * time.Minute
	EnrollTTL    = 15 * time.Minute
	kindRegister = "register"
	kindLogin    = "login"
)

var (
	// ErrForbidden: no valid enrollment token or session for this ceremony.
	ErrForbidden = errors.New("forbidden")
	// ErrCeremony: the challenge is unknown, expired, already used, or the
	// authenticator's answer did not verify.
	ErrCeremony = errors.New("passkey verification failed")
)

type Service struct {
	st    *store.Store
	wa    *webauthn.WebAuthn
	owner store.Owner
}

func New(ctx context.Context, st *store.Store, cfg config.Config) (*Service, error) {
	owner, err := st.EnsureOwner(ctx, cfg.OwnerName)
	if err != nil {
		return nil, err
	}
	wa, err := webauthn.New(&webauthn.Config{
		RPID:          cfg.BaseURL.Hostname(),
		RPDisplayName: cfg.SiteName,
		RPOrigins:     []string{cfg.Origin()},
	})
	if err != nil {
		return nil, fmt.Errorf("webauthn: %w", err)
	}
	return &Service{st: st, wa: wa, owner: owner}, nil
}

// HashToken is how every bearer secret is stored and looked up.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func newToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// --- the owner as a webauthn.User ------------------------------------------

type ownerUser struct {
	store.Owner
	creds []webauthn.Credential
}

func (u ownerUser) WebAuthnID() []byte                         { return u.Handle }
func (u ownerUser) WebAuthnName() string                       { return u.DisplayName }
func (u ownerUser) WebAuthnDisplayName() string                { return u.DisplayName }
func (u ownerUser) WebAuthnCredentials() []webauthn.Credential { return u.creds }

func (s *Service) user(ctx context.Context) (ownerUser, error) {
	rows, err := s.st.ListCredentials(ctx)
	if err != nil {
		return ownerUser{}, err
	}
	u := ownerUser{Owner: s.owner}
	for _, r := range rows {
		var c webauthn.Credential
		if err := json.Unmarshal([]byte(r.Data), &c); err != nil {
			return u, fmt.Errorf("credential %s: %w", r.ID, err)
		}
		u.creds = append(u.creds, c)
	}
	return u, nil
}

// --- enrollment / registration ---------------------------------------------

// IssueEnrollToken mints a one-time token for registering a passkey without a
// session. Only the CLI calls this.
func (s *Service) IssueEnrollToken(ctx context.Context) (string, error) {
	tok := newToken()
	return tok, s.st.CreateEnrollToken(ctx, HashToken(tok), EnrollTTL)
}

// Options is a WebAuthn options object in its JSON wire form, ready for
// navigator.credentials (via @simplewebauthn/browser).
type Options = map[string]any

func toOptions(v any) (Options, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var o Options
	return o, json.Unmarshal(b, &o)
}

// BeginRegistration starts adding a passkey. The caller must either hold a
// session (signedIn) or present an unused enrollment token.
func (s *Service) BeginRegistration(ctx context.Context, enrollToken string, signedIn bool) (string, Options, error) {
	var enroll *string
	if !signedIn {
		h := HashToken(enrollToken)
		ok, err := s.st.EnrollTokenUsable(ctx, h)
		if err != nil {
			return "", nil, err
		}
		if enrollToken == "" || !ok {
			return "", nil, ErrForbidden
		}
		enroll = &h
	}
	u, err := s.user(ctx)
	if err != nil {
		return "", nil, err
	}
	exclude := make([]protocol.CredentialDescriptor, 0, len(u.creds))
	for _, c := range u.creds {
		exclude = append(exclude, c.Descriptor())
	}
	creation, session, err := s.wa.BeginRegistration(u,
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementRequired,
			UserVerification: protocol.VerificationRequired,
		}),
		webauthn.WithExclusions(exclude),
	)
	if err != nil {
		return "", nil, err
	}
	id, err := s.saveCeremony(ctx, kindRegister, session, enroll)
	if err != nil {
		return "", nil, err
	}
	opts, err := toOptions(creation.Response)
	return id, opts, err
}

// FinishRegistration verifies the authenticator's attestation and stores the
// passkey. An enrollment token is burned in the same transaction.
func (s *Service) FinishRegistration(ctx context.Context, ceremonyID, name string, response []byte, signedIn bool) error {
	raw, enroll, err := s.st.TakeCeremony(ctx, ceremonyID, kindRegister)
	if errors.Is(err, store.ErrNotFound) {
		return ErrCeremony
	} else if err != nil {
		return err
	}
	if enroll == nil && !signedIn {
		return ErrForbidden
	}
	var session webauthn.SessionData
	if err := json.Unmarshal([]byte(raw), &session); err != nil {
		return err
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes(response)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrCeremony, err)
	}
	u, err := s.user(ctx)
	if err != nil {
		return err
	}
	cred, err := s.wa.CreateCredential(u, session, parsed)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrCeremony, err)
	}
	data, err := json.Marshal(cred)
	if err != nil {
		return err
	}
	credID := base64.RawURLEncoding.EncodeToString(cred.ID)
	if name == "" {
		name = "Passkey " + time.Now().UTC().Format("2006-01-02")
	}
	if enroll != nil {
		if err := s.st.FinishEnrollment(ctx, *enroll, credID, name, string(data)); errors.Is(err, store.ErrNotFound) {
			return ErrForbidden // token was burned or expired mid-ceremony
		} else {
			return err
		}
	}
	return s.st.AddCredential(ctx, credID, name, string(data))
}

// --- login -----------------------------------------------------------------

// BeginLogin starts a discoverable (usernameless) passkey sign-in.
func (s *Service) BeginLogin(ctx context.Context) (string, Options, error) {
	assertion, session, err := s.wa.BeginDiscoverableLogin(
		webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return "", nil, err
	}
	id, err := s.saveCeremony(ctx, kindLogin, session, nil)
	if err != nil {
		return "", nil, err
	}
	opts, err := toOptions(assertion.Response)
	return id, opts, err
}

// FinishLogin verifies the assertion and returns a new session token.
func (s *Service) FinishLogin(ctx context.Context, ceremonyID string, response []byte, userAgent string) (string, error) {
	raw, _, err := s.st.TakeCeremony(ctx, ceremonyID, kindLogin)
	if errors.Is(err, store.ErrNotFound) {
		return "", ErrCeremony
	} else if err != nil {
		return "", err
	}
	var session webauthn.SessionData
	if err := json.Unmarshal([]byte(raw), &session); err != nil {
		return "", err
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(response)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrCeremony, err)
	}
	u, err := s.user(ctx)
	if err != nil {
		return "", err
	}
	_, cred, err := s.wa.ValidatePasskeyLogin(func(_, userHandle []byte) (webauthn.User, error) {
		if !bytes.Equal(userHandle, s.owner.Handle) {
			return nil, ErrCeremony
		}
		return u, nil
	}, session, parsed)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrCeremony, err)
	}
	if cred.Authenticator.CloneWarning {
		return "", fmt.Errorf("%w: authenticator sign counter went backwards", ErrCeremony)
	}
	if data, err := json.Marshal(cred); err == nil {
		_ = s.st.TouchCredential(ctx, base64.RawURLEncoding.EncodeToString(cred.ID), string(data))
	}
	return s.newSession(ctx, userAgent)
}

func (s *Service) saveCeremony(ctx context.Context, kind string, session *webauthn.SessionData, enroll *string) (string, error) {
	data, err := json.Marshal(session)
	if err != nil {
		return "", err
	}
	id := newToken()
	return id, s.st.SaveCeremony(ctx, id, kind, string(data), enroll, ceremonyTTL)
}

// --- sessions --------------------------------------------------------------

func (s *Service) newSession(ctx context.Context, userAgent string) (string, error) {
	tok := newToken()
	if len(userAgent) > 200 {
		userAgent = userAgent[:200]
	}
	return tok, s.st.CreateSession(ctx, HashToken(tok), userAgent, SessionTTL)
}

// Authenticate reports whether token is a live session.
func (s *Service) Authenticate(ctx context.Context, token string) bool {
	if token == "" {
		return false
	}
	ok, err := s.st.SessionValid(ctx, HashToken(token))
	return err == nil && ok
}

func (s *Service) Logout(ctx context.Context, token string) error {
	return s.st.DeleteSession(ctx, HashToken(token))
}
