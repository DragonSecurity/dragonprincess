package api

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/DragonSecurity/dragonprincess/internal/auth"
)

type (
	Ceremony struct {
		CeremonyID string       `json:"ceremonyId"`
		Options    auth.Options `json:"options" doc:"WebAuthn options JSON; pass to @simplewebauthn/browser"`
	}
	CeremonyOutput = bodyOut[Ceremony]
	LoginFinish    struct {
		CeremonyID string         `json:"ceremonyId" maxLength:"64"`
		Response   map[string]any `json:"response" doc:"The AuthenticationResponseJSON from the browser"`
	}
	RegisterBegin struct {
		EnrollToken string `json:"enrollToken,omitempty" maxLength:"64"`
	}
	RegisterFinish struct {
		CeremonyID string         `json:"ceremonyId" maxLength:"64"`
		Name       string         `json:"name,omitempty" maxLength:"60" doc:"Label, e.g. 'YubiKey' or 'iPhone'"`
		Response   map[string]any `json:"response" doc:"The RegistrationResponseJSON from the browser"`
	}
	SessionOutput struct {
		SetCookie http.Cookie `header:"Set-Cookie"`
		Body      SessionStatus
	}
	SessionStatus struct {
		Authenticated bool `json:"authenticated"`
	}
	SessionCookieInput struct {
		Session string `cookie:"dp_session"`
	}
)

func (s *server) sessionCookie(value string, maxAge int) http.Cookie {
	return http.Cookie{
		Name: SessionCookie, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: s.cfg.Secure(), SameSite: http.SameSiteStrictMode,
	}
}

func (s *server) signedIn(ctx context.Context, token string) bool {
	return s.auth != nil && s.auth.Authenticate(ctx, token)
}

func (s *server) registerAuth(api huma.API) {
	tags := []string{"Auth"}

	huma.Register(api, huma.Operation{
		OperationID: "auth-session", Method: http.MethodGet, Path: "/api/auth/session",
		Summary: "Is the caller signed in?", Tags: tags,
	}, func(ctx context.Context, in *SessionCookieInput) (*struct{ Body SessionStatus }, error) {
		return &struct{ Body SessionStatus }{Body: SessionStatus{Authenticated: s.signedIn(ctx, in.Session)}}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "auth-login-begin", Method: http.MethodPost, Path: "/api/auth/login/begin",
		Summary: "Start a passkey sign-in", Tags: tags,
	}, func(ctx context.Context, _ *struct{}) (*CeremonyOutput, error) {
		id, opts, err := s.auth.BeginLogin(ctx)
		out := &CeremonyOutput{}
		out.Body.CeremonyID, out.Body.Options = id, opts
		return out, mapErr(err)
	})

	huma.Register(api, huma.Operation{
		OperationID: "auth-login-finish", Method: http.MethodPost, Path: "/api/auth/login/finish",
		Summary: "Finish a passkey sign-in", Tags: tags,
		Description: "Verifies the assertion and sets the HttpOnly session cookie.",
	}, func(ctx context.Context, in *struct {
		UserAgent string `header:"User-Agent"`
		Body      LoginFinish
	}) (*SessionOutput, error) {
		raw, err := json.Marshal(in.Body.Response)
		if err != nil {
			return nil, huma.Error400BadRequest("bad response")
		}
		tok, err := s.auth.FinishLogin(ctx, in.Body.CeremonyID, raw, in.UserAgent)
		if err != nil {
			return nil, mapErr(err)
		}
		return &SessionOutput{
			SetCookie: s.sessionCookie(tok, int(auth.SessionTTL.Seconds())),
			Body:      SessionStatus{Authenticated: true},
		}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "auth-logout", Method: http.MethodPost, Path: "/api/auth/logout",
		Summary: "Sign out", Tags: tags,
	}, func(ctx context.Context, in *SessionCookieInput) (*SessionOutput, error) {
		if in.Session != "" && s.auth != nil {
			if err := s.auth.Logout(ctx, in.Session); err != nil {
				return nil, mapErr(err)
			}
		}
		return &SessionOutput{SetCookie: s.sessionCookie("", -1)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "auth-register-begin", Method: http.MethodPost, Path: "/api/auth/register/begin",
		Summary: "Start registering a passkey", Tags: tags,
		Description: "Requires either a signed-in session or a one-time enrollment token " +
			"from `dragonprincess owner enroll`.",
	}, func(ctx context.Context, in *struct {
		SessionCookieInput
		Body RegisterBegin
	}) (*CeremonyOutput, error) {
		id, opts, err := s.auth.BeginRegistration(ctx, in.Body.EnrollToken, s.signedIn(ctx, in.Session))
		out := &CeremonyOutput{}
		out.Body.CeremonyID, out.Body.Options = id, opts
		return out, mapErr(err)
	})

	huma.Register(api, huma.Operation{
		OperationID: "auth-register-finish", Method: http.MethodPost, Path: "/api/auth/register/finish",
		Summary: "Finish registering a passkey", Tags: tags, DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, in *struct {
		SessionCookieInput
		Body RegisterFinish
	}) (*struct{}, error) {
		raw, err := json.Marshal(in.Body.Response)
		if err != nil {
			return nil, huma.Error400BadRequest("bad response")
		}
		return nil, mapErr(s.auth.FinishRegistration(ctx, in.Body.CeremonyID, in.Body.Name, raw,
			s.signedIn(ctx, in.Session)))
	})
}
