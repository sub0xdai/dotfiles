package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Public example credentials from X's documentation; they are not valid.
var docsCred = credentials{
	key:         "xvz1evFS4wEEPTGEFPHBog",
	secret:      "kAcSOqF21Fu85e7zjz7ZN2U4ZRhfV3WpwPAoE3Z7kBw",
	token:       "370773112-GmHxMAgYyLbNEtIKZeRNFsMKPR9EyMZeS9weJAEb",
	tokenSecret: "LswwdoUaIvS8ltyTt5jkRh4J50vUPVVHtR2YPi5kE",
}

const docsNonce = "kYjzVBB8Y0ZFabxSWbWovY3uYSQ2pTgmZeNu2VS4cg"

func TestSignatureVector(t *testing.T) {
	form := url.Values{"status": {"Hello Ladies + Gentlemen, a signed OAuth request!"}}
	vectors := []struct{ host, want string }{
		{"https://api.x.com", "Ls93hJiZbQ3akF3HF3x1Bz8/zU4="},
		{"https://api.twitter.com", "hCtSmYh+iHYCEqBWrE7C7hYmtUk="},
	}
	for _, v := range vectors {
		_, got, err := sign("POST", v.host+"/1.1/statuses/update.json?include_entities=true", form, docsCred, docsNonce, "1318622958")
		if err != nil {
			t.Fatal(err)
		}
		if got != v.want {
			t.Errorf("%s: signature = %q, want %q", v.host, got, v.want)
		}
	}
}

type fixture struct {
	c      *client
	cfg    config
	out    *bytes.Buffer
	sleeps []time.Duration
}

func setup(t *testing.T, ids string, h http.HandlerFunc) *fixture {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	f := &fixture{out: &bytes.Buffer{}}
	f.cfg = config{dryRun: true, ids: filepath.Join(dir, "ids.txt"), log: filepath.Join(dir, "done.log"), user: "sub0x_"}
	if err := os.WriteFile(f.cfg.ids, []byte(ids), 0600); err != nil {
		t.Fatal(err)
	}
	f.c = &client{
		base:  srv.URL,
		cred:  docsCred,
		http:  srv.Client(),
		out:   f.out,
		ctx:   context.Background(),
		waits: map[string]time.Time{},
	}
	f.c.sleep = func(ctx context.Context, d time.Duration) error {
		f.sleeps = append(f.sleeps, d)
		return nil
	}
	return f
}

func userReply(w http.ResponseWriter, name string) {
	fmt.Fprintf(w, "{\"data\":{\"id\":\"42\",\"username\":\"%s\"}}", name)
}

func verifyAuth(t *testing.T, r *http.Request) {
	t.Helper()
	h := r.Header.Get("Authorization")
	if !strings.HasPrefix(h, "OAuth ") {
		t.Errorf("missing OAuth header: %q", h)
		return
	}
	params := map[string]string{}
	for _, p := range strings.Split(strings.TrimPrefix(h, "OAuth "), ", ") {
		k, v, _ := strings.Cut(p, "=")
		d, err := url.PathUnescape(strings.Trim(v, "\""))
		if err != nil {
			t.Error(err)
		}
		params[k] = d
	}
	_, want, err := sign(r.Method, "http://"+r.Host+r.URL.RequestURI(), nil, docsCred, params["oauth_nonce"], params["oauth_timestamp"])
	if err != nil || params["oauth_signature"] != want {
		t.Errorf("invalid signature on %s %s", r.Method, r.URL.Path)
	}
}

func TestDryRunNoDeletes(t *testing.T) {
	var mu sync.Mutex
	gets, deletes := 0, 0
	f := setup(t, "post 100\npost 101\npost 100\n# retweet 999\nunretweet 200\n", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		verifyAuth(t, r)
		if r.Method == http.MethodGet && r.URL.Path == "/2/users/me" {
			gets++
			userReply(w, "sub0x_")
			return
		}
		deletes++
		http.Error(w, "unexpected request", 500)
	})
	if err := run(f.c, f.cfg); err != nil {
		t.Fatal(err)
	}
	if gets != 1 || deletes != 0 {
		t.Fatalf("gets=%d, unexpected requests=%d", gets, deletes)
	}
	if _, err := os.Stat(f.cfg.log); !os.IsNotExist(err) {
		t.Fatalf("dry run created a log: %v", err)
	}
	out := f.out.String()
	for _, want := range []string{"would delete 100", "would delete 101", "would unretweet 200", "would remove 3"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestWrongAccountAborts(t *testing.T) {
	f := setup(t, "post 100\n", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("unexpected %s", r.Method)
		}
		userReply(w, "someone_else")
	})
	f.cfg.dryRun = false
	if err := run(f.c, f.cfg); err == nil || !strings.Contains(err.Error(), "aborting") {
		t.Fatalf("expected abort, got %v", err)
	}
}

func TestExecuteAndResume(t *testing.T) {
	var mu sync.Mutex
	counts := map[string]int{}
	f := setup(t, "post 100\npost 101\npost 102\nunretweet 200\n", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		verifyAuth(t, r)
		if r.URL.Path == "/2/users/me" {
			userReply(w, "sub0x_")
			return
		}
		if r.Method != http.MethodDelete {
			t.Errorf("unexpected method %s", r.Method)
		}
		counts[r.URL.Path]++
		n := counts[r.URL.Path]
		switch r.URL.Path {
		case "/2/tweets/100":
			if n == 1 {
				w.Header().Set("X-Rate-Limit-Reset", strconv.FormatInt(time.Now().Add(60*time.Second).Unix(), 10))
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
			w.Header().Set("X-Rate-Limit-Remaining", "0")
			w.Header().Set("X-Rate-Limit-Reset", strconv.FormatInt(time.Now().Add(120*time.Second).Unix(), 10))
			fmt.Fprint(w, "{\"data\":{\"deleted\":true}}")
		case "/2/tweets/101":
			w.WriteHeader(http.StatusNotFound)
		case "/2/tweets/102":
			w.WriteHeader(http.StatusBadGateway)
		case "/2/users/42/retweets/200":
			fmt.Fprint(w, "{\"data\":{\"retweeted\":false}}")
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(400)
		}
	})
	f.cfg.dryRun = false
	if err := run(f.c, f.cfg); err == nil {
		t.Fatal("expected failure for post 102")
	}
	if counts["/2/tweets/100"] != 2 || counts["/2/tweets/102"] != 3 || counts["/2/users/42/retweets/200"] != 1 {
		t.Fatalf("unexpected counts: %v", counts)
	}
	if len(f.sleeps) != 4 {
		t.Fatalf("expected 4 sleeps (429, proactive, two backoffs), got %v", f.sleeps)
	}
	if f.sleeps[0] < 60*time.Second || f.sleeps[0] > 66*time.Second || f.sleeps[1] < 120*time.Second || f.sleeps[1] > 126*time.Second {
		t.Errorf("bad rate-limit sleeps: %v", f.sleeps)
	}
	if f.sleeps[2] != time.Second || f.sleeps[3] != 2*time.Second {
		t.Errorf("bad backoff: %v", f.sleeps)
	}
	log, _ := os.ReadFile(f.cfg.log)
	for _, want := range []string{"post 100 success", "post 101 not_found", "unretweet 200 success"} {
		if !strings.Contains(string(log), want) {
			t.Errorf("log missing %q:\n%s", want, log)
		}
	}
	if strings.Contains(string(log), "post 102") {
		t.Errorf("failed post recorded as done:\n%s", log)
	}
	failed, _ := os.ReadFile(f.cfg.log + ".failed")
	if !strings.Contains(string(failed), "post 102") {
		t.Errorf("failure not logged:\n%s", failed)
	}
	if !strings.Contains(f.out.String(), "[1/4] deleted 100") {
		t.Errorf("missing progress:\n%s", f.out.String())
	}
	_ = run(f.c, f.cfg)
	if counts["/2/tweets/100"] != 2 || counts["/2/tweets/101"] != 1 || counts["/2/users/42/retweets/200"] != 1 || counts["/2/tweets/102"] != 6 {
		t.Errorf("resume did not skip completed entries: %v", counts)
	}
}

func TestAuthErrorsStop(t *testing.T) {
	for _, code := range []int{401, 403} {
		t.Run(strconv.Itoa(code), func(t *testing.T) {
			deletes := 0
			f := setup(t, "post 100\npost 101\n", func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/2/users/me" {
					userReply(w, "sub0x_")
					return
				}
				deletes++
				w.WriteHeader(code)
			})
			f.cfg.dryRun = false
			err := run(f.c, f.cfg)
			if err == nil || !strings.Contains(err.Error(), "Read and Write") {
				t.Fatalf("expected auth error, got %v", err)
			}
			if deletes != 1 {
				t.Fatalf("made %d deletes, want 1", deletes)
			}
		})
	}
}

func TestBundledTargets(t *testing.T) {
	ts, err := loadTargets("ids.txt")
	if err != nil {
		t.Fatal(err)
	}
	posts, reposts := 0, 0
	for _, x := range ts {
		if x.kind == "post" {
			posts++
		} else {
			reposts++
		}
	}
	if posts != 300 || reposts != 8 {
		t.Errorf("posts=%d reposts=%d", posts, reposts)
	}
}
