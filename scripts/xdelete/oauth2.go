package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const oauthCallback = "http://127.0.0.1:8765/callback"

type oauthSession struct {
	clientID, clientSecret string
	authorizeURL, tokenURL string
	refreshToken           string
	expires                time.Time
	c                      *client
	lastScope              string
}

func randomString() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func challenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (o *oauthSession) tokenRequest(form url.Values, refreshing bool) error {
	c := o.c
	if o.clientSecret == "" {
		form.Set("client_id", o.clientID)
	}
	req, err := http.NewRequestWithContext(c.ctx, http.MethodPost, o.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if o.clientSecret != "" {
		req.SetBasicAuth(o.clientID, o.clientSecret)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("OAuth 2.0 token request failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return errors.New("could not read OAuth 2.0 token response")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if resp.StatusCode == http.StatusPaymentRequired {
			return errors.New("OAuth 2.0: HTTP 402, payment required; add credits in the X Developer Console and rerun")
		}
		return fmt.Errorf("OAuth 2.0 token request returned HTTP %d; check X_CLIENT_ID, any X_CLIENT_SECRET, and the registered callback, then rerun", resp.StatusCode)
	}
	var t struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int64  `json:"expires_in"`
		Scope        string `json:"scope"`
	}
	if err := json.Unmarshal(body, &t); err != nil || t.AccessToken == "" {
		return errors.New("OAuth 2.0 token response has no access token")
	}
	if t.TokenType != "" && !strings.EqualFold(t.TokenType, "bearer") {
		return errors.New("OAuth 2.0 returned an unsupported token type")
	}
	if t.Scope != "" {
		granted := map[string]bool{}
		for _, s := range strings.Fields(t.Scope) {
			granted[s] = true
		}
		if !granted["tweet.read"] || !granted["users.read"] {
			return errors.New("OAuth 2.0 did not grant the required read permissions")
		}
	}
	c.cred.bearer = t.AccessToken
	if t.RefreshToken != "" {
		o.refreshToken = t.RefreshToken
	} else if !refreshing {
		o.refreshToken = ""
	}
	o.expires = time.Time{}
	if t.ExpiresIn > 0 {
		o.expires = time.Now().Add(time.Duration(t.ExpiresIn) * time.Second)
	}
	if t.Scope != "" {
		o.lastScope = t.Scope
	}
	return nil
}

func (o *oauthSession) refresh() error {
	if o.refreshToken == "" {
		return &fatalError{errors.New("OAuth 2.0 access token expired and no refresh token is available; rerun to sign in again")}
	}
	err := o.tokenRequest(url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {o.refreshToken},
	}, true)
	if err != nil {
		return &fatalError{err}
	}
	return nil
}

type callbackResult struct {
	code string
	err  error
}

func (o *oauthSession) login(ln net.Listener, deleteMode bool, timeout time.Duration) error {
	c := o.c
	verifier, err := randomString()
	if err != nil {
		return err
	}
	state, err := randomString()
	if err != nil {
		return err
	}
	redirect := "http://" + ln.Addr().String() + "/callback"
	scope := "tweet.read users.read offline.access"
	if deleteMode {
		scope = "tweet.read tweet.write users.read offline.access"
	}
	q := url.Values{
		"response_type":         {"code"},
		"client_id":             {o.clientID},
		"redirect_uri":          {redirect},
		"scope":                 {scope},
		"state":                 {state},
		"code_challenge":        {challenge(verifier)},
		"code_challenge_method": {"S256"},
	}
	results := make(chan callbackResult, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Connection", "close")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if r.Method != http.MethodGet || r.URL.Path != "/callback" || r.Host != ln.Addr().String() {
			http.Error(w, "Invalid callback.", http.StatusBadRequest)
			return
		}
		v := r.URL.Query()
		if subtle.ConstantTimeCompare([]byte(v.Get("state")), []byte(state)) != 1 {
			http.Error(w, "Invalid sign-in state.", http.StatusBadRequest)
			return
		}
		var res callbackResult
		switch {
		case v.Get("error") != "":
			res.err = errors.New("X authorization was denied or failed")
		case v.Get("code") == "":
			http.Error(w, "Missing authorization code.", http.StatusBadRequest)
			return
		default:
			res.code = v.Get("code")
		}
		select {
		case results <- res:
			fmt.Fprintln(w, "Authorization response received. Return to your terminal.")
		default:
			http.Error(w, "Authorization response already received.", http.StatusConflict)
		}
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			srv.Close()
		}
	}()

	mode := "dry run (no posts will be deleted)"
	if deleteMode {
		mode = "permanent deletion"
	}
	fmt.Fprintf(c.out, "Mode: %s\nOpen this URL in a browser on this computer and authorize your own X app:\n%s?%s\n", mode, o.authorizeURL, q.Encode())
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-c.ctx.Done():
		return c.ctx.Err()
	case <-timer.C:
		return errors.New("timed out waiting for X authorization")
	case err := <-serveErr:
		return fmt.Errorf("local callback server failed: %w", err)
	case res := <-results:
		if res.err != nil {
			return res.err
		}
		if err := o.tokenRequest(url.Values{
			"grant_type":    {"authorization_code"},
			"code":          {res.code},
			"redirect_uri":  {redirect},
			"code_verifier": {verifier},
		}, false); err != nil {
			return err
		}
		if deleteMode && o.lastScope != "" {
			found := false
			for _, s := range strings.Fields(o.lastScope) {
				if s == "tweet.write" {
					found = true
				}
			}
			if !found {
				return errors.New("X did not grant tweet.write; nothing was deleted")
			}
		}
		c.oauth = o
		return nil
	}
}

func startOAuth(c *client, deleteMode bool) error {
	id := strings.TrimSpace(os.Getenv("X_CLIENT_ID"))
	if id == "" {
		return errors.New("missing environment variable: X_CLIENT_ID")
	}
	ln, err := net.Listen("tcp4", "127.0.0.1:8765")
	if err != nil {
		return fmt.Errorf("cannot listen on %s: %w", oauthCallback, err)
	}
	defer ln.Close()
	o := &oauthSession{
		clientID:     id,
		clientSecret: strings.TrimSpace(os.Getenv("X_CLIENT_SECRET")),
		authorizeURL: "https://x.com/i/oauth2/authorize",
		tokenURL:     "https://api.x.com/2/oauth2/token",
		c:            c,
	}
	return o.login(ln, deleteMode, 5*time.Minute)
}

func signOAuth(c *client, cfg config) error {
	if _, err := loadTargets(cfg.ids); err != nil {
		return err
	}
	return startOAuth(c, !cfg.dryRun)
}
