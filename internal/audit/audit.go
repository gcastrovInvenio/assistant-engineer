// Package audit lets anyone check the plugin without trusting it (StR-15 to
// StR-17): it scans the source for network use, looks for compiled binaries
// and verifies the published file fingerprints.
package audit

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Finding struct {
	File    string `json:"file"`
	Line    int    `json:"line,omitempty"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

// execAllowed lists the only programs the helper may start, and where.
var execAllowed = map[string]map[string]bool{
	"internal/doctor": {}, // doctor only looks programs up, it starts none
}

// uiPackage is the only package that may serve the local question page: it may
// import net/http, listen on the loopback address with a random port, and start
// its own helper process. Everything else in the plugin stays offline.
const uiPackage = "internal/ui"

// bannedClientCalls are the net/http functions that make outgoing requests.
var bannedClientCalls = map[string]bool{"Get": true, "Post": true, "PostForm": true, "Head": true, "DefaultClient": true, "DefaultTransport": true, "NewRequest": true, "NewRequestWithContext": true, "Client": true, "Transport": true, "ListenAndServe": true, "ListenAndServeTLS": true, "ServeTLS": true}

var bannedNetCalls = map[string]bool{"Dial": true, "DialTimeout": true, "DialTCP": true, "DialUDP": true, "DialIP": true, "DialUnix": true, "Dialer": true, "LookupHost": true, "LookupIP": true, "LookupAddr": true, "LookupCNAME": true, "LookupMX": true, "LookupTXT": true, "ListenPacket": true, "ListenUDP": true, "ResolveTCPAddr": true, "ResolveUDPAddr": true, "ResolveIPAddr": true}

var bannedImports = map[string]string{
	"net/smtp": "sends mail", "net/rpc": "network calls", "net/http/httputil": "proxying", "net/http/pprof": "opens a debug port",
	"crypto/tls": "outgoing secure connections", "plugin": "loads code at run time", "unsafe": "bypasses memory safety", "syscall": "low-level system access",
	"net/http/cookiejar": "client state",
}

// ScanNetwork parses the Go source under root. Test files are skipped because
// tests may talk to the local server.
func ScanNetwork(root string) ([]Finding, int, error) {
	var out []Finding
	files := 0
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); n == ".git" || n == "node_modules" || n == ".assistantengineer" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		f, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			out = append(out, Finding{File: rel, Rule: "parse", Message: err.Error()})
			return nil
		}
		files++
		pkgDir := filepath.ToSlash(filepath.Dir(rel))
		aliases := map[string]string{} // local name -> import path
		for _, im := range f.Imports {
			path, _ := strconv.Unquote(im.Path.Value)
			name := filepath.Base(path)
			if im.Name != nil {
				name = im.Name.Name
			}
			aliases[name] = path
			if why, bad := bannedImports[path]; bad {
				out = append(out, Finding{File: rel, Line: fset.Position(im.Pos()).Line, Rule: "banned-import", Message: fmt.Sprintf("%s: %s", path, why)})
			}
			first := strings.Split(path, "/")[0]
			if strings.Contains(first, ".") || (first == "assistantengineer" && false) {
				out = append(out, Finding{File: rel, Line: fset.Position(im.Pos()).Line, Rule: "third-party-import", Message: path + " is not part of the standard library"})
			}
			if path == "net/http" && pkgDir != uiPackage {
				out = append(out, Finding{File: rel, Line: fset.Position(im.Pos()).Line, Rule: "http-not-allowed", Message: "net/http is only allowed in " + uiPackage + ": the plugin serves its question page from there and nowhere else"})
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			pos := fset.Position(sel.Pos()).Line
			switch aliases[id.Name] {
			case "net/http":
				if bannedClientCalls[sel.Sel.Name] {
					out = append(out, Finding{File: rel, Line: pos, Rule: "http-client", Message: "http." + sel.Sel.Name + " makes outgoing requests"})
				}
			case "net":
				if bannedNetCalls[sel.Sel.Name] {
					out = append(out, Finding{File: rel, Line: pos, Rule: "net-outgoing", Message: "net." + sel.Sel.Name + " can reach other machines"})
				}
			}
			return true
		})
		// no listener of any kind; exec.Command must use an allowed program
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			line := fset.Position(call.Pos()).Line
			switch {
			case aliases[id.Name] == "net" && sel.Sel.Name == "Listen":
				if pkgDir != uiPackage || !isLoopbackListen(call) {
					out = append(out, Finding{File: rel, Line: line, Rule: "listen-not-allowed", Message: "a port may be opened only in " + uiPackage + ", with net.Listen(\"tcp\", \"127.0.0.1:0\")"})
				}
			case aliases[id.Name] == "os" && sel.Sel.Name == "StartProcess" && pkgDir != uiPackage:
				out = append(out, Finding{File: rel, Line: line, Rule: "exec-not-allowed", Message: "starting programs is not allowed in " + pkgDir})
			case aliases[id.Name] == "os/exec":
				allowed := execAllowed[pkgDir]
				switch sel.Sel.Name {
				case "Command", "CommandContext":
					idx := 0
					if sel.Sel.Name == "CommandContext" {
						idx = 1
					}
					if allowed == nil || len(call.Args) <= idx {
						out = append(out, Finding{File: rel, Line: line, Rule: "exec-not-allowed", Message: "starting programs is not allowed in " + pkgDir})
						break
					}
					if !isAllowedLit(call.Args[idx], allowed) {
						out = append(out, Finding{File: rel, Line: line, Rule: "exec-program", Message: "exec.Command needs a literal program from the allow-list"})
					}
				}
			}
			return true
		})
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].File+fmt.Sprint(out[i].Line) < out[j].File+fmt.Sprint(out[j].Line) })
	return out, files, err
}

// isLoopbackListen is true for net.Listen("tcp", "127.0.0.1:0") written with
// those two literals: only the loopback address and a port the system picks.
func isLoopbackListen(call *ast.CallExpr) bool {
	return len(call.Args) == 2 && isLit(call.Args[0], "tcp") && isLit(call.Args[1], "127.0.0.1:0")
}

func isLit(e ast.Expr, want string) bool {
	bl, ok := e.(*ast.BasicLit)
	if !ok || bl.Kind != token.STRING {
		return false
	}
	s, _ := strconv.Unquote(bl.Value)
	return s == want
}

func isAllowedLit(e ast.Expr, allowed map[string]bool) bool {
	bl, ok := e.(*ast.BasicLit)
	if !ok || bl.Kind != token.STRING {
		return false
	}
	s, _ := strconv.Unquote(bl.Value)
	return allowed[s]
}

// ---------- binaries ----------

var scriptAllowed = map[string]bool{"launcher/ae": true}

// ScanBinaries looks for compiled programs or executable files that are not
// readable scripts (R-01, StR-17).
func ScanBinaries(root string) ([]Finding, int, error) {
	var out []Finding
	n := 0
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == ".assistantengineer" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		fi, err := d.Info()
		if err != nil || !fi.Mode().IsRegular() {
			return nil
		}
		n++
		f, err := os.Open(p)
		if err != nil {
			return nil
		}
		defer f.Close()
		head := make([]byte, 8)
		k, _ := io.ReadFull(f, head)
		h := head[:k]
		isBin := len(h) >= 4 && (string(h[:4]) == "\x7fELF" || string(h[:2]) == "MZ" ||
			(h[0] == 0xCF && h[1] == 0xFA && h[2] == 0xED && h[3] == 0xFE) || (h[0] == 0xCA && h[1] == 0xFE && h[2] == 0xBA && h[3] == 0xBE) ||
			(h[0] == 0xFE && h[1] == 0xED && h[2] == 0xFA)) || (len(h) >= 2 && string(h[:2]) == "\x1f\x8b" && false)
		if isBin {
			out = append(out, Finding{File: rel, Rule: "compiled-binary", Message: "compiled program found; the plugin ships source only"})
			return nil
		}
		if fi.Mode()&0o111 != 0 && !scriptAllowed[rel] && !strings.HasPrefix(rel, "scripts/") && !strings.HasPrefix(rel, "launcher/") {
			out = append(out, Finding{File: rel, Rule: "executable-bit", Message: "file is marked executable but is not an allowed script"})
		}
		if fi.Size() > 3<<20 {
			out = append(out, Finding{File: rel, Rule: "large-file", Message: fmt.Sprintf("%d bytes: unusual for a source-only plugin", fi.Size())})
		}
		return nil
	})
	return out, n, err
}

// ---------- checksums ----------

const SumsFile = "SHA256SUMS"

func skipForSums(rel string) bool {
	return rel == SumsFile || strings.HasPrefix(rel, ".git/") || strings.HasPrefix(rel, ".assistantengineer/") || strings.HasPrefix(rel, "dist/") || strings.HasSuffix(rel, ".tmp")
}

// Checksums lists the SHA-256 of every source file, sorted, in the format of
// the standard `sha256sum` tool.
func Checksums(root string) ([]string, error) {
	var lines []string
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == ".git" || rel == ".assistantengineer" || rel == "dist" {
				return filepath.SkipDir
			}
			return nil
		}
		if skipForSums(rel) || !d.Type().IsRegular() {
			return nil
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			return err
		}
		lines = append(lines, hex.EncodeToString(h.Sum(nil))+"  "+rel)
		return nil
	})
	sort.Slice(lines, func(i, j int) bool { return lines[i][66:] < lines[j][66:] })
	return lines, err
}

// Verify compares the files with the published SHA256SUMS.
func Verify(root string) (ok bool, problems []Finding, err error) {
	f, err := os.Open(filepath.Join(root, SumsFile))
	if err != nil {
		return false, nil, fmt.Errorf("no %s file: this copy has no published fingerprints to compare with", SumsFile)
	}
	defer f.Close()
	want := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if l := sc.Text(); len(l) > 66 {
			want[l[66:]] = l[:64]
		}
	}
	have, err := Checksums(root)
	if err != nil {
		return false, nil, err
	}
	seen := map[string]bool{}
	for _, l := range have {
		name, sum := l[66:], l[:64]
		seen[name] = true
		w, found := want[name]
		switch {
		case !found:
			problems = append(problems, Finding{File: name, Rule: "extra-file", Message: "not in the published list"})
		case w != sum:
			problems = append(problems, Finding{File: name, Rule: "changed-file", Message: "content differs from the published fingerprint"})
		}
	}
	for name := range want {
		if !seen[name] {
			problems = append(problems, Finding{File: name, Rule: "missing-file", Message: "listed but not found"})
		}
	}
	sort.Slice(problems, func(i, j int) bool { return problems[i].File < problems[j].File })
	return len(problems) == 0, problems, nil
}
