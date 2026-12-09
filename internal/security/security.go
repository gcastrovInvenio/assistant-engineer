// Package security produces the plain-language security and privacy report of
// the user's product (StR-29). It never prints the value of a secret: a finding
// is only a file, a line and a kind. What cannot be checked is "pending".
package security

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"assistantengineer/internal/state"
)

const (
	Covered       = "covered"
	Pending       = "pending"
	Issue         = "issue"
	NotApplicable = "not_applicable"
)

type Finding struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Kind string `json:"kind"`
}

type Item struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	Plain    string    `json:"plain"`
	Status   string    `json:"status"`
	Auto     bool      `json:"auto"`
	Evidence []Finding `json:"evidence,omitempty"`
	Note     string    `json:"note,omitempty"`
}

type Report struct {
	GeneratedAt  string `json:"generatedAt"`
	FilesScanned int    `json:"filesScanned"`
	Items        []Item `json:"items"`
	Covered      int    `json:"covered"`
	Pending      int    `json:"pending"`
	Issues       int    `json:"issues"`
}

// Attestation is a verdict the agent gives on a risk it checked by reading
// the code; it needs a note that says what was looked at.
type Attestation struct {
	Status string `json:"status"` // covered | pending | issue
	Note   string `json:"note"`
	At     string `json:"at"`
}

type store struct {
	Attestations map[string]Attestation `json:"attestations"`
}

func storePath(project string) string {
	return filepath.Join(project, state.Dir, "security.json")
}

func loadStore(project string) store {
	var s store
	if b, err := os.ReadFile(storePath(project)); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	if s.Attestations == nil {
		s.Attestations = map[string]Attestation{}
	}
	return s
}

// ManualRisks are judged by the agent after reading the code.
var ManualRisks = []struct{ ID, Title, Plain string }{
	{"access-control", "Who can do what", "Each person can only see and change what they should. Checked by reading how the product decides who is allowed in."},
	{"input-checks", "Checking what people type", "The product does not trust what people type or upload; it checks it before using it."},
	{"error-messages", "Safe error messages", "When something fails, the message does not reveal secrets or internal details."},
	{"logs-no-secrets", "Nothing secret in the logs", "Passwords, keys and personal data are not written to log files."},
	{"personal-data-handling", "Personal data is handled with care", "Only the personal data that is needed is kept, for a defined time, and it can be deleted."},
	{"backups", "Copies of important data", "Important data is copied somewhere safe so a mistake does not destroy it."},
}

var secretPatterns = []struct {
	Kind string
	Re   *regexp.Regexp
}{
	{"private key block", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},
	{"AWS access key id", regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)},
	{"GitHub token", regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{30,}\b`)},
	{"Slack token", regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}\b`)},
	{"live payment key", regexp.MustCompile(`\b[sr]k_live_[A-Za-z0-9]{16,}\b`)},
	{"Google API key", regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}\b`)},
	{"secret written in code", regexp.MustCompile(`(?i)(api[_-]?key|secret|passw(or)?d|passwd|token|auth[_-]?key|private[_-]?key)[a-z0-9_]*["']?\s*[:=]\s*["'][^"'\s]{8,}["']`)},
}

var placeholder = regexp.MustCompile(`(?i)(example|your[_-]|changeme|placeholder|xxxx|<[a-z_ -]+>|\$\{|process\.env|os\.getenv|getenv|environ|dummy|sample|\*{4,}|test)`)

var skipDirs = map[string]bool{".git": true, "node_modules": true, "vendor": true, ".assistantengineer": true, "dist": true, "build": true, "__pycache__": true, ".venv": true, "venv": true, ".next": true, "target": true, ".idea": true, ".vscode": true}

var skipFiles = map[string]bool{"package-lock.json": true, "yarn.lock": true, "pnpm-lock.yaml": true, "go.sum": true, "poetry.lock": true, "Cargo.lock": true, "composer.lock": true}

// walk calls fn for each readable text file of the project.
// The second result lists what could not be looked at (unreadable, binary or
// too large), so the report never calls it covered (SwR-076).
func walk(project string, fn func(rel string, lines []string)) (int, []Finding) {
	n := 0
	var skipped []Finding
	relOf := func(p string) string { r, _ := filepath.Rel(project, p); return filepath.ToSlash(r) }
	_ = filepath.WalkDir(project, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p != project && skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if skipFiles[d.Name()] || !d.Type().IsRegular() {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			skipped = append(skipped, Finding{File: relOf(p), Kind: "unreadable"})
			return nil
		}
		if fi.Size() > 1<<20 {
			skipped = append(skipped, Finding{File: relOf(p), Kind: "too large to read"})
			return nil
		}
		f, err := os.Open(p)
		if err != nil {
			skipped = append(skipped, Finding{File: relOf(p), Kind: "unreadable"})
			return nil
		}
		defer f.Close()
		head := make([]byte, 512)
		k, _ := f.Read(head)
		for _, c := range head[:k] {
			if c == 0 {
				skipped = append(skipped, Finding{File: relOf(p), Kind: "binary file"})
				return nil
			}
		}
		_, _ = f.Seek(0, 0)
		var lines []string
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		for sc.Scan() {
			lines = append(lines, sc.Text())
		}
		rel, _ := filepath.Rel(project, p)
		n++
		fn(filepath.ToSlash(rel), lines)
		return nil
	})
	return n, skipped
}

var httpURL = regexp.MustCompile(`http://([A-Za-z0-9.-]+)`)

func isLocalHost(h string) bool {
	return h == "localhost" || h == "127.0.0.1" || h == "0.0.0.0" || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".test") || strings.HasSuffix(h, ".local") ||
		h == "www.w3.org" || h == "schemas.openxmlformats.org" || strings.HasSuffix(h, ".w3.org") || strings.HasSuffix(h, ".example.com") || h == "example.com" || h == "purl.org"
}

var testFile = regexp.MustCompile(`(_test\.go|^test_.*\.py|_test\.py|\.test\.[jt]sx?|\.spec\.[jt]sx?|(^|/)tests?/|(^|/)__tests__/)`)

// Scan builds the report for the project.
func Scan(project string, s *state.State) *Report {
	var secrets, plainHTTP []Finding
	hasTests := false
	var envFiles []string
	hasGitignore := false
	ignoresEnv := false

	files, skipped := walk(project, func(rel string, lines []string) {
		base := filepath.Base(rel)
		if testFile.MatchString(rel) {
			hasTests = true
		}
		if base == ".gitignore" && rel == ".gitignore" {
			hasGitignore = true
			for _, l := range lines {
				t := strings.TrimSpace(l)
				if t == ".env" || t == ".env*" || t == "*.env" || t == ".env.*" || t == "/.env" || strings.HasPrefix(t, ".env") && !strings.Contains(t, "example") {
					ignoresEnv = true
				}
			}
		}
		if strings.HasPrefix(base, ".env") && !strings.Contains(base, "example") && !strings.Contains(base, "sample") {
			envFiles = append(envFiles, rel)
			return // keys inside an ignored .env file are the right place for them
		}
		for i, l := range lines {
			if len(l) > 2000 {
				continue
			}
			for _, sp := range secretPatterns {
				if loc := sp.Re.FindStringIndex(l); loc != nil && !placeholder.MatchString(l[loc[0]:loc[1]]) {
					secrets = append(secrets, Finding{File: rel, Line: i + 1, Kind: sp.Kind})
					break
				}
			}
			for _, m := range httpURL.FindAllStringSubmatch(l, -1) {
				if !isLocalHost(m[1]) && !strings.HasSuffix(rel, ".md") {
					plainHTTP = append(plainHTTP, Finding{File: rel, Line: i + 1, Kind: "address without encryption"})
					break
				}
			}
		}
	})

	r := &Report{GeneratedAt: state.Now(), FilesScanned: files}
	add := func(it Item) { r.Items = append(r.Items, it) }

	switch {
	case files == 0:
		add(Item{ID: "secrets-in-code", Title: "No passwords or keys written in the code", Plain: "Passwords and keys must not be written inside the code, because anyone who sees the code could use them.", Status: Pending, Auto: true, Note: "There was nothing to scan yet."})
	case len(secrets) > 0:
		add(Item{ID: "secrets-in-code", Title: "No passwords or keys written in the code", Plain: "Passwords and keys must not be written inside the code, because anyone who sees the code could use them. The values are not shown here on purpose.", Status: Issue, Auto: true, Evidence: dedupe(secrets)})
	default:
		add(Item{ID: "secrets-in-code", Title: "No passwords or keys written in the code", Plain: "Passwords and keys must not be written inside the code, because anyone who sees the code could use them.", Status: Covered, Auto: true, Note: fmt.Sprintf("%d files looked at for known key shapes. This catches common cases, not every possible secret.", files)})
	}

	envItem := Item{ID: "env-files-ignored", Title: "Secret settings files are kept out of version control", Plain: "Files such as .env hold secrets. They must be listed in .gitignore so they are never shared by mistake.", Auto: true}
	switch {
	case len(envFiles) == 0:
		envItem.Status, envItem.Note = Covered, "No .env files found."
	case ignoresEnv:
		envItem.Status, envItem.Note = Covered, ".env files are listed in .gitignore."
	default:
		envItem.Status = Issue
		for _, e := range envFiles {
			envItem.Evidence = append(envItem.Evidence, Finding{File: e, Line: 0, Kind: "settings file not ignored"})
		}
	}
	add(envItem)

	gi := Item{ID: "gitignore-present", Title: "A .gitignore file exists", Plain: "It tells the version-control tool which files must never be saved or shared.", Auto: true, Status: Covered}
	if !hasGitignore {
		gi.Status, gi.Note = Pending, "No .gitignore at the top of the project."
	}
	add(gi)

	h := Item{ID: "encrypted-connections", Title: "Connections use encryption", Plain: "Addresses that start with http:// send data in the open. Addresses with https:// protect it on the way.", Auto: true, Status: Covered, Note: "No unencrypted external addresses found."}
	if len(plainHTTP) > 0 {
		h.Status, h.Note, h.Evidence = Issue, "", dedupe(plainHTTP)
	}
	add(h)

	t := Item{ID: "tests-exist", Title: "Automated tests exist", Plain: "Tests make sure that a later change does not silently break a protection.", Auto: true, Status: Covered}
	if !hasTests {
		t.Status, t.Note = Pending, "No test files were found."
	}
	add(t)

	add(Item{ID: "dependency-vulnerabilities", Title: "Third-party packages have no known weaknesses", Plain: "Ready-made packages sometimes have known security holes. Checking needs an internet database, and this plugin never goes online.", Status: Pending, Auto: true, Note: "Cannot be checked by the plugin. Ask your agent or a trusted person to run the package audit tool of your language."})

	un := Item{ID: "unreviewed-files", Title: "Every file could be looked at", Plain: "Files that could not be read, are not text or are very large were not checked for secrets.", Auto: true, Status: Covered, Note: "Every file was readable text."}
	if len(skipped) > 0 {
		un.Status, un.Note, un.Evidence = Pending, fmt.Sprintf("%d file(s) were not checked.", len(skipped)), dedupe(skipped)
	}
	add(un)

	st := loadStore(project)
	for _, mr := range ManualRisks {
		it := Item{ID: mr.ID, Title: mr.Title, Plain: mr.Plain, Status: Pending, Note: "Not reviewed yet."}
		if mr.ID == "personal-data-handling" && s != nil && !s.Signals.SensitiveData && !s.PersonalData {
			it.Status, it.Note = NotApplicable, "The project said it uses no personal data."
		} else if a, ok := st.Attestations[mr.ID]; ok {
			it.Status, it.Note = a.Status, a.Note
		}
		add(it)
	}
	for _, it := range r.Items {
		switch it.Status {
		case Covered:
			r.Covered++
		case Pending:
			r.Pending++
		case Issue:
			r.Issues++
		}
	}
	return r
}

func dedupe(f []Finding) []Finding {
	seen := map[Finding]bool{}
	var out []Finding
	for _, x := range f {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		return out[i].Line < out[j].Line
	})
	return out
}

// Attest records the agent's verdict on a risk that needs reading the code.
func Attest(project, id, status, note string) error {
	known := false
	for _, m := range ManualRisks {
		known = known || m.ID == id
	}
	if !known {
		return fmt.Errorf("unknown risk %q", id)
	}
	if status != Covered && status != Pending && status != Issue {
		return errors.New("status must be covered, pending or issue")
	}
	if note == "" {
		return errors.New("add a note saying what was looked at")
	}
	st := loadStore(project)
	st.Attestations[id] = Attestation{Status: status, Note: note, At: state.Now()}
	if err := os.MkdirAll(filepath.Join(project, state.Dir), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(st, "", "  ")
	return os.WriteFile(storePath(project), b, 0o644)
}
