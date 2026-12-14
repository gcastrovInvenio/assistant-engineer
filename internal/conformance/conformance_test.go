package conformance

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"

	"assistantengineer/internal/readme"
	"assistantengineer/internal/reqdoc"
)

func root(t *testing.T) string {
	t.Helper()
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		up := filepath.Dir(dir)
		if up == dir {
			t.Fatal("go.mod not found")
		}
		dir = up
	}
}

func read(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root(t), rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The plugin's own SyRS and SRS must pass the plugin's own checks.
func TestOwnRequirementDocumentsPassTheirOwnChecks(t *testing.T) {
	set, err := reqdoc.Load(filepath.Join(root(t), "docs"), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, phase := range []string{"syrs", "srs"} {
		if set.Docs[phase] == nil {
			t.Fatalf("docs/requirements has no %s document", phase)
		}
		for _, is := range reqdoc.Lint(set, phase, reqdoc.OptionsFor(phase)) {
			if is.Severity == "error" {
				t.Errorf("%s:%d %s %s: %s", is.File, is.Line, is.ID, is.Code, is.Message)
			}
		}
	}
}

// StR -> SyR -> SwR: nothing is left without something below it. (The author's
// StRS has no BR lines because no BRS was written, so StR->BR is not checked.)
func TestOwnTraceabilityHasNoGaps(t *testing.T) {
	set, err := reqdoc.Load(filepath.Join(root(t), "docs"), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, is := range reqdoc.Coverage(set) {
		t.Errorf("%s: %s", is.ID, is.Message)
	}
	for _, r := range set.Docs["srs"].Reqs {
		if len(r.Trace) == 0 {
			t.Errorf("%s has no trace", r.ID)
		}
	}
}

var testName = regexp.MustCompile(`(?m)^func (Test[A-Za-z0-9_]*)\(`)

func allTests(t *testing.T) map[string]bool {
	t.Helper()
	names := map[string]bool{}
	filepath.Walk(root(t), func(p string, info os.FileInfo, err error) error {
		if err == nil && strings.HasSuffix(p, "_test.go") {
			b, _ := os.ReadFile(p)
			for _, m := range testName.FindAllStringSubmatch(string(b), -1) {
				names[m[1]] = true
			}
		}
		return nil
	})
	return names
}

// docs/testing.md holds a table "| SwR-NN | proof |" with test names and
// "inspection:<path>" entries. Every software requirement needs a row, every
// test must exist and every inspected file must exist.
func TestEverySoftwareRequirementHasAProof(t *testing.T) {
	set, err := reqdoc.Load(filepath.Join(root(t), "docs"), nil)
	if err != nil {
		t.Fatal(err)
	}
	row := regexp.MustCompile(`(?m)^\|\s*(SwR-\d+)\s*\|\s*([^|]+?)\s*\|`)
	table := map[string]string{}
	for _, m := range row.FindAllStringSubmatch(read(t, "docs/testing.md"), -1) {
		table[m[1]] = m[2]
	}
	tests := allTests(t)
	for _, r := range set.Docs["srs"].Reqs {
		proof, ok := table[r.ID]
		if !ok {
			t.Errorf("%s has no row in docs/testing.md", r.ID)
			continue
		}
		for _, p := range strings.Split(proof, ",") {
			p = strings.Trim(strings.TrimSpace(p), "`")
			switch {
			case strings.HasPrefix(p, "inspection:"):
				if _, err := os.Stat(filepath.Join(root(t), strings.TrimPrefix(p, "inspection:"))); err != nil {
					t.Errorf("%s: inspected file %s does not exist", r.ID, p)
				}
			case tests[p]:
			default:
				t.Errorf("%s: proof %q is not a test that exists", r.ID, p)
			}
		}
		delete(table, r.ID)
	}
	var extra []string
	for id := range table {
		extra = append(extra, id)
	}
	sort.Strings(extra)
	if len(extra) > 0 {
		t.Errorf("docs/testing.md lists requirements that do not exist: %v", extra)
	}
}

func TestManifestsAndComponentsAreWellFormed(t *testing.T) { // SwR-058, SwR-060
	var plugin, market map[string]any
	if err := json.Unmarshal([]byte(read(t, ".claude-plugin/plugin.json")), &plugin); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(read(t, ".claude-plugin/marketplace.json")), &market); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"hooks/hooks.json"} {
		var v any
		if err := json.Unmarshal([]byte(read(t, f)), &v); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
	name, _ := plugin["name"].(string)
	// R-07: no standard number or name in the plugin's own name
	if name == "" || regexp.MustCompile(`(?i)iso|29148|ieee|42010`).MatchString(name) {
		t.Errorf("plugin name %q must exist and must not name a standard", name)
	}
	fm := regexp.MustCompile(`(?s)^---\nname: ([a-z0-9-]+)\ndescription: (.+?)\n---\n`)
	skills, _ := filepath.Glob(filepath.Join(root(t), "skills", "*", "SKILL.md"))
	if len(skills) < 8 {
		t.Errorf("expected the eight skills, found %d", len(skills))
	}
	for _, s := range skills {
		b, _ := os.ReadFile(s)
		m := fm.FindStringSubmatch(string(b))
		if m == nil || m[1] != filepath.Base(filepath.Dir(s)) {
			t.Errorf("%s: front matter must start with name (equal to the folder) and description", s)
		}
	}
	cmds, _ := filepath.Glob(filepath.Join(root(t), "commands", "*.md"))
	for _, c := range cmds {
		if b, _ := os.ReadFile(c); !strings.HasPrefix(string(b), "---\n") {
			t.Errorf("%s: missing front matter", c)
		}
	}
	for _, f := range []string{"README.md", "LICENSE", ".claude-plugin/icon.png"} {
		if _, err := os.Stat(filepath.Join(root(t), f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
}

// The guidance that is carried by skills rather than by code (SwR-015, 022, 034).
func TestSkillsCarryTheGuidance(t *testing.T) {
	want := map[string][]string{
		"skills/plain-language/SKILL.md":       {"One idea at a time", "Their own example", "analogy"},
		"skills/interview/SKILL.md":            {"classify", "form", "you decide for me"},
		"skills/derive-specs/SKILL.md":         {"Do not run another interview", "described by their results", "Do you approve them"},
		"skills/requirements-quality/SKILL.md": {"Trace:", "Acceptance:"},
		"skills/build-and-verify/SKILL.md":     {"board record", "done"},
		"skills/diagrams/SKILL.md":             {"```diagram"},
		"skills/formal-restatement/SKILL.md":   {"Did I understand correctly", "formal"},
	}
	for f, words := range want {
		body := strings.ToLower(read(t, f))
		for _, w := range words {
			if !strings.Contains(body, strings.ToLower(w)) {
				t.Errorf("%s no longer mentions %q", f, w)
			}
		}
	}
}

func shell(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the POSIX launcher is not run on Windows")
	}
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	return sh
}

// SwR-003: compile offline into a cache outside the plugin; reuse it afterwards.
func TestLauncherBuildsOfflineAndCaches(t *testing.T) {
	sh := shell(t)
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go")
	}
	cache := t.TempDir()
	cmd := func() ([]byte, error) {
		c := exec.Command(sh, filepath.Join(root(t), "launcher", "ae"), "version")
		c.Env = append(os.Environ(), "AE_CACHE_DIR="+cache, "GOFLAGS=", "GOPROXY=https://invalid.invalid")
		return c.CombinedOutput()
	}
	out, err := cmd()
	if err != nil || !strings.Contains(string(out), pluginVersion(t)) {
		t.Fatalf("first run must build and answer: %v %s", err, out)
	}
	var built []string
	filepath.Walk(cache, func(p string, i os.FileInfo, err error) error {
		if err == nil && !i.IsDir() && filepath.Base(p) == "assistantengineer" {
			built = append(built, p)
		}
		return nil
	})
	if len(built) != 1 {
		t.Fatalf("expected one cached program, found %v", built)
	}
	if strings.HasPrefix(built[0], root(t)) {
		t.Fatal("the program must be cached outside the plugin folder")
	}
	if out, err := cmd(); err != nil || !strings.Contains(string(out), pluginVersion(t)) {
		t.Fatalf("second run must reuse the cache: %v %s", err, out)
	}
}

// SwR-004: no Go -> JSON on stdout, exit 10, nothing installed.
func TestLauncherReportsMissingGo(t *testing.T) {
	sh := shell(t)
	bin := t.TempDir()
	dirname, err := exec.LookPath("dirname")
	if err != nil {
		t.Skip("no dirname")
	}
	os.Symlink(dirname, filepath.Join(bin, "dirname"))
	c := exec.Command(sh, filepath.Join(root(t), "launcher", "ae"), "version")
	c.Env = []string{"PATH=" + bin, "HOME=" + t.TempDir()}
	out, err := c.Output()
	ee, ok := err.(*exec.ExitError)
	if !ok || ee.ExitCode() != 10 {
		t.Fatalf("expected exit 10, got %v", err)
	}
	var m map[string]string
	if json.Unmarshal(out, &m) != nil || m["status"] != "missing_go" || m["message"] == "" {
		t.Fatalf("expected a JSON message with status missing_go: %s", out)
	}
}

// Hook script side: silent outside a project, no build triggered.
func TestHookScriptIsSilentOutsideProject(t *testing.T) {
	sh := shell(t)
	c := exec.Command(sh, filepath.Join(root(t), "hooks", "session-start.sh"))
	c.Dir = t.TempDir()
	c.Env = append(os.Environ(), "CLAUDE_PLUGIN_ROOT="+root(t), "AE_CACHE_DIR="+t.TempDir())
	out, err := c.CombinedOutput()
	if err != nil || len(out) != 0 {
		t.Fatalf("the hook must print nothing and succeed outside a project: %v %q", err, out)
	}
}

// Every relative link in the documentation must point to a file that exists.
func TestDocumentationLinksResolve(t *testing.T) {
	link := regexp.MustCompile(`\]\(([^)\s#]+)(#[^)]*)?\)`)
	var files []string
	for _, pat := range []string{"*.md", "docs/*.md", "docs/adr/*.md", "docs/requirements/*.md", "skills/*/SKILL.md", "commands/*.md"} {
		m, _ := filepath.Glob(filepath.Join(root(t), pat))
		files = append(files, m...)
	}
	if len(files) < 20 {
		t.Fatalf("expected the documentation set, found only %d files", len(files))
	}
	for _, f := range files {
		b, _ := os.ReadFile(f)
		text := regexp.MustCompile("(?s)```.*?```").ReplaceAllString(string(b), "")
		for _, m := range link.FindAllStringSubmatch(text, -1) {
			target := m[1]
			if strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
				continue
			}
			if _, err := os.Stat(filepath.Join(filepath.Dir(f), target)); err != nil {
				rel, _ := filepath.Rel(root(t), f)
				t.Errorf("%s links to %s, which does not exist", rel, target)
			}
		}
	}
}

func TestAgentInstructionsExist(t *testing.T) {
	if strings.TrimSpace(read(t, "CLAUDE.md")) != "@AGENTS.md" {
		t.Error("CLAUDE.md must only import AGENTS.md")
	}
	for _, w := range []string{"Go standard library only", "Source only", "make check"} {
		if !strings.Contains(read(t, "AGENTS.md"), w) {
			t.Errorf("AGENTS.md lost %q", w)
		}
	}
	adrs, _ := filepath.Glob(filepath.Join(root(t), "docs", "adr", "0*.md"))
	idx := read(t, "docs/adr/README.md")
	for _, a := range adrs {
		if !strings.Contains(idx, filepath.Base(a)) {
			t.Errorf("%s is not in the ADR index", filepath.Base(a))
		}
	}
}

// SwR-001: the core never imports or reads the platform layer.
func TestCoreDoesNotDependOnThePlatform(t *testing.T) { // SwR-001
	platform := regexp.MustCompile(`"(\.claude-plugin|\.codex-plugin|\.agents|commands|skills|hooks)[/"]`)
	files, _ := filepath.Glob(filepath.Join(root(t), "internal", "*", "*.go"))
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, _ := os.ReadFile(f)
		if m := platform.FindString(string(b)); m != "" {
			t.Errorf("%s reaches into the platform layer: %s", f, m)
		}
	}
}

func TestCheckSourceOnlyScript(t *testing.T) { // SwR-002
	script := filepath.Join(root(t), "scripts", "check-source-only")
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "ok.go"), []byte("package x\n"), 0o644)
	if out, err := exec.Command("sh", script, dir).CombinedOutput(); err != nil {
		t.Fatalf("a clean directory passes: %v %s", err, out)
	}
	os.WriteFile(filepath.Join(dir, "tool"), []byte("\x7fELF\x02\x01\x01\x00planted"), 0o755)
	if out, err := exec.Command("sh", script, dir).CombinedOutput(); err == nil || !strings.Contains(string(out), "tool") {
		t.Fatalf("a planted executable must fail and be named: %v %s", err, out)
	}
	os.Remove(filepath.Join(dir, "tool"))
	os.WriteFile(filepath.Join(dir, "long.go"), []byte("package x\n// "+strings.Repeat("a", 600)+"\n"), 0o644)
	if out, err := exec.Command("sh", script, dir).CombinedOutput(); err == nil || !strings.Contains(string(out), "long.go") {
		t.Fatalf("a line over 500 characters must fail: %v %s", err, out)
	}
	if out, err := exec.Command("sh", script, root(t)).CombinedOutput(); err != nil {
		t.Fatalf("the repository itself must pass: %s", out)
	}
}

func TestGoModHasNoDependencies(t *testing.T) { // SwR-003
	mod := read(t, "go.mod")
	if !regexp.MustCompile(`(?m)^go 1\.22(\.\d+)?$`).MatchString(mod) || strings.Contains(mod, "require") {
		t.Fatalf("go.mod must declare go 1.22 and no dependency:\n%s", mod)
	}
}

func TestSecurityStatementHasItsThreeSections(t *testing.T) { // SwR-059
	s := strings.ToLower(read(t, "SECURITY.md"))
	for _, h := range []string{"## what the plugin does", "## which files it writes", "## what it cannot control"} {
		if !strings.Contains(s, h) {
			t.Errorf("SECURITY.md lacks %q", h)
		}
	}
}

func TestPluginManifestDeclaresNoNetwork(t *testing.T) { // SwR-060
	var m struct {
		Network     struct{ Hosts []string } `json:"network"`
		Permissions any                      `json:"permissions"`
	}
	json.Unmarshal([]byte(read(t, ".claude-plugin/plugin.json")), &m)
	if len(m.Network.Hosts) != 0 {
		t.Fatal("the plugin declares no outside hosts")
	}
}

func TestContinuousIntegrationBlocksOnTheSecurityTests(t *testing.T) { // SwR-058
	for _, f := range []string{".github/workflows/ci.yml", ".github/workflows/release.yml"} {
		w := read(t, f)
		if !strings.Contains(w, "go test") || !strings.Contains(w, "check-source-only") {
			t.Errorf("%s must run the tests and the source-only check", f)
		}
	}
}

// docs/requirements/tests.json reproduces the table of docs/testing.md (SwR-062).
func TestTestsJSONMatchesTheProofTable(t *testing.T) { // SwR-062
	var file struct {
		Tests []struct {
			ID     string   `json:"id"`
			Covers []string `json:"covers"`
		} `json:"tests"`
	}
	if err := json.Unmarshal([]byte(read(t, "docs/requirements/tests.json")), &file); err != nil {
		t.Fatal(err)
	}
	covered := map[string]bool{}
	for _, x := range file.Tests {
		for _, c := range x.Covers {
			covered[c] = true
		}
	}
	set, err := reqdoc.Load(filepath.Join(root(t), "docs"), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range set.Docs["srs"].Reqs {
		if !covered[r.ID] {
			t.Errorf("%s has no test in tests.json", r.ID)
		}
	}
	row := regexp.MustCompile(`(?m)^\|\s*(SwR-\d+)\s*\|`)
	for _, m := range row.FindAllStringSubmatch(read(t, "docs/testing.md"), -1) {
		if !covered[m[1]] {
			t.Errorf("%s is in docs/testing.md but not in tests.json", m[1])
		}
	}
}

// The README of the user's project: centred title in words, links that exist (SwR-080).
func TestReadmeTitleAndLinksInConformance(t *testing.T) { // SwR-080
	for in, want := range map[string]string{"Apple": "Apple", "assistant-engineer": "Assistant Engineer", "neurodivergent_ultimate_agent": "Neurodivergent Ultimate Agent", "AssistantEngineer": "Assistant Engineer", "My App": "My App"} {
		if got := readme.Title(in); got != want {
			t.Errorf("Title(%q) = %q, want %q", in, got, want)
		}
	}
	out := readme.Build(readme.Input{Name: "assistant-engineer", Language: "en", Purpose: "Turn an idea into documents.", Files: []string{"requirements/BRS.md"}})
	if !strings.HasPrefix(out, `<h1 align="center">Assistant Engineer</h1>`) {
		t.Errorf("the title must be centred: %.60s", out)
	}
	if strings.Contains(out, "requirements/SRS.md") {
		t.Error("it links to a file that was not listed as existing")
	}
}

// SwR-086: the user sees one command; every skill is hidden from the menu.
func TestOnlyStartIsExposed(t *testing.T) { // SwR-086
	cmds, _ := filepath.Glob(filepath.Join(root(t), "commands", "*.md"))
	if len(cmds) != 1 || filepath.Base(cmds[0]) != "start.md" {
		t.Errorf("commands/ must contain only start.md, found %v", cmds)
	}
	skills, _ := filepath.Glob(filepath.Join(root(t), "skills", "*", "SKILL.md"))
	for _, s := range skills {
		b, _ := os.ReadFile(s)
		head := strings.SplitN(string(b), "\n---\n", 2)[0]
		if !strings.Contains(head, "user-invocable: false") {
			t.Errorf("%s must declare user-invocable: false", s)
		}
	}
}

// SwR-087: the rules that came out of the first real use are written in the skills.
func TestGuidanceCarriesTheNewRules(t *testing.T) { // SwR-087
	main := strings.ToLower(read(t, "skills/assistantengineer/SKILL.md"))
	for _, w := range []string{"say status once", "never repeat a status message", "the user does not read the documents", "formal-restatement", "askuserquestion", "snake_case", "the helper's output is for you only", "never ask again something already answered"} {
		if !strings.Contains(main, w) {
			t.Errorf("the main skill no longer says %q", w)
		}
	}
	for _, f := range []string{"README.md", "docs/user-guide.md"} {
		if !strings.Contains(read(t, f), "/goal") {
			t.Errorf("%s must explain /goal", f)
		}
	}
}

// versionOf reads a "version" field from a JSON manifest.
func versionOf(t *testing.T, rel string) (string, map[string]any) {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(read(t, rel)), &m); err != nil {
		t.Fatalf("%s: %v", rel, err)
	}
	v, _ := m["version"].(string)
	return v, m
}

// SwR-090: the Codex package has the same name and version as the Claude Code
// one, and declares no network, no MCP server and no app.
func TestCodexManifestsAreWellFormed(t *testing.T) { // SwR-090
	claudeVersion, claude := versionOf(t, ".claude-plugin/plugin.json")
	codexVersion, codex := versionOf(t, ".codex-plugin/plugin.json")
	cli := regexp.MustCompile(`const Version = "([0-9.]+)"`).FindStringSubmatch(read(t, "internal/cli/cli.go"))
	if cli == nil || cli[1] != claudeVersion || codexVersion != claudeVersion {
		t.Errorf("versions differ: program %v, claude %s, codex %s", cli, claudeVersion, codexVersion)
	}
	if codex["name"] != claude["name"] {
		t.Errorf("plugin names differ: %v and %v", codex["name"], claude["name"])
	}
	raw := read(t, ".codex-plugin/plugin.json") + read(t, ".agents/plugins/marketplace.json")
	for _, bad := range []string{"mcpServers", "\"apps\"", "http://", "https://"} {
		if strings.Contains(raw, bad) {
			t.Errorf("the Codex package must not contain %s", bad)
		}
	}
	for _, key := range []string{"skills", "hooks"} {
		path, _ := codex[key].(string)
		if path == "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(root(t), filepath.FromSlash(path))); err != nil {
			t.Errorf("the Codex manifest points %s at %s, which does not exist", key, path)
		}
	}
	mv, market := versionOf(t, ".agents/plugins/marketplace.json")
	_ = mv
	plugins, _ := market["plugins"].([]any)
	if len(plugins) != 1 {
		t.Fatalf("the Codex catalogue lists one plugin, found %d", len(plugins))
	}
	entry, _ := plugins[0].(map[string]any)
	if entry["name"] != claude["name"] {
		t.Errorf("the catalogue names %v, the plugin is %v", entry["name"], claude["name"])
	}
}

// SwR-091: no skill depends only on a variable that one host defines.
func TestGuidanceIsHostNeutral(t *testing.T) { // SwR-091
	skills, _ := filepath.Glob(filepath.Join(root(t), "skills", "*", "SKILL.md"))
	for _, f := range skills {
		b, _ := os.ReadFile(f)
		if strings.Contains(string(b), `sh "${CLAUDE_PLUGIN_ROOT}`) {
			t.Errorf("%s runs the launcher only through ${CLAUDE_PLUGIN_ROOT}", f)
		}
	}
	main := read(t, "skills/assistantengineer/SKILL.md")
	for _, w := range []string{`sh "<root>/launcher/ae"`, "two levels above", "${CLAUDE_PLUGIN_ROOT}", "numbered list", "AskUserQuestion"} {
		if !strings.Contains(main, w) {
			t.Errorf("the main skill no longer says %q", w)
		}
	}
	if !strings.Contains(read(t, "skills/build-and-verify/SKILL.md"), `sh "<root>/launcher/ae"`) {
		t.Error("build-and-verify must use <root> for the launcher")
	}
}

// SwR-092: the first build writes nothing outside the project folder, even when
// the user's home folder is empty and Go's default cache would have to go there.
func TestLauncherBuildsInsideTheProject(t *testing.T) { // SwR-092
	sh := shell(t)
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go")
	}
	script := read(t, "launcher/ae")
	for _, w := range []string{"GOCACHE=", "GOTMPDIR=", "GOPATH=", "XDG_CONFIG_HOME=", "-buildvcs=false"} {
		if !strings.Contains(script, w) {
			t.Errorf("launcher/ae no longer sets %s", w)
		}
	}
	home := t.TempDir()
	project := t.TempDir()
	var env []string
	for _, kv := range os.Environ() {
		switch strings.SplitN(kv, "=", 2)[0] {
		case "HOME", "XDG_CACHE_HOME", "GOCACHE", "GOPATH", "GOMODCACHE", "GOFLAGS", "GOTMPDIR", "AE_CACHE_DIR", "AE_PROJECT_DIR":
		default:
			env = append(env, kv)
		}
	}
	c := exec.Command(sh, filepath.Join(root(t), "launcher", "ae"), "--dir", project, "version")
	c.Env = append(env, "HOME="+home)
	if out, err := c.CombinedOutput(); err != nil || !strings.Contains(string(out), pluginVersion(t)) {
		t.Fatalf("the first run must build and answer: %v %s", err, out)
	}
	if left, _ := os.ReadDir(home); len(left) != 0 {
		t.Errorf("the build wrote into the home folder: %v", left)
	}
	if _, err := os.Stat(filepath.Join(project, ".assistantengineer", "bin")); err != nil {
		t.Errorf("the program must be cached inside the project: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".assistantengineer", "bin", "scratch")); err == nil {
		t.Error("the scratch folder must be removed after a successful build")
	}
}

// SwR-093: the Codex hook file and the script that it starts.
func TestCodexHookFileAndScript(t *testing.T) { // SwR-093
	var cfg struct {
		Hooks map[string][]struct {
			Matcher string
			Hooks   []struct{ Type, Command string }
		}
	}
	if err := json.Unmarshal([]byte(read(t, "hooks/codex-hooks.json")), &cfg); err != nil {
		t.Fatal(err)
	}
	groups := cfg.Hooks["SessionStart"]
	if len(groups) != 1 || len(groups[0].Hooks) != 1 || !strings.Contains(groups[0].Hooks[0].Command, "${PLUGIN_ROOT}/hooks/session-start.sh") {
		t.Fatalf("the Codex hook must start session-start.sh through ${PLUGIN_ROOT}: %+v", cfg)
	}
	script := read(t, "hooks/session-start.sh")
	if strings.Contains(script, "CLAUDE_PLUGIN_ROOT") {
		t.Error("session-start.sh must find the plugin from its own location, not from a host variable")
	}
	// silent outside a project, with no host variable at all
	sh := shell(t)
	c := exec.Command(sh, filepath.Join(root(t), "hooks", "session-start.sh"))
	c.Dir = t.TempDir()
	c.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir()}
	if out, err := c.CombinedOutput(); err != nil || len(out) != 0 {
		t.Fatalf("the hook must print nothing and succeed outside a project: %v %q", err, out)
	}
}

// pluginVersion is the version in the plugin manifest, so these tests keep
// working when a release changes it.
func pluginVersion(t *testing.T) string {
	t.Helper()
	var m struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal([]byte(read(t, ".claude-plugin/plugin.json")), &m); err != nil || m.Version == "" {
		t.Fatal("the plugin manifest has no version")
	}
	return m.Version
}
