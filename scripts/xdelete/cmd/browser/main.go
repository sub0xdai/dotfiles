package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	targetCountMax     = 10000
	targetsPlaceholder = "\"__XDELETE_TARGETS_JSON__\""
	userPlaceholder    = "__XDELETE_USER__"
	lineWidthSoftMax   = 92
)

type ErrorKind string

const (
	ErrInvalidArgs    ErrorKind = "INVALID_ARGS"
	ErrReadFailed     ErrorKind = "READ_FAILED"
	ErrInvalidTarget  ErrorKind = "INVALID_TARGET"
	ErrCapacityLimit  ErrorKind = "CAPACITY_LIMIT"
	ErrTemplateBroken ErrorKind = "TEMPLATE_BROKEN"
	ErrWriteFailed    ErrorKind = "WRITE_FAILED"
)

type GenError struct {
	Kind    ErrorKind
	Message string
	Cause   error
}

func (e *GenError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Kind, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s] %s", e.Kind, e.Message)
}

func (e *GenError) Unwrap() error { return e.Cause }

type TargetKind string

const (
	TargetPost      TargetKind = "post"
	TargetUnretweet TargetKind = "unretweet"
)

type Target struct {
	Kind TargetKind `json:"kind"`
	ID   string     `json:"id"`
}

func assert(condition bool, message string) {
	if !condition {
		panic("assertion failed: " + message)
	}
}

func isNumericID(s string) bool {
	if len(s) == 0 || len(s) > 19 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func parseTargetLine(line string, lineNum int, path string) (Target, bool, error) {
	trimmed := strings.TrimSpace(line)
	if idx := strings.IndexByte(trimmed, '#'); idx >= 0 {
		trimmed = strings.TrimSpace(trimmed[:idx])
	}
	if trimmed == "" {
		return Target{}, false, nil
	}
	fields := strings.Fields(trimmed)
	if len(fields) != 2 {
		return Target{}, false, &GenError{
			Kind:    ErrInvalidTarget,
			Message: fmt.Sprintf("%s:%d: expected two fields", path, lineNum),
		}
	}
	var kind TargetKind
	switch fields[0] {
	case string(TargetPost):
		kind = TargetPost
	case string(TargetUnretweet):
		kind = TargetUnretweet
	default:
		return Target{}, false, &GenError{
			Kind:    ErrInvalidTarget,
			Message: fmt.Sprintf("%s:%d: unknown kind %q", path, lineNum, fields[0]),
		}
	}
	if !isNumericID(fields[1]) {
		return Target{}, false, &GenError{
			Kind:    ErrInvalidTarget,
			Message: fmt.Sprintf("%s:%d: non-numeric id %q", path, lineNum, fields[1]),
		}
	}
	return Target{Kind: kind, ID: fields[1]}, true, nil
}

func loadTargets(path string) ([]Target, error) {
	assert(path != "", "ids path must be non-empty")
	assert(targetCountMax > 0, "target capacity must be positive")
	f, err := os.Open(path)
	if err != nil {
		return nil, &GenError{Kind: ErrReadFailed, Message: "open ids file", Cause: err}
	}
	defer f.Close()
	targets := make([]Target, 0, 512)
	seen := make(map[string]struct{}, 512)
	sc := bufio.NewScanner(f)
	lineNum := 0
	for sc.Scan() {
		lineNum++
		if lineNum > targetCountMax*2 {
			return nil, &GenError{Kind: ErrCapacityLimit, Message: "ids file exceeds line cap"}
		}
		t, ok, parseErr := parseTargetLine(sc.Text(), lineNum, path)
		if parseErr != nil {
			return nil, parseErr
		}
		if !ok {
			continue
		}
		key := string(t.Kind) + " " + t.ID
		if _, dup := seen[key]; dup {
			continue
		}
		if len(targets) >= targetCountMax {
			return nil, &GenError{Kind: ErrCapacityLimit, Message: "targets exceed max cap"}
		}
		seen[key] = struct{}{}
		targets = append(targets, t)
	}
	if err := sc.Err(); err != nil {
		return nil, &GenError{Kind: ErrReadFailed, Message: "scan ids file", Cause: err}
	}
	assert(len(targets) <= targetCountMax, "loaded targets exceeded max cap")
	return targets, nil
}

func formatTargetsJSON(targets []Target) (string, error) {
	assert(len(targets) <= targetCountMax, "targets exceeded cap")
	var buf strings.Builder
	buf.WriteString("[\n")
	for i, t := range targets {
		raw, err := json.Marshal(t)
		if err != nil {
			return "", &GenError{Kind: ErrWriteFailed, Message: "marshal target", Cause: err}
		}
		line := "    " + string(raw)
		if i+1 < len(targets) {
			line += ","
		}
		assert(len(line) <= lineWidthSoftMax, "formatted target line exceeded width")
		buf.WriteString(line)
		buf.WriteByte('\n')
	}
	buf.WriteString("  ]")
	return buf.String(), nil
}

func sanitizeUser(raw string) (string, error) {
	clean := strings.TrimPrefix(strings.TrimSpace(raw), "@")
	if len(clean) == 0 || len(clean) > 32 {
		return "", &GenError{Kind: ErrInvalidArgs, Message: "invalid username length"}
	}
	for i := 0; i < len(clean); i++ {
		c := clean[i]
		isLetter := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if !isLetter && !isDigit && c != '_' {
			return "", &GenError{Kind: ErrInvalidArgs, Message: "invalid username character"}
		}
	}
	return clean, nil
}

func renderScript(templateSrc string, user string, targets []Target) ([]byte, error) {
	assert(templateSrc != "", "template source must be non-empty")
	assert(user != "", "user must be non-empty")
	if !strings.Contains(templateSrc, targetsPlaceholder) {
		return nil, &GenError{Kind: ErrTemplateBroken, Message: "missing targets placeholder"}
	}
	if !strings.Contains(templateSrc, userPlaceholder) {
		return nil, &GenError{Kind: ErrTemplateBroken, Message: "missing user placeholder"}
	}
	targetsJSON, err := formatTargetsJSON(targets)
	if err != nil {
		return nil, err
	}
	out := strings.Replace(templateSrc, userPlaceholder, user, 1)
	out = strings.Replace(out, targetsPlaceholder, targetsJSON, 1)
	assert(!strings.Contains(out, targetsPlaceholder), "targets placeholder remained in output")
	assert(!strings.Contains(out, userPlaceholder), "user placeholder remained in output")
	return []byte(out), nil
}

func writeAndVerify(path string, content []byte) error {
	assert(path != "", "output path must be non-empty")
	assert(len(content) > 0, "output content must be non-empty")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return &GenError{Kind: ErrWriteFailed, Message: "create output dir", Cause: err}
	}
	if err := os.WriteFile(path, content, 0644); err != nil {
		return &GenError{Kind: ErrWriteFailed, Message: "write output script", Cause: err}
	}
	readBack, err := os.ReadFile(path)
	if err != nil {
		return &GenError{Kind: ErrWriteFailed, Message: "verify output script", Cause: err}
	}
	assert(bytes.Equal(readBack, content), "written output script did not match bytes read back")
	return nil
}

func generate(idsPath, templatePath, outPath, rawUser string) (int, error) {
	user, err := sanitizeUser(rawUser)
	if err != nil {
		return 0, err
	}
	targets, err := loadTargets(idsPath)
	if err != nil {
		return 0, err
	}
	if len(targets) == 0 {
		return 0, &GenError{Kind: ErrInvalidTarget, Message: "no targets found in ids file"}
	}
	tplBytes, err := os.ReadFile(templatePath)
	if err != nil {
		return 0, &GenError{Kind: ErrReadFailed, Message: "read template file", Cause: err}
	}
	rendered, err := renderScript(string(tplBytes), user, targets)
	if err != nil {
		return 0, err
	}
	if err := writeAndVerify(outPath, rendered); err != nil {
		return 0, err
	}
	return len(targets), nil
}

func main() {
	idsPath := flag.String("ids", "ids.txt", "path to ids.txt")
	templatePath := flag.String(
		"template",
		filepath.Join("cmd", "browser", "browser_template.js"),
		"path to JS template",
	)
	outPath := flag.String("out", "xdelete-browser.js", "output browser JS file")
	user := flag.String("user", "sub0x_", "required X username")
	flag.Parse()
	if flag.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "unexpected arguments")
		os.Exit(2)
	}
	count, err := generate(*idsPath, *templatePath, *outPath, *user)
	if err != nil {
		var ge *GenError
		if errors.As(err, &ge) {
			fmt.Fprintln(os.Stderr, ge.Error())
		} else {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}
	fmt.Printf("Generated %s with %d targets for @%s\n", *outPath, count, *user)
}
