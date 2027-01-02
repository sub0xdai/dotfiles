// xdelete deletes posts and removes reposts listed in ids.txt.
package main

import (
	"bufio"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type credentials struct {
	key, secret, token, tokenSecret string
	bearer                          string // optional OAuth 2.0 user access token
}

type target struct {
	kind string // "post" or "unretweet"
	id   string
}

func (t target) key() string { return t.kind + " " + t.id }

type client struct {
	base  string
	cred  credentials
	http  *http.Client
	out   io.Writer
	sleep func(context.Context, time.Duration) error
	ctx   context.Context
	waits map[string]time.Time
	oauth *oauthSession
}

type response struct {
	status int
	body   []byte
}

func enc(s string) string {
	const hexChars = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '.' || c == '_' || c == '~' {
			b.WriteByte(c)
		} else {
			b.WriteByte('%')
			b.WriteByte(hexChars[c>>4])
			b.WriteByte(hexChars[c&15])
		}
	}
	return b.String()
}

func sign(method, rawURL string, form url.Values, c credentials, nonce, timestamp string) (map[string]string, string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, "", err
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return nil, "", err
	}
	oauth := map[string]string{
		"oauth_consumer_key":     c.key,
		"oauth_nonce":            nonce,
		"oauth_signature_method": "HMAC-SHA1",
		"oauth_timestamp":        timestamp,
		"oauth_token":            c.token,
		"oauth_version":          "1.0",
	}
	type pair struct{ k, v string }
	var pairs []pair
	for k, v := range oauth {
		pairs = append(pairs, pair{enc(k), enc(v)})
	}
	for _, values := range []url.Values{q, form} {
		for k, vs := range values {
			for _, v := range vs {
				pairs = append(pairs, pair{enc(k), enc(v)})
			}
		}
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].k == pairs[j].k {
			return pairs[i].v < pairs[j].v
		}
		return pairs[i].k < pairs[j].k
	})
	normalized := make([]string, len(pairs))
	for i, p := range pairs {
		normalized[i] = p.k + "=" + p.v
	}
	scheme, host := strings.ToLower(u.Scheme), strings.ToLower(u.Host)
	if h, port, err := net.SplitHostPort(host); err == nil {
		if (scheme == "https" && port == "443") || (scheme == "http" && port == "80") {
			host = h
		}
	}
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	base := scheme + "://" + host + path
	baseString := strings.ToUpper(method) + "&" + enc(base) + "&" + enc(strings.Join(normalized, "&"))
	mac := hmac.New(sha1.New, []byte(enc(c.secret)+"&"+enc(c.tokenSecret)))
	mac.Write([]byte(baseString))
	return oauth, base64.StdEncoding.EncodeToString(mac.Sum(nil)), nil
}

func (c *client) authorization(method, rawURL string) (string, error) {
	if c.cred.bearer != "" {
		return "Bearer " + c.cred.bearer, nil
	}
	n := make([]byte, 16)
	if _, err := rand.Read(n); err != nil {
		return "", err
	}
	oauth, sig, err := sign(method, rawURL, nil, c.cred, hex.EncodeToString(n), strconv.FormatInt(time.Now().Unix(), 10))
	if err != nil {
		return "", err
	}
	oauth["oauth_signature"] = sig
	keys := make([]string, 0, len(oauth))
	for k := range oauth {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = enc(k) + "=\"" + enc(oauth[k]) + "\""
	}
	return "OAuth " + strings.Join(parts, ", "), nil
}

func numeric(s string) bool {
	if s == "" || len(s) > 19 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func loadTargets(path string) ([]target, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []target
	seen := map[string]bool{}
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimSpace(sc.Text())
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 || (fields[0] != "post" && fields[0] != "unretweet") || !numeric(fields[1]) {
			return nil, fmt.Errorf("%s:%d: invalid line; expected 'post <id>' or 'unretweet <source_id>'", path, n)
		}
		t := target{fields[0], fields[1]}
		if !seen[t.key()] {
			seen[t.key()] = true
			out = append(out, t)
		}
	}
	return out, sc.Err()
}

func loadDone(path, header string) (map[string]bool, bool, error) {
	done := map[string]bool{}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return done, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	hasHeader := false
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "# user ") {
			if line != header {
				return nil, false, fmt.Errorf("%s belongs to a different account; use a separate -log file", path)
			}
			hasHeader = true
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Fields(line)
		if len(f) == 3 && (f[0] == "post" || f[0] == "unretweet") && numeric(f[1]) && (f[2] == "success" || f[2] == "not_found") {
			done[f[0]+" "+f[1]] = true
			continue
		}
		return nil, false, fmt.Errorf("%s:%d: unrecognized log entry; check the file before rerunning", path, i+1)
	}
	if len(done) > 0 && !hasHeader {
		return nil, false, fmt.Errorf("%s has no account header; use a separate -log file", path)
	}
	return done, hasHeader, nil
}

type writer struct {
	f *os.File
}

func openAppend(path string) (*writer, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0600)
	if err != nil {
		return nil, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if st.Size() > 0 {
		b := make([]byte, 1)
		if _, err := f.ReadAt(b, st.Size()-1); err != nil {
			f.Close()
			return nil, err
		}
		if b[0] != '\n' {
			if _, err := f.WriteString("\n"); err != nil {
				f.Close()
				return nil, err
			}
		}
	}
	return &writer{f}, nil
}

func (w *writer) write(line string) error {
	if _, err := w.f.WriteString(line + "\n"); err != nil {
		return err
	}
	return w.f.Sync()
}

// rateWait returns how long to wait before retrying a rate-limited endpoint.
func rateWait(h http.Header, now time.Time) time.Duration {
	var wait time.Duration = -1
	if s, err := strconv.ParseInt(strings.TrimSpace(h.Get("X-Rate-Limit-Reset")), 10, 64); err == nil {
		wait = time.Unix(s, 0).Add(5 * time.Second).Sub(now)
	}
	if ra := strings.TrimSpace(h.Get("Retry-After")); ra != "" {
		if s, err := strconv.ParseInt(ra, 10, 64); err == nil && s >= 0 {
			if d := time.Duration(s+5) * time.Second; d > wait {
				wait = d
			}
		}
	}
	if wait == -1 {
		return 15*time.Minute + 5*time.Second
	}
	if wait < 0 {
		// The server says the window has reset; avoid a tight retry loop.
		return time.Second
	}
	return wait
}

func (c *client) wait(d time.Duration) error {
	if d <= 0 {
		return c.ctx.Err()
	}
	fmt.Fprintf(c.out, "Waiting %s for rate limit...\n", d.Round(time.Second))
	return c.sleep(c.ctx, d)
}

func shortBody(b []byte) string {
	s := strings.Join(strings.Fields(string(b)), " ")
	if len(s) > 500 {
		s = s[:500] + "..."
	}
	return s
}

func (c *client) request(method, path, endpoint string) (response, error) {
	tries := 0
	limited := 0
	refreshed := false
	for {
		if err := c.ctx.Err(); err != nil {
			return response{}, err
		}
		if w, ok := c.waits[endpoint]; ok {
			delete(c.waits, endpoint)
			if err := c.wait(time.Until(w)); err != nil {
				return response{}, err
			}
		}
		rawURL := c.base + path
		req, err := http.NewRequestWithContext(c.ctx, method, rawURL, nil)
		if err != nil {
			return response{}, err
		}
		if c.oauth != nil && !c.oauth.expires.IsZero() && time.Until(c.oauth.expires) < time.Minute {
			if err := c.oauth.refresh(); err != nil {
				return response{}, err
			}
		}
		auth, err := c.authorization(method, rawURL)
		if err != nil {
			return response{}, &fatalError{err}
		}
		req.Header.Set("Authorization", auth)
		req.Header.Set("User-Agent", "xdelete/1.0")
		resp, err := c.http.Do(req)
		if err != nil {
			if c.ctx.Err() != nil {
				return response{}, c.ctx.Err()
			}
			tries++
			if tries >= 3 {
				return response{}, fmt.Errorf("network error after %d tries: %v", tries, err)
			}
			fmt.Fprintf(c.out, "Network error (try %d/3): %v\n", tries, err)
			if err := c.sleep(c.ctx, time.Duration(1<<uint(tries-1))*time.Second); err != nil {
				return response{}, err
			}
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		r := response{resp.StatusCode, body}

		switch {
		case resp.StatusCode == http.StatusUnauthorized && c.oauth != nil && c.oauth.refreshToken != "" && !refreshed:
			refreshed = true
			if err := c.oauth.refresh(); err != nil {
				return response{}, err
			}
			continue
		case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
			return r, &fatalError{fmt.Errorf("HTTP %d: wrong or expired keys, or the app lacks Read and Write permission (set permissions first, then regenerate the access token). Stopping. Response: %s", resp.StatusCode, shortBody(body))}
		case resp.StatusCode == http.StatusPaymentRequired:
			return r, &fatalError{fmt.Errorf("HTTP 402: payment required; add credits in the X Developer Console and rerun. Response: %s", shortBody(body))}
		case resp.StatusCode == http.StatusTooManyRequests:
			limited++
			if limited > 10 {
				return r, &fatalError{errors.New("rate limited more than 10 times on the same request; stopping. Rerun later to resume")}
			}
			if err := c.wait(rateWait(resp.Header, time.Now())); err != nil {
				return response{}, err
			}
			continue
		}

		if strings.TrimSpace(resp.Header.Get("X-Rate-Limit-Remaining")) == "0" {
			c.waits[endpoint] = time.Now().Add(rateWait(resp.Header, time.Now()))
		}
		if resp.StatusCode >= 500 || (readErr != nil && resp.StatusCode < 500) {
			tries++
			if tries >= 3 {
				if resp.StatusCode >= 500 {
					return r, fmt.Errorf("HTTP %d after %d tries: %s", resp.StatusCode, tries, shortBody(body))
				}
				return r, fmt.Errorf("reading response after %d tries: %v", tries, readErr)
			}
			fmt.Fprintf(c.out, "Server or read error, HTTP %d (try %d/3); retrying...\n", resp.StatusCode, tries)
			if err := c.sleep(c.ctx, time.Duration(1<<uint(tries-1))*time.Second); err != nil {
				return response{}, err
			}
			continue
		}
		return r, nil
	}
}

type fatalError struct{ err error }

func (e *fatalError) Error() string { return e.err.Error() }
func (e *fatalError) Unwrap() error { return e.err }

func isFatal(err error) bool {
	var f *fatalError
	return errors.As(err, &f) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// confirmed checks that a successful response actually reports the change.
func confirmed(t target, body []byte) error {
	var v struct {
		Data   map[string]json.RawMessage `json:"data"`
		Errors json.RawMessage            `json:"errors"`
		Title  string                     `json:"title"`
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return nil
	}
	if err := json.Unmarshal(body, &v); err != nil {
		return fmt.Errorf("unexpected response: %s", shortBody(body))
	}
	if len(v.Errors) > 0 && string(v.Errors) != "null" && string(v.Errors) != "[]" {
		return fmt.Errorf("API returned errors: %s", shortBody(body))
	}
	if t.kind == "post" {
		if string(v.Data["deleted"]) != "true" {
			return fmt.Errorf("deletion not confirmed: %s", shortBody(body))
		}
	} else if _, ok := v.Data["retweeted"]; !ok {
		return fmt.Errorf("repost removal not confirmed: %s", shortBody(body))
	}
	return nil
}

type config struct {
	dryRun         bool
	ids, log, user string
}

func run(c *client, cfg config) (runErr error) {
	targets, err := loadTargets(cfg.ids)
	if err != nil {
		return err
	}
	me, err := c.request(http.MethodGet, "/2/users/me", "me")
	if err != nil {
		return fmt.Errorf("checking account: %w", err)
	}
	if me.status != http.StatusOK {
		return fmt.Errorf("checking account: HTTP %d: %s", me.status, shortBody(me.body))
	}
	var who struct {
		Data struct {
			ID       string `json:"id"`
			Username string `json:"username"`
		} `json:"data"`
	}
	if err := json.Unmarshal(me.body, &who); err != nil {
		return fmt.Errorf("checking account: invalid response: %w", err)
	}
	want := strings.TrimPrefix(cfg.user, "@")
	if !numeric(who.Data.ID) || who.Data.Username == "" {
		return errors.New("checking account: response has no user id or username")
	}
	if !strings.EqualFold(who.Data.Username, want) {
		return fmt.Errorf("authenticated as @%s, expected @%s; aborting", who.Data.Username, want)
	}
	fmt.Fprintf(c.out, "Account: @%s (id %s)\n", who.Data.Username, who.Data.ID)

	header := "# user " + who.Data.ID
	done, hasHeader, err := loadDone(cfg.log, header)
	if err != nil {
		return err
	}
	var doneLog, failLog *writer
	if !cfg.dryRun {
		doneLog, err = openAppend(cfg.log)
		if err != nil {
			return err
		}
		defer doneLog.f.Close()
		if !hasHeader {
			if err := doneLog.write(header); err != nil {
				return err
			}
		}
	} else {
		fmt.Fprintln(c.out, "DRY RUN: no posts will be deleted and no reposts removed. Use -dry-run=false to execute.")
	}
	defer func() {
		if failLog != nil {
			failLog.f.Close()
		}
	}()

	failedPath := cfg.log + ".failed"
	deleted, unretweeted, gone, skipped, failed, planned := 0, 0, 0, 0, 0, 0
	defer func() {
		fmt.Fprintf(c.out, "\nSummary: total %d, deleted %d, unreposted %d, already gone %d, skipped (previously done) %d, failed %d", len(targets), deleted, unretweeted, gone, skipped, failed)
		if cfg.dryRun {
			fmt.Fprintf(c.out, ", would remove %d", planned)
		} else {
			fmt.Fprintf(c.out, ", not processed %d", len(targets)-deleted-unretweeted-gone-skipped-failed)
		}
		fmt.Fprintln(c.out)
		if failed > 0 {
			fmt.Fprintf(c.out, "Failures are in %s; rerun to retry them.\n", failedPath)
		}
	}()

	recordFailure := func(t target, cause error) error {
		failed++
		if failLog == nil {
			var err error
			failLog, err = openAppend(failedPath)
			if err != nil {
				return err
			}
		}
		return failLog.write(fmt.Sprintf("%s %s %s", time.Now().Format(time.RFC3339), t.key(), strings.Join(strings.Fields(cause.Error()), " ")))
	}

	for i, t := range targets {
		if err := c.ctx.Err(); err != nil {
			return err
		}
		prefix := fmt.Sprintf("[%d/%d]", i+1, len(targets))
		if done[t.key()] {
			skipped++
			continue
		}
		if cfg.dryRun {
			planned++
			if t.kind == "post" {
				fmt.Fprintf(c.out, "%s would delete %s\n", prefix, t.id)
			} else {
				fmt.Fprintf(c.out, "%s would unretweet %s\n", prefix, t.id)
			}
			continue
		}
		path := "/2/tweets/" + t.id
		if t.kind == "unretweet" {
			path = "/2/users/" + who.Data.ID + "/retweets/" + t.id
		}
		r, err := c.request(http.MethodDelete, path, t.kind)
		if err != nil && isFatal(err) {
			return err
		}
		status := "success"
		if err == nil {
			if r.status == http.StatusNotFound {
				status = "not_found"
			} else if r.status >= 200 && r.status < 300 {
				err = confirmed(t, r.body)
			} else {
				err = fmt.Errorf("HTTP %d: %s", r.status, shortBody(r.body))
			}
		}
		if err != nil {
			fmt.Fprintf(c.out, "%s failed %s: %v\n", prefix, t.key(), err)
			if e := recordFailure(t, err); e != nil {
				return fmt.Errorf("writing failure log: %w", e)
			}
			continue
		}
		if status == "not_found" {
			gone++
			fmt.Fprintf(c.out, "%s already gone %s\n", prefix, t.id)
		} else if t.kind == "post" {
			deleted++
			fmt.Fprintf(c.out, "%s deleted %s\n", prefix, t.id)
		} else {
			unretweeted++
			fmt.Fprintf(c.out, "%s unreposted %s\n", prefix, t.id)
		}
		if err := doneLog.write(t.key() + " " + status); err != nil {
			return fmt.Errorf("could not record %s in %s; stopping: %w", t.key(), cfg.log, err)
		}
		done[t.key()] = true
	}
	if failed > 0 {
		return fmt.Errorf("%d requests failed", failed)
	}
	return nil
}

func loadCredentials() (credentials, error) {
	get := func(k string) string { return strings.TrimSpace(os.Getenv(k)) }
	if b := get("X_OAUTH2_TOKEN"); b != "" {
		return credentials{bearer: b}, nil
	}
	c := credentials{
		key:         get("X_API_KEY"),
		secret:      get("X_API_SECRET"),
		token:       get("X_ACCESS_TOKEN"),
		tokenSecret: get("X_ACCESS_SECRET"),
	}
	var missing []string
	for _, k := range []string{"X_API_KEY", "X_API_SECRET", "X_ACCESS_TOKEN", "X_ACCESS_SECRET"} {
		if get(k) == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		return c, fmt.Errorf("missing environment variables: %s", strings.Join(missing, ", "))
	}
	return c, nil
}

func sleepContext(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func main() {
	var cfg config
	flag.BoolVar(&cfg.dryRun, "dry-run", true, "show what would happen; use -dry-run=false to delete")
	flag.StringVar(&cfg.ids, "ids", "ids.txt", "file listing targets")
	flag.StringVar(&cfg.log, "log", "done.log", "log of completed targets, used to resume")
	flag.StringVar(&cfg.user, "user", "sub0x_", "required X username")
	var useOAuth2 bool
	flag.BoolVar(&useOAuth2, "oauth2", false, "sign in through X using OAuth 2.0 and X_CLIENT_ID")
	flag.Parse()
	if flag.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "unexpected arguments:", strings.Join(flag.Args(), " "))
		os.Exit(2)
	}
	same, err := sameFile(cfg.ids, cfg.log)
	if err != nil || same {
		fmt.Fprintln(os.Stderr, "error: -ids and -log must be different files")
		os.Exit(2)
	}
	var cred credentials
	if !useOAuth2 {
		cred, err = loadCredentials()
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(2)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	c := &client{
		base:  "https://api.x.com",
		cred:  cred,
		http:  &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		out:   os.Stdout,
		sleep: sleepContext,
		ctx:   ctx,
		waits: map[string]time.Time{},
	}
	if useOAuth2 {
		err := signOAuth(c, cfg)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			stop()
			os.Exit(1)
		}
	}
	if err := run(c, cfg); err != nil {
		if errors.Is(err, context.Canceled) {
			fmt.Fprintln(os.Stderr, "Interrupted. Rerun the same command to resume.")
		} else {
			fmt.Fprintln(os.Stderr, "error:", err)
		}
		os.Exit(1)
	}
}

func sameFile(a, b string) (bool, error) {
	aa, err := filepath.Abs(a)
	if err != nil {
		return false, err
	}
	bb, err := filepath.Abs(b)
	if err != nil {
		return false, err
	}
	if aa == bb {
		return true, nil
	}
	if sa, err := os.Stat(a); err == nil {
		if sb, err := os.Stat(b); err == nil && os.SameFile(sa, sb) {
			return true, nil
		}
	}
	return false, nil
}
