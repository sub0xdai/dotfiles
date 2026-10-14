package main

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

const (
	copyBuffer   = 1 << 20
	flushEvery   = 256
	defaultKeep  = 3
	defaultMax   = int64(512) << 20
	copyHashSize = 16
)

type recordKind string

const (
	kindRun    recordKind = "run"
	kindHashed recordKind = "hashed"
	kindSkip   recordKind = "skipped"
	kindDone   recordKind = "done"
)

type skipReason string

const (
	skipSymlink    skipReason = "symlink"
	skipNotRegular skipReason = "not_regular"
	skipTooLarge   skipReason = "too_large"
	skipUnreadable skipReason = "unreadable"
	skipVanished   skipReason = "vanished"
)

func knownKinds() []recordKind {
	return []recordKind{kindRun, kindHashed, kindSkip, kindDone}
}

func knownReasons() []skipReason {
	return []skipReason{skipSymlink, skipNotRegular, skipTooLarge, skipUnreadable, skipVanished}
}

type entry interface {
	kind() recordKind
	rel() string
}

type runEntry struct {
	Root       string   `json:"root"`
	StartedAt  string   `json:"started_at"`
	SkipDirs   []string `json:"skip_dirs"`
	SkipSuffix []string `json:"skip_suffix"`
	MaxBytes   int64    `json:"max_bytes"`
}

type hashedEntry struct {
	Path    string `json:"path"`
	Size    int64  `json:"size"`
	MtimeNS int64  `json:"mtime_ns"`
	Sum     string `json:"sha256"`
}

type skippedEntry struct {
	Path   string     `json:"path"`
	Reason skipReason `json:"reason"`
	Detail string     `json:"detail,omitempty"`
}

type doneEntry struct {
	FinishedAt string `json:"finished_at"`
	Files      int    `json:"files"`
	Bytes      int64  `json:"bytes"`
}

func (runEntry) kind() recordKind     { return kindRun }
func (hashedEntry) kind() recordKind  { return kindHashed }
func (skippedEntry) kind() recordKind { return kindSkip }
func (doneEntry) kind() recordKind    { return kindDone }

func (runEntry) rel() string       { return "" }
func (h hashedEntry) rel() string  { return h.Path }
func (s skippedEntry) rel() string { return s.Path }
func (doneEntry) rel() string      { return "" }

type wire struct {
	Kind       recordKind `json:"kind"`
	Root       string     `json:"root,omitempty"`
	StartedAt  string     `json:"started_at,omitempty"`
	SkipDirs   []string   `json:"skip_dirs,omitempty"`
	SkipSuffix []string   `json:"skip_suffix,omitempty"`
	MaxBytes   *int64     `json:"max_bytes,omitempty"`
	Path       string     `json:"path,omitempty"`
	Size       *int64     `json:"size,omitempty"`
	MtimeNS    *int64     `json:"mtime_ns,omitempty"`
	Sum        string     `json:"sha256,omitempty"`
	Reason     skipReason `json:"reason,omitempty"`
	Detail     string     `json:"detail,omitempty"`
	FinishedAt string     `json:"finished_at,omitempty"`
	Files      *int       `json:"files,omitempty"`
	Bytes      *int64     `json:"bytes,omitempty"`
}

func contains[T comparable](list []T, want T) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

func decode(line []byte) (entry, error) {
	var w wire
	dec := json.NewDecoder(strings.NewReader(string(line)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&w); err != nil {
		return nil, fmt.Errorf("record does not parse: %w", err)
	}
	if !contains(knownKinds(), w.Kind) {
		return nil, fmt.Errorf("unknown record kind %q", w.Kind)
	}
	switch w.Kind {
	case kindRun:
		if w.Root == "" || w.StartedAt == "" || w.MaxBytes == nil {
			return nil, errors.New("run record is missing root, started_at or max_bytes")
		}
		return runEntry{
			Root:       w.Root,
			StartedAt:  w.StartedAt,
			SkipDirs:   w.SkipDirs,
			SkipSuffix: w.SkipSuffix,
			MaxBytes:   *w.MaxBytes,
		}, nil
	case kindHashed:
		if w.Path == "" || w.Size == nil || w.MtimeNS == nil || w.Sum == "" {
			return nil, errors.New("hashed record is missing path, size, mtime_ns or sha256")
		}
		if len(w.Sum) != 64 {
			return nil, fmt.Errorf("hashed record has %d-char digest, want 64", len(w.Sum))
		}
		return hashedEntry{Path: w.Path, Size: *w.Size, MtimeNS: *w.MtimeNS, Sum: w.Sum}, nil
	case kindSkip:
		if w.Path == "" || !contains(knownReasons(), w.Reason) {
			return nil, fmt.Errorf("skipped record has path %q and reason %q", w.Path, w.Reason)
		}
		return skippedEntry{Path: w.Path, Reason: w.Reason, Detail: w.Detail}, nil
	case kindDone:
		if w.FinishedAt == "" || w.Files == nil || w.Bytes == nil {
			return nil, errors.New("done record is missing finished_at, files or bytes")
		}
		return doneEntry{FinishedAt: w.FinishedAt, Files: *w.Files, Bytes: *w.Bytes}, nil
	}
	return nil, fmt.Errorf("unreachable kind %q", w.Kind)
}

func encode(e entry) ([]byte, error) {
	switch v := e.(type) {
	case runEntry:
		return json.Marshal(wire{
			Kind:       kindRun,
			Root:       v.Root,
			StartedAt:  v.StartedAt,
			SkipDirs:   v.SkipDirs,
			SkipSuffix: v.SkipSuffix,
			MaxBytes:   &v.MaxBytes,
		})
	case hashedEntry:
		return json.Marshal(wire{
			Kind:    kindHashed,
			Path:    v.Path,
			Size:    &v.Size,
			MtimeNS: &v.MtimeNS,
			Sum:     v.Sum,
		})
	case skippedEntry:
		return json.Marshal(wire{Kind: kindSkip, Path: v.Path, Reason: v.Reason, Detail: v.Detail})
	case doneEntry:
		return json.Marshal(wire{
			Kind:       kindDone,
			FinishedAt: v.FinishedAt,
			Files:      &v.Files,
			Bytes:      &v.Bytes,
		})
	}
	return nil, fmt.Errorf("cannot encode %T", e)
}

type manifest struct {
	path    string
	handle  *os.File
	writer  *bufio.Writer
	pending []entry
	hashed  map[string]hashedEntry
	skipped map[string]skippedEntry
	header  *runEntry
	done    bool
	flushed int
}

func openManifest(path string, fresh bool) (*manifest, error) {
	if fresh {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	m := &manifest{path: path, hashed: map[string]hashedEntry{}, skipped: map[string]skippedEntry{}}
	if err := m.load(); err != nil {
		return nil, err
	}
	handle, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	m.handle = handle
	m.writer = bufio.NewWriterSize(handle, 64*1024)
	return m, nil
}

func (m *manifest) load() error {
	handle, err := os.Open(m.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer handle.Close()
	scanner := bufio.NewScanner(handle)
	scanner.Buffer(make([]byte, 0, 64*1024), 1<<20)
	lines := 0
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(strings.TrimSpace(string(line))) == 0 {
			continue
		}
		decoded, err := decode(line)
		if err != nil {
			return fmt.Errorf("%s line %d: %w", m.path, lines+1, err)
		}
		lines++
		switch v := decoded.(type) {
		case runEntry:
			if m.header != nil {
				return fmt.Errorf("%s line %d: a second run record", m.path, lines)
			}
			copyOf := v
			m.header = &copyOf
		case hashedEntry:
			m.hashed[v.Path] = v
		case skippedEntry:
			m.skipped[v.Path] = v
		case doneEntry:
			m.done = true
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if lines > 0 && m.header == nil {
		return fmt.Errorf("%s: %d records but no run record", m.path, lines)
	}
	return nil
}

func (m *manifest) append(e entry) error {
	m.pending = append(m.pending, e)
	if len(m.pending) >= flushEvery {
		return m.flush()
	}
	return nil
}

func (m *manifest) flush() error {
	if len(m.pending) == 0 {
		return nil
	}
	before, err := m.handle.Seek(0, io.SeekCurrent)
	if err != nil {
		return err
	}
	for _, e := range m.pending {
		line, err := encode(e)
		if err != nil {
			return err
		}
		if _, err := m.writer.Write(append(line, '\n')); err != nil {
			return err
		}
		m.flushed++
	}
	if err := m.writer.Flush(); err != nil {
		return err
	}
	if err := m.handle.Sync(); err != nil {
		return err
	}
	after, err := m.handle.Seek(0, io.SeekCurrent)
	if err != nil {
		return err
	}
	if after <= before {
		return fmt.Errorf("flush wrote nothing: offset stayed at %d", before)
	}
	m.pending = m.pending[:0]
	return nil
}

func (m *manifest) close() error {
	if err := m.flush(); err != nil {
		return err
	}
	return m.handle.Close()
}

type rules struct {
	skipDirs   []string
	skipSuffix []string
	maxBytes   int64
}

func defaultRules() rules {
	return rules{
		skipDirs: []string{
			".git", ".hg", ".svn", "node_modules", ".venv", "venv", "__pycache__",
			".mypy_cache", ".pytest_cache", ".ruff_cache", "target", "dist", "build",
			".next", ".turbo", ".terraform", ".cache", "vendor", ".gradle", ".idea",
		},
		skipSuffix: []string{".pyc", ".pyo", ".o", ".a", ".so", ".tmp", ".swp", ".tar.gz", ".tar.zst"},
		maxBytes:   defaultMax,
	}
}

func (r rules) skipDir(name string) bool {
	return contains(r.skipDirs, name)
}

func (r rules) skipFile(name string) bool {
	for _, suffix := range r.skipSuffix {
		if strings.HasSuffix(name, suffix) {
			return true
		}
	}
	return false
}

type config struct {
	root      string
	stateFile string
	stateDir  string
	outDir    string
	keep      int
	fresh     bool
	quiet     bool
	selfTest  bool
	stopAfter int
	rules     rules
}

func parseConfig(args []string) (config, error) {
	var cfg config
	stateHome := os.Getenv("XDG_STATE_HOME")
	if stateHome == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return cfg, err
		}
		stateHome = filepath.Join(home, ".local", "state")
	}
	base := filepath.Join(stateHome, "workspace-snapshot")
	extraDirs := ""
	extraSuffix := ""
	flags := flag.NewFlagSet("workspace-snapshot", flag.ContinueOnError)
	flags.StringVar(&cfg.root, "root", ".", "directory to snapshot")
	flags.StringVar(&cfg.stateFile, "state-file", "", "checkpoint file")
	flags.StringVar(&cfg.outDir, "out-dir", filepath.Join(base, "archives"), "archive output")
	flags.IntVar(&cfg.keep, "keep", defaultKeep, "archives to retain, oldest pruned")
	flags.BoolVar(&cfg.fresh, "fresh", false, "discard the checkpoint and hash everything again")
	flags.BoolVar(&cfg.quiet, "quiet", false, "print only errors")
	flags.BoolVar(&cfg.selfTest, "selftest", false, "run the built-in end-to-end check and exit")
	flags.StringVar(&extraDirs, "skip-dirs", "", "extra directory names to skip")
	flags.StringVar(&extraSuffix, "skip-suffix", "", "extra filename suffixes to skip")
	flags.Int64Var(&cfg.rules.maxBytes, "max-bytes", defaultMax, "skip files larger than this")
	if err := flags.Parse(args); err != nil {
		return cfg, err
	}
	cfg.rules.skipDirs = defaultRules().skipDirs
	cfg.rules.skipSuffix = defaultRules().skipSuffix
	for _, name := range splitList(extraDirs) {
		if !cfg.rules.skipDir(name) {
			cfg.rules.skipDirs = append(cfg.rules.skipDirs, name)
		}
	}
	for _, suffix := range splitList(extraSuffix) {
		cfg.rules.skipSuffix = append(cfg.rules.skipSuffix, suffix)
	}
	if cfg.keep < 1 {
		return cfg, errors.New("keep must be at least 1")
	}
	if cfg.rules.maxBytes < 1 {
		return cfg, errors.New("max-bytes must be positive")
	}
	cfg.stateDir = base
	return cfg, nil
}

func splitList(value string) []string {
	out := []string{}
	for _, part := range strings.Split(value, ",") {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func statePathFor(base, root string) string {
	sum := sha256.Sum256([]byte(root))
	return filepath.Join(base, hex.EncodeToString(sum[:])[:copyHashSize]+".jsonl")
}

func acquireLock(path string) (*os.File, error) {
	handle, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(handle.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		handle.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, fmt.Errorf("another run holds %s", path)
		}
		return nil, err
	}
	if err := handle.Truncate(0); err != nil {
		handle.Close()
		return nil, err
	}
	if _, err := handle.WriteAt([]byte(fmt.Sprintf("%d\n", os.Getpid())), 0); err != nil {
		handle.Close()
		return nil, err
	}
	return handle, nil
}

func hashFile(path string) (string, error) {
	handle, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer handle.Close()
	digest := sha256.New()
	if _, err := io.CopyBuffer(digest, handle, make([]byte, copyBuffer)); err != nil {
		return "", err
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

type stats struct {
	hashed    int
	resumed   int
	refreshed int
	skipped   int
	bytes     int64
}

func within(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (m *manifest) walk(cfg config, st *stats) error {
	protected := []string{cfg.outDir, filepath.Dir(cfg.stateFile)}
	stopped := false
	walkErr := filepath.WalkDir(cfg.root, func(path string, d fs.DirEntry, err error) error {
		if stopped {
			return fs.SkipAll
		}
		if err != nil {
			return err
		}
		if path != cfg.root {
			for _, dir := range protected {
				if within(path, dir) {
					if d.IsDir() {
						return fs.SkipDir
					}
					return nil
				}
			}
		}
		if d.IsDir() {
			if path == cfg.root {
				return nil
			}
			if cfg.rules.skipDir(d.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(cfg.root, path)
		if err != nil {
			return err
		}
		if cfg.rules.skipFile(d.Name()) {
			return nil
		}
		if cfg.stopAfter > 0 && st.hashed+st.skipped >= cfg.stopAfter {
			stopped = true
			return fs.SkipAll
		}
		return m.consider(rel, path, d, st)
	})
	return walkErr
}

func (m *manifest) consider(rel, path string, d fs.DirEntry, st *stats) error {
	info, err := d.Info()
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return m.recordSkip(rel, skipVanished, err.Error(), st)
		}
		return err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return m.recordSkip(rel, skipSymlink, "", st)
	}
	if !info.Mode().IsRegular() {
		return m.recordSkip(rel, skipNotRegular, info.Mode().String(), st)
	}
	if info.Size() > m.maxBytes() {
		return m.recordSkip(rel, skipTooLarge, fmt.Sprintf("%d bytes", info.Size()), st)
	}
	st.bytes += info.Size()
	prior, seen := m.hashed[rel]
	if seen && prior.Size == info.Size() && prior.MtimeNS == info.ModTime().UnixNano() {
		st.resumed++
		return nil
	}
	sum, err := hashFile(path)
	if err != nil {
		return m.recordSkip(rel, skipUnreadable, err.Error(), st)
	}
	fresh := hashedEntry{Path: rel, Size: info.Size(), MtimeNS: info.ModTime().UnixNano(), Sum: sum}
	m.hashed[rel] = fresh
	st.hashed++
	return m.append(fresh)
}

func (m *manifest) recordSkip(rel string, reason skipReason, detail string, st *stats) error {
	skip := skippedEntry{Path: rel, Reason: reason, Detail: detail}
	m.skipped[rel] = skip
	st.skipped++
	return m.append(skip)
}

func (m *manifest) maxBytes() int64 {
	if m.header == nil {
		return defaultMax
	}
	return m.header.MaxBytes
}

func buildArchive(cfg config, m *manifest, st *stats) (string, error) {
	if err := os.MkdirAll(cfg.outDir, 0o700); err != nil {
		return "", err
	}
	names := make([]string, 0, len(m.hashed))
	for name := range m.hashed {
		names = append(names, name)
	}
	sort.Strings(names)
	stamp := time.Now().UTC().Format("20060102T150405Z")
	final := filepath.Join(cfg.outDir, fmt.Sprintf("%s-%s.tar.gz", filepath.Base(cfg.root), stamp))
	temp := final + ".partial"
	handle, err := os.OpenFile(temp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", err
	}
	if err := writeTar(handle, cfg.root, names, m, st); err != nil {
		handle.Close()
		os.Remove(temp)
		return "", err
	}
	if err := handle.Sync(); err != nil {
		handle.Close()
		return "", err
	}
	if err := handle.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(temp, final); err != nil {
		return "", err
	}
	return final, nil
}

func writeTar(handle *os.File, root string, names []string, m *manifest, st *stats) error {
	gz := gzip.NewWriter(handle)
	tw := tar.NewWriter(gz)
	for _, name := range names {
		record := m.hashed[name]
		abs := filepath.Join(root, name)
		info, err := os.Stat(abs)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return err
		}
		if info.Size() != record.Size || info.ModTime().UnixNano() != record.MtimeNS {
			sum, err := hashFile(abs)
			if err != nil {
				return err
			}
			record = hashedEntry{Path: name, Size: info.Size(), MtimeNS: info.ModTime().UnixNano(), Sum: sum}
			m.hashed[name] = record
			if err := m.append(record); err != nil {
				return err
			}
			st.refreshed++
		}
		if err := addToTar(tw, record, abs, info); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}

func addToTar(tw *tar.Writer, record hashedEntry, abs string, info fs.FileInfo) error {
	header := &tar.Header{
		Name:     filepath.ToSlash(record.Path),
		Mode:     int64(info.Mode().Perm()),
		Size:     record.Size,
		ModTime:  time.Unix(0, record.MtimeNS).UTC(),
		Typeflag: tar.TypeReg,
		Format:   tar.FormatPAX,
	}
	if err := tw.WriteHeader(header); err != nil {
		return err
	}
	handle, err := os.Open(abs)
	if err != nil {
		return err
	}
	defer handle.Close()
	digest := sha256.New()
	copied, err := io.CopyBuffer(io.MultiWriter(tw, digest), handle, make([]byte, copyBuffer))
	if err != nil {
		return err
	}
	if copied != record.Size {
		return fmt.Errorf("%s: copied %d of %d recorded bytes", record.Path, copied, record.Size)
	}
	if hex.EncodeToString(digest.Sum(nil)) != record.Sum {
		return fmt.Errorf("%s: content changed after hashing", record.Path)
	}
	return nil
}

func pruneArchives(dir string, keep int) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	type candidate struct {
		name string
		mod  time.Time
	}
	found := []candidate{}
	for _, item := range entries {
		if item.IsDir() || !strings.HasSuffix(item.Name(), ".tar.gz") {
			continue
		}
		info, err := item.Info()
		if err != nil {
			return nil, err
		}
		found = append(found, candidate{name: item.Name(), mod: info.ModTime()})
	}
	sort.Slice(found, func(i, j int) bool { return found[i].mod.After(found[j].mod) })
	removed := []string{}
	for index, item := range found {
		if index < keep {
			continue
		}
		if err := os.Remove(filepath.Join(dir, item.name)); err != nil {
			return removed, err
		}
		removed = append(removed, item.name)
	}
	return removed, nil
}

func rulesMatch(header runEntry, r rules) bool {
	if header.MaxBytes != r.maxBytes {
		return false
	}
	if len(header.SkipDirs) != len(r.skipDirs) || len(header.SkipSuffix) != len(r.skipSuffix) {
		return false
	}
	for _, name := range header.SkipDirs {
		if !r.skipDir(name) {
			return false
		}
	}
	for _, suffix := range header.SkipSuffix {
		matched := false
		for _, want := range r.skipSuffix {
			if want == suffix {
				matched = true
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

func resolve(cfg config) (config, string, error) {
	root, err := filepath.Abs(cfg.root)
	if err != nil {
		return cfg, "", err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return cfg, "", err
	}
	info, err := os.Stat(root)
	if err != nil {
		return cfg, "", err
	}
	if !info.IsDir() {
		return cfg, "", fmt.Errorf("%s is not a directory", root)
	}
	cfg.root = root
	if err := os.MkdirAll(cfg.stateDir, 0o700); err != nil {
		return cfg, "", err
	}
	if err := os.MkdirAll(cfg.outDir, 0o700); err != nil {
		return cfg, "", err
	}
	out, err := filepath.Abs(cfg.outDir)
	if err != nil {
		return cfg, "", err
	}
	cfg.outDir = out
	return cfg, root, nil
}

func run(cfg config, root string) error {
	if cfg.stateFile == "" {
		cfg.stateFile = statePathFor(cfg.stateDir, root)
	}
	m, err := openManifest(cfg.stateFile, cfg.fresh)
	if err != nil {
		return err
	}
	defer m.close()
	if err := m.adopt(cfg, root); err != nil {
		return err
	}
	st := &stats{}
	if err := m.walk(cfg, st); err != nil {
		return err
	}
	if cfg.stopAfter > 0 {
		reportPartial(cfg, st)
		return nil
	}
	done := doneEntry{
		FinishedAt: time.Now().UTC().Format(time.RFC3339),
		Files:      len(m.hashed),
		Bytes:      st.bytes,
	}
	if err := m.append(done); err != nil {
		return err
	}
	if err := m.flush(); err != nil {
		return err
	}
	m.done = true
	archive, err := buildArchive(cfg, m, st)
	if err != nil {
		return err
	}
	if err := m.flush(); err != nil {
		return err
	}
	removed, err := pruneArchives(cfg.outDir, cfg.keep)
	if err != nil {
		return err
	}
	reportSnapshot(cfg, done, st, archive, removed)
	return nil
}

func main() {
	cfg, err := parseConfig(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if cfg.selfTest {
		if err := selfTest(); err != nil {
			fmt.Fprintf(os.Stderr, "selftest FAILED: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("selftest PASS")
		return
	}
	resolved, root, err := resolve(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cfg = resolved
	if cfg.stateFile == "" {
		cfg.stateFile = statePathFor(cfg.stateDir, root)
	}
	lock, err := acquireLock(cfg.stateFile + ".lock")
	if err != nil {
		if strings.Contains(err.Error(), "another run") {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(3)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer lock.Close()
	if err := run(cfg, root); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func check(ok bool, format string, args ...any) error {
	if ok {
		return nil
	}
	return fmt.Errorf(format, args...)
}

func writeFixture(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func setupFixture(root string) error {
	files := map[string]string{
		"a.txt":                   "alpha\n",
		"empty.txt":               "",
		"sub/b.txt":               "beta\n",
		"sub/deep/c.txt":          "gamma\n",
		"node_modules/ignored.js": "module.exports = 1\n",
		"archives/leftover.txt":   "must not be archived\n",
		"big.bin":                 strings.Repeat("x", 64),
	}
	for name, content := range files {
		if err := writeFixture(filepath.Join(root, name), content); err != nil {
			return err
		}
	}
	return os.Symlink(filepath.Join(root, "a.txt"), filepath.Join(root, "link.txt"))
}

func readArchive(path string) (map[string]string, error) {
	handle, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer handle.Close()
	gz, err := gzip.NewReader(handle)
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	out := map[string]string{}
	tr := tar.NewReader(gz)
	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		digest := sha256.New()
		if _, err := io.Copy(digest, tr); err != nil {
			return nil, err
		}
		out[header.Name] = hex.EncodeToString(digest.Sum(nil))
	}
}

func checkDecodeRejects() error {
	cases := map[string]string{
		"unknown kind":     `{"kind":"nope"}`,
		"unknown reason":   `{"kind":"skipped","path":"a","reason":"whatever"}`,
		"short digest":     `{"kind":"hashed","path":"a","size":1,"mtime_ns":1,"sha256":"abc"}`,
		"missing field":    `{"kind":"hashed","path":"a","size":1}`,
		"done without sum": `{"kind":"done","files":1}`,
	}
	for name, line := range cases {
		if _, err := decode([]byte(line)); err == nil {
			return fmt.Errorf("decode accepted invalid input (%s): %s", name, line)
		}
	}
	return nil
}

func selfTest() error {
	base, err := os.MkdirTemp("", "ws-snapshot-selftest-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(base)
	root := filepath.Join(base, "root")
	if err := setupFixture(root); err != nil {
		return err
	}
	cfg := config{
		root:     root,
		stateDir: filepath.Join(base, "state"),
		outDir:   filepath.Join(root, "archives"),
		keep:     2,
		quiet:    true,
		rules:    defaultRules(),
	}
	cfg.rules.maxBytes = 16
	resolved, resolvedRoot, err := resolve(cfg)
	if err != nil {
		return err
	}
	cfg = resolved
	cfg.stateFile = statePathFor(cfg.stateDir, resolvedRoot)
	if err := checkDecodeRejects(); err != nil {
		return err
	}
	partialCfg := cfg
	partialCfg.stopAfter = 1
	if err := run(partialCfg, resolvedRoot); err != nil {
		return fmt.Errorf("partial run: %w", err)
	}
	if err := verifyInterrupted(cfg.stateFile); err != nil {
		return err
	}
	if err := run(cfg, resolvedRoot); err != nil {
		return fmt.Errorf("resumed run: %w", err)
	}
	finished, err := openManifest(cfg.stateFile, false)
	if err != nil {
		return err
	}
	defer finished.close()
	if err := verifyManifest(finished); err != nil {
		return err
	}
	return verifyArchive(cfg, finished)
}

func (m *manifest) adopt(cfg config, root string) error {
	if m.header == nil {
		header := runEntry{
			Root:       root,
			StartedAt:  time.Now().UTC().Format(time.RFC3339),
			SkipDirs:   cfg.rules.skipDirs,
			SkipSuffix: cfg.rules.skipSuffix,
			MaxBytes:   cfg.rules.maxBytes,
		}
		if err := m.append(header); err != nil {
			return err
		}
		m.header = &header
		return nil
	}
	if m.header.Root != root {
		return fmt.Errorf("checkpoint belongs to %s, not %s", m.header.Root, root)
	}
	if !rulesMatch(*m.header, cfg.rules) {
		return errors.New("checkpoint used different rules; rerun with -fresh")
	}
	return nil
}

func reportPartial(cfg config, st *stats) {
	if cfg.quiet {
		return
	}
	fmt.Printf("partial: hashed=%d resumed=%d skipped=%d\n", st.hashed, st.resumed, st.skipped)
}

func reportSnapshot(cfg config, done doneEntry, st *stats, archive string, removed []string) {
	if cfg.quiet {
		return
	}
	size := int64(0)
	if info, err := os.Stat(archive); err == nil {
		size = info.Size()
	}
	fmt.Printf("snapshot: %s\n", archive)
	fmt.Printf("files=%d bytes=%d hashed=%d resumed=%d skipped=%d refreshed=%d archive_bytes=%d\n",
		done.Files, done.Bytes, st.hashed, st.resumed, st.skipped, st.refreshed, size)
	for _, name := range removed {
		fmt.Printf("pruned: %s\n", name)
	}
}

func verifyInterrupted(stateFile string) error {
	interrupted, err := openManifest(stateFile, false)
	if err != nil {
		return err
	}
	if err := check(interrupted.header != nil, "checkpoint has no run record"); err != nil {
		return err
	}
	if err := check(!interrupted.done, "partial run claimed to be complete"); err != nil {
		return err
	}
	got := len(interrupted.hashed)
	if err := check(got == 1, "partial run hashed %d files, want 1", got); err != nil {
		return err
	}
	flushed := interrupted.flushed
	if err := check(flushed == 0, "a fresh handle flushed %d records", flushed); err != nil {
		return err
	}
	return interrupted.close()
}

func verifyManifest(m *manifest) error {
	if err := check(m.done, "resumed run did not record completion"); err != nil {
		return err
	}
	got := len(m.hashed)
	if err := check(got == 4, "manifest hashed %d files, want 4", got); err != nil {
		return err
	}
	for _, name := range []string{"empty.txt", "a.txt", "sub/b.txt", "sub/deep/c.txt"} {
		if _, ok := m.hashed[name]; !ok {
			return fmt.Errorf("%s missing from the manifest", name)
		}
	}
	if _, ok := m.skipped["big.bin"]; !ok {
		return errors.New("big.bin was not recorded as skipped (max-bytes ignored)")
	}
	if reason := m.skipped["link.txt"].Reason; reason != skipSymlink {
		return fmt.Errorf("link.txt skip reason is %q, want %q", reason, skipSymlink)
	}
	for name, record := range m.hashed {
		if record.Size == 0 && name != "empty.txt" {
			return fmt.Errorf("%s recorded as empty", name)
		}
	}
	return nil
}

func verifyArchive(cfg config, m *manifest) error {
	archives, err := filepath.Glob(filepath.Join(cfg.outDir, "*.tar.gz"))
	if err != nil {
		return err
	}
	if err := check(len(archives) == 1, "found %d archives, want 1", len(archives)); err != nil {
		return err
	}
	inside, err := readArchive(archives[0])
	if err != nil {
		return err
	}
	inCount, outCount := len(inside), len(m.hashed)
	if inCount != outCount {
		return fmt.Errorf("archive holds %d entries, manifest has %d", inCount, outCount)
	}
	for name, record := range m.hashed {
		stored, ok := inside[name]
		if !ok {
			return fmt.Errorf("archive is missing %s", name)
		}
		if stored != record.Sum {
			return fmt.Errorf("archive content of %s differs from its recorded hash", name)
		}
	}
	for _, absent := range []string{"node_modules/ignored.js", "archives/leftover.txt", "link.txt"} {
		if _, ok := inside[absent]; ok {
			return fmt.Errorf("archive wrongly includes %s", absent)
		}
	}
	return nil
}
