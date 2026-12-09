package security

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"assistantengineer/internal/state"
)

func put(t *testing.T, dir, name, body string) {
	t.Helper()
	p := filepath.Join(dir, name)
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func find(r *Report, id string) Item {
	for _, i := range r.Items {
		if i.ID == id {
			return i
		}
	}
	return Item{}
}

func TestSecretIsReportedByPlaceNeverByValue(t *testing.T) { // StR-29 (claves)
	dir := t.TempDir()
	secret := "Zk9mQ7vP2xLw8RtYb3NcD5"
	put(t, dir, "src/app.js", "const a = 1;\nconst apiKey = \""+secret+"\";\n")
	put(t, dir, "src/aws.txt", "key=AKIAABCDEFGHIJKLMNOP\n")
	r := Scan(dir, state.New())
	it := find(r, "secrets-in-code")
	if it.Status != Issue || len(it.Evidence) < 2 {
		t.Fatalf("expected issue with 2 findings, got %+v", it)
	}
	var found bool
	for _, e := range it.Evidence {
		if e.File == "src/app.js" && e.Line == 2 {
			found = true
		}
	}
	if !found {
		t.Fatal("file and line must be reported")
	}
	b, _ := json.Marshal(r)
	for _, v := range []string{secret, "AKIAABCDEFGHIJKLMNOP"} {
		if strings.Contains(string(b), v) {
			t.Fatalf("the report leaks a secret value: %s", v)
		}
	}
}

func TestPlaceholdersAndEnvAreNotIssues(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "config.js", "const key = process.env.API_KEY;\nconst apiKey = \"your-api-key-here\";\n")
	put(t, dir, ".env", "API_KEY=realvaluehere12345\n")
	put(t, dir, ".gitignore", ".env\nnode_modules\n")
	r := Scan(dir, state.New())
	if find(r, "secrets-in-code").Status != Covered {
		t.Errorf("placeholders must not count: %+v", find(r, "secrets-in-code"))
	}
	if find(r, "env-files-ignored").Status != Covered {
		t.Error(".env is ignored, should be covered")
	}
}

func TestEnvNotIgnoredIsIssue(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, ".env", "A=1\n")
	put(t, dir, "x.txt", "hello")
	if find(Scan(dir, state.New()), "env-files-ignored").Status != Issue {
		t.Fatal("a .env that is not ignored is an issue")
	}
}

func TestWhatCannotBeCheckedIsPending(t *testing.T) { // StR-29
	dir := t.TempDir()
	put(t, dir, "main.go", "package main\n")
	s := state.New()
	s.Signals.SensitiveData = true
	r := Scan(dir, s)
	for _, id := range []string{"dependency-vulnerabilities", "access-control", "input-checks", "personal-data-handling", "backups"} {
		if find(r, id).Status != Pending {
			t.Errorf("%s must be pending until reviewed, got %s", id, find(r, id).Status)
		}
	}
	if err := Attest(dir, "access-control", Covered, ""); err == nil {
		t.Error("a verdict without a note must be refused")
	}
	if err := Attest(dir, "access-control", Covered, "read login.go: every route checks the session"); err != nil {
		t.Fatal(err)
	}
	if find(Scan(dir, s), "access-control").Status != Covered {
		t.Error("attested risk should be covered")
	}
}

func TestPersonalDataNotApplicableOnlyWhenStated(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "a.txt", "x")
	s := state.New()
	if find(Scan(dir, s), "personal-data-handling").Status != NotApplicable {
		t.Error("no personal data stated: not applicable")
	}
	s.Signals.SensitiveData = true
	if find(Scan(dir, s), "personal-data-handling").Status != Pending {
		t.Error("personal data stated: must be reviewed")
	}
}

func TestUnreadableBinaryAndHugeFilesArePendingNeverCovered(t *testing.T) { // SwR-076
	dir := t.TempDir()
	put(t, dir, "main.go", "package main\n")
	put(t, dir, "blob.dat", "ab\x00cd")
	put(t, dir, "huge.txt", strings.Repeat("x", 1<<20+10))
	r := Scan(dir, state.New())
	it := find(r, "unreviewed-files")
	if it.Status != Pending || len(it.Evidence) != 2 {
		t.Fatalf("two files could not be checked: %+v", it)
	}
	if it.Status == Covered {
		t.Fatal("never covered")
	}
}
