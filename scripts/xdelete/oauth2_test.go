package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

type loginWriter struct {
	t     *testing.T
	visit func(string)
	mu    sync.Mutex
}

func (w *loginWriter) Write(b []byte) (int, error) {
	line := strings.TrimSpace(string(b))
	if i := strings.Index(line, "https://x.com/i/oauth2/authorize?"); i >= 0 {
		line = line[i:]
		go w.visit(line)
	}
	return len(b), nil
}

func TestOAuth2LoginRefreshAndDryRun(t *testing.T) {
	for _, tc := range []struct {
		name         string
		delete       bool
		deny         bool
		confidential bool
	}{
		{name: "dry run"},
		{name: "delete confidential", delete: true, confidential: true},
		{name: "denied", deny: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var authQuery url.Values
			exchanges, refreshes, deletes := 0, 0, 0
			var f *fixture
			f = setup(t, "post 100\nunretweet 200\n", func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				if r.URL.Path == "/2/oauth2/token" {
					if err := r.ParseForm(); err != nil {
						t.Error(err)
					}
					if tc.confidential {
						id, secret, ok := r.BasicAuth()
						if !ok || id != "client" || secret != "secret" {
							t.Error("incorrect confidential client authentication")
						}
					} else if r.Form.Get("client_id") != "client" {
						t.Error("missing public client id")
					}
					switch r.Form.Get("grant_type") {
					case "authorization_code":
						exchanges++
						if r.Form.Get("code") != "valid-code" ||
							challenge(r.Form.Get("code_verifier")) != authQuery.Get("code_challenge") ||
							r.Form.Get("redirect_uri") != authQuery.Get("redirect_uri") {
							t.Error("invalid authorization code exchange")
						}
						json.NewEncoder(w).Encode(map[string]any{
							"access_token": "first", "refresh_token": "refresh1",
							"token_type": "bearer", "expires_in": 7200,
							"scope": authQuery.Get("scope"),
						})
					case "refresh_token":
						refreshes++
						if r.Form.Get("refresh_token") != fmt.Sprintf("refresh%d", refreshes) {
							t.Error("incorrect refresh token")
						}
						json.NewEncoder(w).Encode(map[string]any{
							"access_token": "second", "refresh_token": fmt.Sprintf("refresh%d", refreshes+1),
							"token_type": "bearer", "expires_in": 7200,
						})
					default:
						t.Error("unknown grant type")
					}
					return
				}
				switch {
				case r.Method == http.MethodGet && r.URL.Path == "/2/users/me":
					if r.Header.Get("Authorization") == "Bearer first" {
						w.WriteHeader(http.StatusUnauthorized)
						return
					}
					if r.Header.Get("Authorization") != "Bearer second" {
						t.Error("missing refreshed token")
					}
					userReply(w, "sub0x_")
				case r.Method == http.MethodDelete:
					deletes++
					if r.Header.Get("Authorization") != "Bearer second" {
						t.Error("incorrect deletion token")
					}
					if r.URL.Path == "/2/tweets/100" {
						fmt.Fprint(w, `{"data":{"deleted":true}}`)
					} else if r.URL.Path == "/2/users/42/retweets/200" {
						fmt.Fprint(w, `{"data":{"retweeted":false}}`)
					} else {
						t.Errorf("unexpected deletion %s", r.URL.Path)
					}
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					w.WriteHeader(400)
				}
			})
			f.cfg.dryRun = !tc.delete
			f.c.cred = credentials{}
			f.c.out = &loginWriter{t: t, visit: func(raw string) {
				u, err := url.Parse(raw)
				if err != nil {
					t.Error(err)
					return
				}
				q := u.Query()
				mu.Lock()
				authQuery = q
				mu.Unlock()
				if q.Get("code_challenge_method") != "S256" || q.Get("state") == "" {
					t.Error("missing PKCE or state")
				}
				if strings.Contains(q.Get("scope"), "tweet.write") != tc.delete {
					t.Errorf("incorrect scope %q", q.Get("scope"))
				}
				get := func(values url.Values) int {
					resp, err := http.Get(q.Get("redirect_uri") + "?" + values.Encode())
					if err != nil {
						t.Error(err)
						return 0
					}
					resp.Body.Close()
					return resp.StatusCode
				}
				if code := get(url.Values{"state": {"wrong"}, "code": {"bad"}}); code != 400 {
					t.Errorf("invalid state returned %d", code)
				}
				v := url.Values{"state": {q.Get("state")}, "code": {"valid-code"}}
				if tc.deny {
					v.Del("code")
					v.Set("error", "access_denied")
				}
				if code := get(v); code != 200 {
					t.Errorf("callback returned %d", code)
				}
			}}
			ln, err := net.Listen("tcp4", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			o := &oauthSession{
				clientID: "client", authorizeURL: "https://x.com/i/oauth2/authorize",
				tokenURL: f.c.base + "/2/oauth2/token", c: f.c,
			}
			if tc.confidential {
				o.clientSecret = "secret"
			}
			err = o.login(ln, tc.delete, 5*time.Second)
			if tc.deny {
				if err == nil || !strings.Contains(err.Error(), "denied") {
					t.Fatalf("expected denied authorization, got %v", err)
				}
				mu.Lock()
				defer mu.Unlock()
				if exchanges != 0 || deletes != 0 {
					t.Fatal("denied authorization caused requests")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := run(f.c, f.cfg); err != nil {
				t.Fatal(err)
			}
			o.expires = time.Now().Add(-time.Second)
			if _, err := f.c.request(http.MethodGet, "/2/users/me", "me"); err != nil {
				t.Fatal(err)
			}
			mu.Lock()
			defer mu.Unlock()
			wantDeletes := 0
			if tc.delete {
				wantDeletes = 2
			}
			if exchanges != 1 || refreshes != 2 || deletes != wantDeletes {
				t.Fatalf("exchanges=%d refreshes=%d deletes=%d", exchanges, refreshes, deletes)
			}
		})
	}
}

func TestOAuth2CancelAndRefreshFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c := &client{ctx: ctx, http: srv.Client(), out: &loginWriter{visit: func(string) {}}, base: srv.URL}
	o := &oauthSession{c: c, clientID: "client", refreshToken: "r", tokenURL: srv.URL, expires: time.Now().Add(-time.Second)}
	c.oauth = o
	if _, err := c.request(http.MethodDelete, "/2/tweets/100", "post"); err == nil {
		t.Fatal("cancelled request succeeded")
	}
	c.ctx = context.Background()
	if _, err := c.request(http.MethodDelete, "/2/tweets/100", "post"); err == nil || !isFatal(err) {
		t.Fatalf("expected fatal refresh error, got %v", err)
	}

	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	o.authorizeURL = "https://x.com/i/oauth2/authorize"
	if err := o.login(ln, false, 30*time.Millisecond); err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("expected timeout, got %v", err)
	}
}
