package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultThreshold  = 0.75
	defaultMargin     = 0.15
	defaultBatchLines = 40
	defaultBatchBytes = 64 * 1024
	defaultLineBytes  = 4 * 1024
	defaultCooldown   = 600
	defaultPerHour    = 3
	defaultSince      = 15 * time.Minute
	defaultSettle     = 300 * time.Second
	defaultWindow     = 20 * time.Second
	responseTimeout   = 60 * time.Second
	recordLimit       = 2000
	rpcQueue          = 4096
)

const defaultInstructions = "Does this system log excerpt describe an error, crash or failure " +
	"that needs an agent to investigate it? Answer yes for real faults. Answer no for " +
	"routine warnings, deprecation notices and expected noise."

type config struct {
	directory    string
	source       string
	file         string
	unit         string
	priority     string
	since        time.Duration
	stream       bool
	once         bool
	threshold    float64
	margin       float64
	instructions string
	batchLines   int
	batchBytes   int
	window       time.Duration
	dedupe       time.Duration
	cooldown     time.Duration
	perHour      int
	dryRun       bool
	quiet        bool
	selftest     bool
	stub         bool
	jev          string
	pi           string
	model        string
	sessionDir   string
	settle       time.Duration
}

func defaults() config {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	state := filepath.Join(home, ".local", "state", "jev-trigger")
	return config{
		directory:    state,
		source:       "journal",
		priority:     "err",
		since:        defaultSince,
		stream:       true,
		threshold:    defaultThreshold,
		margin:       defaultMargin,
		instructions: defaultInstructions,
		batchLines:   defaultBatchLines,
		batchBytes:   defaultBatchBytes,
		window:       defaultWindow,
		dedupe:       time.Hour,
		cooldown:     defaultCooldown * time.Second,
		perHour:      defaultPerHour,
		jev:          filepath.Join(home, "dotfiles", "scripts", "jev.sh"),
		pi:           "pi",
		settle:       defaultSettle,
	}
}

func parseConfig(args []string) (config, error) {
	cfg := defaults()
	flags := flag.NewFlagSet("jev-trigger", flag.ContinueOnError)
	flags.StringVar(&cfg.directory, "state-dir", cfg.directory, "operational state directory")
	flags.StringVar(&cfg.source, "source", cfg.source, "journal or file")
	flags.StringVar(&cfg.file, "file", "", "log file to read when -source file")
	flags.StringVar(&cfg.unit, "unit", "", "journalctl unit filter")
	flags.StringVar(&cfg.priority, "priority", cfg.priority, "priority ceiling, err by default")
	flags.DurationVar(&cfg.since, "since", cfg.since, "initial journal window")
	flags.BoolVar(&cfg.stream, "stream", true, "follow the journal")
	flags.BoolVar(&cfg.once, "once", false, "read one window and exit")
	flags.Float64Var(&cfg.threshold, "threshold", cfg.threshold, "noul band threshold")
	flags.Float64Var(&cfg.margin, "margin", cfg.margin, "half-width of the uncertain band")
	flags.StringVar(&cfg.instructions, "instructions", cfg.instructions, "classifier instruction text")
	flags.IntVar(&cfg.batchLines, "batch-lines", cfg.batchLines, "lines per classification call")
	flags.IntVar(&cfg.batchBytes, "batch-bytes", cfg.batchBytes, "bytes per classification call")
	flags.DurationVar(&cfg.window, "batch-window", cfg.window, "flush a partial batch after this long")
	flags.DurationVar(&cfg.dedupe, "dedupe-window", cfg.dedupe, "how long a fingerprint stays known")
	flags.DurationVar(&cfg.cooldown, "cooldown", cfg.cooldown, "minimum gap between triggers")
	flags.IntVar(&cfg.perHour, "max-per-hour", cfg.perHour, "trigger cap per hour")
	flags.BoolVar(&cfg.dryRun, "dry-run", false, "classify but start no session")
	flags.BoolVar(&cfg.quiet, "quiet", false, "print only triggers and errors")
	flags.BoolVar(&cfg.selftest, "selftest", false, "run the built-in checks and exit")
	flags.BoolVar(&cfg.stub, "stub", false, "use jev.sh --stub, the offline judge")
	flags.StringVar(&cfg.jev, "jev", cfg.jev, "path to jev.sh")
	flags.StringVar(&cfg.pi, "pi", cfg.pi, "pi executable")
	flags.StringVar(&cfg.model, "model", "", "model for the triggered session")
	flags.StringVar(&cfg.sessionDir, "session-dir", "", "RPC session directory")
	flags.DurationVar(&cfg.settle, "settle-timeout", cfg.settle, "how long to wait for agent_settled")
	if err := flags.Parse(args); err != nil {
		return cfg, err
	}
	return validateConfig(cfg)
}

func validateConfig(cfg config) (config, error) {
	if cfg.source != "journal" && cfg.source != "file" {
		return cfg, errors.New("source must be journal or file")
	}
	if cfg.sessionDir == "" {
		cfg.sessionDir = filepath.Join(cfg.directory, "sessions")
	}
	if cfg.source == "file" && cfg.file == "" {
		return cfg, errors.New("-source file needs -file")
	}
	if cfg.batchLines < 1 || cfg.batchBytes < 256 {
		return cfg, errors.New("batch sizes are too small")
	}
	if cfg.window <= 0 {
		return cfg, errors.New("batch-window must be positive")
	}
	if cfg.settle <= 0 {
		return cfg, errors.New("settle-timeout must be positive")
	}
	if cfg.once {
		cfg.stream = false
	}
	return cfg, nil
}

type journalEntry struct {
	Message   json.RawMessage `json:"MESSAGE"`
	Priority  string          `json:"PRIORITY"`
	Unit      string          `json:"_SYSTEMD_UNIT"`
	Ident     string          `json:"SYSLOG_IDENTIFIER"`
	Timestamp string          `json:"__REALTIME_TIMESTAMP"`
}

type logLine struct {
	Source   string
	Priority string
	Text     string
	At       time.Time
}

func decodeMessage(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return text
	}
	var octets []int
	if err := json.Unmarshal(raw, &octets); err != nil {
		return ""
	}
	buffer := make([]byte, 0, len(octets))
	for _, value := range octets {
		if value >= 0 && value < 256 {
			buffer = append(buffer, byte(value))
		}
	}
	return string(buffer)
}

func parseJournalLine(line []byte) (logLine, bool) {
	var entry journalEntry
	if err := json.Unmarshal(line, &entry); err != nil {
		return logLine{}, false
	}
	text := decodeMessage(entry.Message)
	if strings.TrimSpace(text) == "" {
		return logLine{}, false
	}
	source := entry.Unit
	if source == "" {
		source = entry.Ident
	}
	at := time.Now()
	if micros, err := strconv.ParseInt(entry.Timestamp, 10, 64); err == nil {
		at = time.Unix(0, micros*1000)
	}
	return logLine{Source: source, Priority: entry.Priority, Text: text, At: at}, true
}

var secretPatterns = []struct {
	re   *regexp.Regexp
	with string
}{
	{
		regexp.MustCompile(`(?i)\b(sk-ant-[A-Za-z0-9_-]{6,}|sk-[A-Za-z0-9]{16,})`),
		"[REDACTED-KEY]",
	},
	{
		regexp.MustCompile(`(?i)\b(ghp_[A-Za-z0-9]{16,}|gho_[A-Za-z0-9]{16,})`),
		"[REDACTED-KEY]",
	},
	{
		regexp.MustCompile(`\b(AKIA[0-9A-Z]{12,}|AIza[0-9A-Za-z_-]{16,})\b`),
		"[REDACTED-KEY]",
	},
	{
		regexp.MustCompile(`(?i)\b(bearer|basic)\s+[A-Za-z0-9._~+/=-]{8,}`),
		"$1 [REDACTED]",
	},
	{
		regexp.MustCompile(`(?i)\b(password|passwd|pwd|secret|token|api[_-]?key)\b\s*[=:]\s*[^\s[]\S*`),
		"$1=[REDACTED]",
	},
	{
		regexp.MustCompile(`(?i)\b(mongodb|postgres|postgresql|mysql|redis)://[^\s"']+`),
		"[REDACTED-URL]",
	},
}

func redact(text string) (string, int) {
	redactions := 0
	for _, pattern := range secretPatterns {
		if !pattern.re.MatchString(text) {
			continue
		}
		text = pattern.re.ReplaceAllString(text, pattern.with)
		redactions++
	}
	return text, redactions
}

func clampLine(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	return text[:limit] + "...[TRUNCATED]"
}

func render(line logLine, limit int) string {
	priority := line.Priority
	if priority == "" {
		priority = "?"
	}
	source := line.Source
	if source == "" {
		source = "unknown"
	}
	cleaned, _ := redact(line.Text)
	return fmt.Sprintf("[%s p%s] %s", source, priority, clampLine(cleaned, limit))
}

type deduper struct {
	window time.Duration
	seen   map[string]time.Time
}

func newDeduper(window time.Duration) *deduper {
	return &deduper{window: window, seen: map[string]time.Time{}}
}

func (d *deduper) fresh(line logLine) bool {
	sum := sha256.Sum256([]byte(line.Source + "\x00" + line.Text))
	key := hex.EncodeToString(sum[:8])
	now := time.Now()
	if at, ok := d.seen[key]; ok && now.Sub(at) < d.window {
		return false
	}
	d.seen[key] = now
	if len(d.seen) > 20000 {
		for name, at := range d.seen {
			if now.Sub(at) > d.window {
				delete(d.seen, name)
			}
		}
	}
	return true
}

type batcher struct {
	maxLines int
	maxBytes int
	lines    []string
	bytes    int
}

func (b *batcher) add(text string) bool {
	if len(b.lines) >= b.maxLines || (b.bytes+len(text) > b.maxBytes && len(b.lines) > 0) {
		return false
	}
	b.lines = append(b.lines, text)
	b.bytes += len(text)
	return true
}

func (b *batcher) take() string {
	if len(b.lines) == 0 {
		return ""
	}
	text := strings.Join(b.lines, "\n")
	b.lines = b.lines[:0]
	b.bytes = 0
	return text
}

type jevVerdict struct {
	Type      string  `json:"type"`
	Noul      float64 `json:"noul"`
	Threshold float64 `json:"threshold"`
	Margin    float64 `json:"margin"`
	Band      string  `json:"band"`
}

type jevResponse struct {
	SchemaVersion string                `json:"schema_version"`
	Status        string                `json:"status"`
	Model         string                `json:"model"`
	Verdicts      map[string]jevVerdict `json:"verdicts"`
	Answers       json.RawMessage       `json:"answers"`
	Error         json.RawMessage       `json:"error"`
}

func buildSpec(cfg config, state string) ([]byte, error) {
	question := map[string]any{
		"type":         "noul",
		"instructions": cfg.instructions,
		"criteria":     map[string]any{},
	}
	body := map[string]any{"state": state, "model": "", "questions": map[string]any{"q1": question}}
	return json.Marshal(body)
}

func classify(cfg config, state string) (jevVerdict, error) {
	spec, err := buildSpec(cfg, state)
	if err != nil {
		return jevVerdict{}, err
	}
	args := []string{"--spec", "-", "--threshold", fmt.Sprintf("%g", cfg.threshold),
		"--uncertainty-margin", fmt.Sprintf("%g", cfg.margin), "--no-pace", "--timeout", "30"}
	if cfg.stub {
		args = append(args, "--stub")
	}
	command := exec.Command(cfg.jev, args...)
	command.Stdin = bytes.NewReader(spec)
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil && stdout.Len() == 0 {
		return jevVerdict{}, fmt.Errorf("jev.sh failed: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	var response jevResponse
	if err := json.Unmarshal(stdout.Bytes(), &response); err != nil {
		return jevVerdict{}, fmt.Errorf("jev.sh output is not JSON: %w", err)
	}
	if response.Status != "ok" {
		detail := strings.TrimSpace(stdout.String())
		return jevVerdict{}, fmt.Errorf("jev.sh status %q: %s", response.Status, detail)
	}
	verdict, ok := response.Verdicts["q1"]
	if !ok {
		return jevVerdict{}, errors.New("jev.sh returned no verdict for q1")
	}
	if verdict.Band != "yes" && verdict.Band != "no" && verdict.Band != "uncertain" {
		return jevVerdict{}, fmt.Errorf("jev.sh band %q is not a known band", verdict.Band)
	}
	return verdict, nil
}

type triggerRecord struct {
	At          string  `json:"at"`
	Band        string  `json:"band"`
	Noul        float64 `json:"noul"`
	Threshold   float64 `json:"threshold"`
	Margin      float64 `json:"margin"`
	BatchLines  int     `json:"batch_lines"`
	Fingerprint string  `json:"fingerprint"`
	SessionID   string  `json:"session_id,omitempty"`
	SessionFile string  `json:"session_file,omitempty"`
	Prompt      string  `json:"prompt,omitempty"`
	Outcome     string  `json:"outcome"`
	Detail      string  `json:"detail,omitempty"`
}

func (cfg config) path(name string) string {
	return filepath.Join(cfg.directory, name)
}

func appendRecord(path string, record triggerRecord) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	line, err := json.Marshal(record)
	if err != nil {
		return err
	}
	handle, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer handle.Close()
	if _, err := handle.Write(append(line, '\n')); err != nil {
		return err
	}
	return handle.Sync()
}

func readRecords(path string) ([]triggerRecord, error) {
	handle, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer handle.Close()
	scanner := bufio.NewScanner(handle)
	scanner.Buffer(make([]byte, 0, 64*1024), 1<<20)
	records := []triggerRecord{}
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var record triggerRecord
		if err := json.Unmarshal(line, &record); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		records = append(records, record)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(records) > recordLimit {
		records = records[len(records)-recordLimit:]
	}
	return records, nil
}

func lastTriggered(records []triggerRecord) time.Time {
	newest := time.Time{}
	for _, record := range records {
		if record.Outcome != "started" {
			continue
		}
		at, err := time.Parse(time.RFC3339, record.At)
		if err != nil {
			continue
		}
		if at.After(newest) {
			newest = at
		}
	}
	return newest
}

func countSince(records []triggerRecord, cutoff time.Time) int {
	count := 0
	for _, record := range records {
		if record.Outcome != "started" {
			continue
		}
		at, err := time.Parse(time.RFC3339, record.At)
		if err != nil {
			continue
		}
		if at.After(cutoff) {
			count++
		}
	}
	return count
}

type gateDecision struct {
	allow  bool
	reason string
}

func gate(cfg config, records []triggerRecord, now time.Time) gateDecision {
	if _, err := os.Stat(cfg.path("DISABLED")); err == nil {
		return gateDecision{false, "kill switch present"}
	}
	if newest := lastTriggered(records); !newest.IsZero() {
		if wait := cfg.cooldown - now.Sub(newest); wait > 0 {
			return gateDecision{false, fmt.Sprintf("cooldown, %s left", wait.Round(time.Second))}
		}
	}
	if count := countSince(records, now.Add(-time.Hour)); count >= cfg.perHour {
		return gateDecision{false, fmt.Sprintf("hourly cap reached (%d)", count)}
	}
	return gateDecision{true, ""}
}

type rpcClient struct {
	process *exec.Cmd
	stdin   io.WriteCloser
	lines   chan []byte
	reader  *bufio.Reader
	mu      sync.Mutex
	seq     int
}

func startRPC(cfg config) (*rpcClient, error) {
	args := []string{"--mode", "rpc", "--session-dir", cfg.sessionDir}
	if cfg.model != "" {
		args = append(args, "--model", cfg.model)
	}
	if err := os.MkdirAll(cfg.sessionDir, 0o700); err != nil {
		return nil, err
	}
	command := exec.Command(cfg.pi, args...)
	stdin, err := command.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := command.StdoutPipe()
	if err != nil {
		return nil, err
	}
	command.Stderr = os.Stderr
	if err := command.Start(); err != nil {
		return nil, err
	}
	client := &rpcClient{process: command, stdin: stdin, lines: make(chan []byte, rpcQueue)}
	client.reader = bufio.NewReaderSize(stdout, 1<<16)
	go client.pump()
	return client, nil
}

func (c *rpcClient) pump() {
	defer close(c.lines)
	for {
		line, err := c.reader.ReadBytes('\n')
		if len(line) > 0 {
			trimmed := bytes.TrimRight(line, "\r\n")
			if len(trimmed) > 0 {
				c.lines <- trimmed
			}
		}
		if err != nil {
			return
		}
	}
}

func (c *rpcClient) command(request map[string]any) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.seq++
	id := fmt.Sprintf("jev-%d", c.seq)
	request["id"] = id
	payload, err := json.Marshal(request)
	if err != nil {
		return "", err
	}
	if _, err := c.stdin.Write(append(payload, '\n')); err != nil {
		return "", err
	}
	return id, nil
}

func (c *rpcClient) await(id string, timeout time.Duration) (map[string]any, error) {
	deadline := time.After(timeout)
	for {
		select {
		case line, ok := <-c.lines:
			if !ok {
				return nil, errors.New("rpc process ended")
			}
			var record map[string]any
			if err := json.Unmarshal(line, &record); err != nil {
				continue
			}
			if record["type"] == "response" && record["id"] == id {
				success, _ := record["success"].(bool)
				if !success {
					return record, fmt.Errorf("rpc command failed: %s", string(line))
				}
				return record, nil
			}
		case <-deadline:
			return nil, fmt.Errorf("rpc timeout waiting for %s", id)
		}
	}
}

func (c *rpcClient) awaitEvent(name string, timeout time.Duration) error {
	deadline := time.After(timeout)
	for {
		select {
		case line, ok := <-c.lines:
			if !ok {
				return errors.New("rpc process ended")
			}
			var record map[string]any
			if err := json.Unmarshal(line, &record); err != nil {
				continue
			}
			if record["type"] == name {
				return nil
			}
		case <-deadline:
			return fmt.Errorf("rpc timeout waiting for %s", name)
		}
	}
}

func (c *rpcClient) state() (map[string]any, error) {
	id, err := c.command(map[string]any{"type": "get_state"})
	if err != nil {
		return nil, err
	}
	record, err := c.await(id, responseTimeout)
	if err != nil {
		return nil, err
	}
	data, _ := record["data"].(map[string]any)
	if data == nil {
		return map[string]any{}, nil
	}
	return data, nil
}

func (c *rpcClient) sessionReference() (string, string) {
	data, err := c.state()
	if err != nil {
		return "", ""
	}
	id := ""
	if value, ok := data["sessionId"].(string); ok {
		id = value
	}
	file := ""
	if value, ok := data["sessionFile"].(string); ok {
		file = value
	}
	return id, file
}

func (c *rpcClient) close() {
	if c.stdin != nil {
		c.stdin.Close()
	}
	if c.process == nil || c.process.Process == nil {
		return
	}
	done := make(chan struct{})
	go func() {
		c.process.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		c.process.Process.Kill()
	}
}

func openSource(cfg config) (io.ReadCloser, error) {
	if cfg.source == "file" {
		return os.Open(cfg.file)
	}
	args := []string{"--output=json", "--priority=" + cfg.priority}
	if cfg.stream {
		args = append(args, "--follow")
	} else {
		args = append(args, "--since", time.Now().Add(-cfg.since).Format("2006-01-02 15:04:05"))
	}
	if cfg.unit != "" {
		args = append(args, "--unit", cfg.unit)
	}
	command := exec.Command("journalctl", args...)
	stdout, err := command.StdoutPipe()
	if err != nil {
		return nil, err
	}
	command.Stderr = os.Stderr
	if err := command.Start(); err != nil {
		return nil, err
	}
	go func() { command.Wait() }()
	return stdout, nil
}

func fingerprint(state string) string {
	sum := sha256.Sum256([]byte(state))
	return hex.EncodeToString(sum[:8])
}

func buildPrompt(verdict jevVerdict, state string) string {
	const excerptLimit = 4000
	excerpt := state
	if len(excerpt) > excerptLimit {
		excerpt = excerpt[:excerptLimit] + "\n...[truncated]"
	}
	return fmt.Sprintf(
		"A log classifier judged this window an error that needs investigation "+
			"(band=%s, noul=%.3f, threshold=%.2f, margin=%.2f).\n\n"+
			"Find the root cause, state whether it is new, and report in a few lines. "+
			"Secrets were redacted before classification, so do not try to recover them.\n\n"+
			"Log excerpt:\n%s",
		verdict.Band, verdict.Noul, verdict.Threshold, verdict.Margin, excerpt)
}

type engine struct {
	cfg     config
	mu      sync.Mutex
	records []triggerRecord
}

func (e *engine) remember(record triggerRecord) error {
	if err := appendRecord(e.cfg.path("triggers.jsonl"), record); err != nil {
		return err
	}
	e.mu.Lock()
	e.records = append(e.records, record)
	e.mu.Unlock()
	return nil
}

func (e *engine) knownRecords() []triggerRecord {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]triggerRecord(nil), e.records...)
}

func (e *engine) watch(client *rpcClient, sessionID, sessionFile string) {
	defer client.close()
	err := client.awaitEvent("agent_settled", e.cfg.settle)
	record := triggerRecord{
		At:          time.Now().UTC().Format(time.RFC3339),
		SessionID:   sessionID,
		SessionFile: sessionFile,
	}
	if err != nil {
		record.Outcome = "unsettled"
		record.Detail = err.Error()
	} else {
		record.Outcome = "settled"
	}
	if err := e.remember(record); err != nil {
		fmt.Fprintf(os.Stderr, "record failed: %v\n", err)
	}
	if !e.cfg.quiet {
		fmt.Printf("session %s %s\n", sessionID, record.Outcome)
	}
}

func (e *engine) trigger(
	verdict jevVerdict,
	state string,
) (*rpcClient, string, string, string, error) {
	client, err := startRPC(e.cfg)
	if err != nil {
		return nil, "", "", "", err
	}
	sessionID, sessionFile := client.sessionReference()
	prompt := buildPrompt(verdict, state)
	pid, err := client.command(map[string]any{"type": "prompt", "message": prompt})
	if err != nil {
		client.close()
		return nil, sessionID, sessionFile, prompt, err
	}
	if _, err := client.await(pid, responseTimeout); err != nil {
		client.close()
		return nil, sessionID, sessionFile, prompt, err
	}
	return client, sessionID, sessionFile, prompt, nil
}

func (e *engine) batch(state string) error {
	verdict, err := classify(e.cfg, state)
	if err != nil {
		return fmt.Errorf("classify: %w", err)
	}
	lines := strings.Count(state, "\n") + 1
	if !e.cfg.quiet {
		fmt.Printf("classified band=%s noul=%.3f lines=%d\n", verdict.Band, verdict.Noul, lines)
	}
	if verdict.Band != "yes" {
		return nil
	}
	now := time.Now()
	record := triggerRecord{
		At:          now.UTC().Format(time.RFC3339),
		Band:        verdict.Band,
		Noul:        verdict.Noul,
		Threshold:   verdict.Threshold,
		Margin:      verdict.Margin,
		BatchLines:  lines,
		Fingerprint: fingerprint(state),
	}
	decision := gate(e.cfg, e.knownRecords(), now)
	var pending *rpcClient
	if !decision.allow {
		record.Outcome = "suppressed"
		record.Detail = decision.reason
	} else if e.cfg.dryRun {
		record.Outcome = "dry-run"
	} else {
		client, sessionID, sessionFile, prompt, err := e.trigger(verdict, state)
		record.SessionID = sessionID
		record.SessionFile = sessionFile
		record.Prompt = prompt
		if err != nil {
			record.Outcome = "failed"
			record.Detail = err.Error()
		} else {
			record.Outcome = "started"
			pending = client
		}
	}
	if err := e.remember(record); err != nil {
		return err
	}
	if pending != nil {
		go e.watch(pending, record.SessionID, record.SessionFile)
	}
	fmt.Printf("trigger outcome=%s session=%s detail=%s\n",
		record.Outcome, record.SessionID, record.Detail)
	return nil
}

func readLines(stream io.Reader, out chan<- logLine) {
	defer close(out)
	scanner := bufio.NewScanner(stream)
	scanner.Buffer(make([]byte, 0, 1<<20), 8<<20)
	for scanner.Scan() {
		if line, ok := parseJournalLine(scanner.Bytes()); ok {
			out <- line
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "read: %v\n", err)
	}
}

func (e *engine) flush(groups *batcher) {
	remaining := groups.take()
	if remaining == "" {
		return
	}
	if err := e.batch(remaining); err != nil {
		fmt.Fprintf(os.Stderr, "batch failed: %v\n", err)
	}
}

func run(cfg config) error {
	if err := os.MkdirAll(cfg.directory, 0o700); err != nil {
		return err
	}
	records, err := readRecords(cfg.path("triggers.jsonl"))
	if err != nil {
		return err
	}
	stream, err := openSource(cfg)
	if err != nil {
		return err
	}
	defer stream.Close()
	e := &engine{cfg: cfg, records: records}
	seen := newDeduper(cfg.dedupe)
	groups := &batcher{maxLines: cfg.batchLines, maxBytes: cfg.batchBytes}
	lines := make(chan logLine, 1024)
	go readLines(stream, lines)
	ticker := time.NewTicker(cfg.window)
	defer ticker.Stop()
	for {
		select {
		case line, ok := <-lines:
			if !ok {
				e.flush(groups)
				return nil
			}
			if !seen.fresh(line) {
				continue
			}
			rendered := render(line, defaultLineBytes)
			if groups.add(rendered) {
				continue
			}
			e.flush(groups)
			groups.add(rendered)
		case <-ticker.C:
			e.flush(groups)
		}
	}
}

func check(ok bool, format string, args ...any) error {
	if ok {
		return nil
	}
	return fmt.Errorf(format, args...)
}

func testDecode() error {
	if got := decodeMessage(json.RawMessage(`"hello"`)); got != "hello" {
		return fmt.Errorf("string message decoded to %q", got)
	}
	if got := decodeMessage(json.RawMessage(`[104,105,33]`)); got != "hi!" {
		return fmt.Errorf("byte message decoded to %q", got)
	}
	line := []byte(`{"MESSAGE":"boom","PRIORITY":"3","_SYSTEMD_UNIT":"nginx.service",` +
		`"__REALTIME_TIMESTAMP":"1700000000000000"}`)
	parsed, ok := parseJournalLine(line)
	if err := check(ok, "journal line did not parse"); err != nil {
		return err
	}
	if err := check(parsed.Source == "nginx.service", "unit is %q", parsed.Source); err != nil {
		return err
	}
	if err := check(parsed.Priority == "3", "priority is %q", parsed.Priority); err != nil {
		return err
	}
	if err := check(parsed.At.Unix() == 1700000000, "timestamp is %s", parsed.At); err != nil {
		return err
	}
	if _, ok := parseJournalLine([]byte("not json")); ok {
		return errors.New("garbage line parsed")
	}
	return nil
}

func testRedact() error {
	secret := "ghp_ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	text := "auth failed token=" + secret + " password=hunter2 db=postgres://user:pw@db:5432/app"
	cleaned, redactions := redact(text)
	if err := check(redactions >= 3, "only %d patterns matched", redactions); err != nil {
		return err
	}
	for _, leak := range []string{secret, "hunter2", "postgres://user:pw@db:5432/app"} {
		if strings.Contains(cleaned, leak) {
			return fmt.Errorf("redaction left %q in place", leak)
		}
	}
	if !strings.Contains(cleaned, "[REDACTED-KEY]") {
		return fmt.Errorf("key marker missing: %s", cleaned)
	}
	bare, _ := redact("worker started holding " + secret + " in memory")
	if !strings.Contains(bare, "[REDACTED-KEY]") {
		return fmt.Errorf("bare key marker missing: %s", bare)
	}
	long := strings.Repeat("a", 100)
	clamped := clampLine(long, 20)
	if len(clamped) != 20+len("...[TRUNCATED]") {
		return fmt.Errorf("clamp produced %d bytes", len(clamped))
	}
	return nil
}

func testDedupeAndBatch() error {
	seen := newDeduper(time.Hour)
	line := logLine{Source: "u", Text: "same", At: time.Now()}
	if err := check(seen.fresh(line), "first sighting was not fresh"); err != nil {
		return err
	}
	if err := check(!seen.fresh(line), "duplicate was treated as fresh"); err != nil {
		return err
	}
	other := logLine{Source: "u", Text: "different", At: time.Now()}
	if err := check(seen.fresh(other), "different message was not fresh"); err != nil {
		return err
	}
	batch := &batcher{maxLines: 2, maxBytes: 1024}
	if err := check(batch.add("a") && batch.add("b"), "two lines did not fit"); err != nil {
		return err
	}
	if err := check(!batch.add("c"), "third line exceeded maxLines but was accepted"); err != nil {
		return err
	}
	if got := batch.take(); got != "a\nb" {
		return fmt.Errorf("take returned %q", got)
	}
	if err := check(batch.add("d"), "batcher refused a line after take"); err != nil {
		return err
	}
	small := &batcher{maxLines: 10, maxBytes: 8}
	small.add("12345678")
	if small.add("9") {
		return errors.New("byte cap ignored")
	}
	return nil
}

func testGate() error {
	directory, err := os.MkdirTemp("", "jev-gate-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(directory)
	cfg := defaults()
	cfg.directory = directory
	cfg.cooldown = 600 * time.Second
	cfg.perHour = 2
	now := time.Now()
	if decision := gate(cfg, nil, now); !decision.allow {
		return fmt.Errorf("clean state was denied: %s", decision.reason)
	}
	recent := triggerRecord{
		At:      now.Add(-10 * time.Second).UTC().Format(time.RFC3339),
		Outcome: "started",
	}
	if decision := gate(cfg, []triggerRecord{recent}, now); decision.allow {
		return errors.New("cooldown did not block")
	}
	old := triggerRecord{At: now.Add(-2 * time.Hour).UTC().Format(time.RFC3339), Outcome: "started"}
	if decision := gate(cfg, []triggerRecord{old}, now); !decision.allow {
		return fmt.Errorf("old trigger blocked a new one: %s", decision.reason)
	}
	capped := []triggerRecord{recent, recent, recent}
	if decision := gate(cfg, capped, now); decision.allow {
		return errors.New("hourly cap did not block")
	}
	ignored := []triggerRecord{
		{At: recent.At, Outcome: "suppressed"},
		{At: recent.At, Outcome: "dry-run"},
	}
	if decision := gate(cfg, ignored, now); !decision.allow {
		return fmt.Errorf("non-start outcomes counted toward the cap: %s", decision.reason)
	}
	if err := os.WriteFile(filepath.Join(directory, "DISABLED"), []byte(""), 0o600); err != nil {
		return err
	}
	if decision := gate(cfg, nil, now); decision.allow {
		return errors.New("kill switch did not block")
	}
	return nil
}

func testClassify() error {
	base := defaults()
	if _, err := os.Stat(base.jev); err != nil {
		return fmt.Errorf("jev.sh not found at %s", base.jev)
	}
	base.stub = true
	base.threshold = 0.5
	base.margin = 0.1
	cases := []struct {
		length int
		band   string
	}{
		{15, "yes"},
		{13, "no"},
		{14, "uncertain"},
	}
	for _, item := range cases {
		cfg := base
		cfg.instructions = strings.Repeat("x", item.length)
		verdict, err := classify(cfg, "unit=test: something happened")
		if err != nil {
			return fmt.Errorf("stub classify: %w", err)
		}
		if verdict.Band != item.band {
			return fmt.Errorf("instruction length %d gave band %q, want %q (noul=%v)",
				item.length, verdict.Band, item.band, verdict.Noul)
		}
		if verdict.Threshold != 0.5 {
			return fmt.Errorf("threshold %v not passed through", verdict.Threshold)
		}
	}
	return nil
}

func testRecordsAndPrompt() error {
	directory, err := os.MkdirTemp("", "jev-records-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(directory)
	cfg := defaults()
	cfg.directory = directory
	path := cfg.path("triggers.jsonl")
	first := triggerRecord{At: time.Now().UTC().Format(time.RFC3339), Band: "yes", Outcome: "started"}
	if err := appendRecord(path, first); err != nil {
		return err
	}
	second := first
	second.Outcome = "suppressed"
	if err := appendRecord(path, second); err != nil {
		return err
	}
	records, err := readRecords(path)
	if err != nil {
		return err
	}
	if err := check(len(records) == 2, "read %d records, want 2", len(records)); err != nil {
		return err
	}
	if count := countSince(records, time.Now().Add(-time.Hour)); count != 1 {
		return fmt.Errorf("started count is %d, want 1", count)
	}
	if err := check(lastTriggered(records).IsZero() == false, "last trigger not found"); err != nil {
		return err
	}
	prompt := buildPrompt(jevVerdict{Band: "yes", Noul: 0.83}, strings.Repeat("line\n", 3000))
	if len(prompt) >= 5000 {
		return fmt.Errorf("prompt is %d bytes, excerpt was not capped", len(prompt))
	}
	if err := check(strings.Contains(prompt, "band=yes"), "prompt lost the verdict"); err != nil {
		return err
	}
	if err := check(fingerprint("a") != fingerprint("b"), "fingerprint collided"); err != nil {
		return err
	}
	return nil
}

func selfTest() error {
	tests := []struct {
		name string
		run  func() error
	}{
		{"decode", testDecode},
		{"redact", testRedact},
		{"dedupe and batch", testDedupeAndBatch},
		{"trigger gate", testGate},
		{"classify against jev.sh", testClassify},
		{"records and prompt", testRecordsAndPrompt},
	}
	for _, test := range tests {
		if err := test.run(); err != nil {
			return fmt.Errorf("%s: %w", test.name, err)
		}
		fmt.Printf("PASS  %s\n", test.name)
	}
	return nil
}

func main() {
	cfg, err := parseConfig(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if cfg.selftest {
		if err := selfTest(); err != nil {
			fmt.Fprintf(os.Stderr, "selftest FAILED: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("selftest PASS")
		return
	}
	if err := run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
