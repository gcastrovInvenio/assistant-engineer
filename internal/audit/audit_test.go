package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, root, name, body string) {
	t.Helper()
	p := filepath.Join(root, name)
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func rules(f []Finding) string {
	var r []string
	for _, x := range f {
		r = append(r, x.Rule)
	}
	return strings.Join(r, ",")
}

func TestScanNetworkFlagsOutgoingCalls(t *testing.T) { // StR-15
	root := t.TempDir()
	write(t, root, "internal/other/a.go", `package other
import ("net"; "net/http"; "os/exec")
func f() { http.Get("https://example.com"); net.Dial("tcp", "1.2.3.4:80"); net.Listen("tcp", ":8080"); exec.Command("curl", "x") }
`)
	write(t, root, "internal/other/b.go", `package other
import "net/http"
var _ = http.StatusOK
`)
	write(t, root, "internal/other/c.go", `package other
import "github.com/some/lib"
var _ = lib.X
`)
	f, _, err := ScanNetwork(root)
	if err != nil {
		t.Fatal(err)
	}
	got := rules(f)
	for _, want := range []string{"http-client", "net-outgoing", "listen-not-allowed", "exec-not-allowed", "http-not-allowed", "third-party-import"} {
		if !strings.Contains(got, want) {
			t.Errorf("rule %s not triggered; got %s", want, got)
		}
	}
}

// SwR-100: only internal/ui may serve a page, and only on the loopback address.
func TestOnlyTheUIPackageMayListenOnTheLoopback(t *testing.T) {
	root := t.TempDir()
	write(t, root, "internal/other/ok.go", `package other
import "net"
func f() { net.Listen("tcp", "127.0.0.1:0") }
`)
	write(t, root, "internal/ui/ok.go", `package ui
import ("net"; "net/http"; "os")
func f() { l, _ := net.Listen("tcp", "127.0.0.1:0"); _ = http.Server{}; _ = l; os.StartProcess("/bin/sh", nil, nil) }
`)
	f := mustScan(t, root)
	for _, x := range f {
		if strings.HasPrefix(x.File, "internal/ui/") {
			t.Fatalf("the ui package may listen on the loopback, serve and start its helper: %+v", x)
		}
	}
	got := rules(f)
	if !strings.Contains(got, "listen-not-allowed") {
		t.Fatal("a loopback listener outside internal/ui must be refused")
	}
}

// SwR-100: the ui package cannot listen elsewhere, call out, or serve on any address.
func TestUIPackageStillCannotReachOut(t *testing.T) {
	root := t.TempDir()
	write(t, root, "internal/ui/bad.go", `package ui
import ("net"; "net/http")
func f() {
	net.Listen("tcp", ":8080")
	net.Listen("tcp", "0.0.0.0:0")
	net.Listen("tcp4", "127.0.0.1:0")
	addr := "127.0.0.1:0"
	net.Listen("tcp", addr)
	http.ListenAndServe(":80", nil)
	http.Get("http://example.com")
	net.Dial("tcp", "1.2.3.4:80")
}
`)
	write(t, root, "internal/other/proc.go", `package other
import "os"
func f() { os.StartProcess("/bin/sh", nil, nil) }
`)
	f := mustScan(t, root)
	count := map[string]int{}
	for _, x := range f {
		count[x.Rule]++
	}
	if count["listen-not-allowed"] != 4 || count["http-client"] != 2 || count["net-outgoing"] != 1 {
		t.Fatalf("every other address, ListenAndServe, client call and dial is still refused: %v", count)
	}
	if !strings.Contains(rules(f), "exec-not-allowed") {
		t.Fatal("starting a process stays refused outside internal/ui")
	}
}

func mustScan(t *testing.T, root string) []Finding {
	t.Helper()
	f, _, err := ScanNetwork(root)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestShippedSourceMakesNoOutgoingConnections(t *testing.T) { // StR-15, StR-17: the real code base
	f, n, err := ScanNetwork("../..")
	if err != nil {
		t.Fatal(err)
	}
	if n < 10 {
		t.Fatalf("only %d files scanned; wrong root?", n)
	}
	for _, x := range f {
		t.Errorf("%s:%d %s: %s", x.File, x.Line, x.Rule, x.Message)
	}
}

func TestShippedSourceHasNoBinaries(t *testing.T) { // R-01, StR-17
	f, _, err := ScanBinaries("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range f {
		t.Errorf("%s: %s: %s", x.File, x.Rule, x.Message)
	}
}

func TestBinaryDetection(t *testing.T) {
	root := t.TempDir()
	write(t, root, "tool", "\x7fELF....")
	write(t, root, "note.txt", "hello")
	f, _, _ := ScanBinaries(root)
	if len(f) != 1 || f[0].Rule != "compiled-binary" {
		t.Fatalf("%+v", f)
	}
}

func TestChecksumsDetectTampering(t *testing.T) { // StR-16
	root := t.TempDir()
	write(t, root, "a.txt", "one")
	write(t, root, "sub/b.txt", "two")
	lines, _ := Checksums(root)
	write(t, root, SumsFile, strings.Join(lines, "\n")+"\n")
	if ok, p, err := Verify(root); err != nil || !ok {
		t.Fatalf("fresh sums must verify: %v %+v", err, p)
	}
	write(t, root, "a.txt", "tampered")
	write(t, root, "c.txt", "new")
	ok, p, _ := Verify(root)
	if ok || len(p) != 2 {
		t.Fatalf("expected a changed and an extra file, got %+v", p)
	}
}
