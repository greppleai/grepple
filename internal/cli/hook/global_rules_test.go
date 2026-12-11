package hook

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const hookRuleTemplate = `version: 1
id: %s
engine: gritql-v1
include: ["**/*.go"]
severity: warning
message: "matched %s"
query: |
  language go
  %s
`

const gotoSource = "package demo\nfunc demo() {\n\tgoto done\ndone:\n\treturn\n}\n"

func writeHookRule(t *testing.T, directory, id, query string) {
	t.Helper()
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	content := fmt.Sprintf(hookRuleTemplate, id, id, query)
	if err := os.WriteFile(filepath.Join(directory, id+".yaml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func configureSharedRules(t *testing.T, directory string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings.json")
	content := fmt.Sprintf(`{"anchors":{},"hooks":{"rules_dir":%q}}`, directory)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GREPPLE_SETTINGS", path)
}

func TestHookMergesRepositoryAndSharedRules(t *testing.T) {
	root := testHookRepository(t)
	writeHookTestFile(t, root, "demo.go", gotoSource)
	shared := t.TempDir()
	writeHookRule(t, shared, "shared-goto", "goto_statement()")
	configureSharedRules(t, shared)
	report, status, err := runHookTest(t, "--all")
	if err != nil || status != 1 || report.Mode != "all" {
		t.Fatalf("merged: report=%+v status=%d err=%v", report, status, err)
	}
	if len(report.Findings) != 1 || report.Findings[0].ID != "shared-goto" || report.Findings[0].Path != "demo.go" {
		t.Fatalf("merged findings=%+v", report.Findings)
	}
	if strings.Join(report.Hooks, ",") != "go-direct-dot-import,go-empty-if,shared-goto" {
		t.Fatalf("merged hooks=%v", report.Hooks)
	}
}

func TestHookRunsSharedRulesWithoutRepositoryDirectory(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("GREPPLE_CACHE_DIR", t.TempDir())
	writeHookTestFile(t, root, "demo.go", gotoSource)
	shared := t.TempDir()
	writeHookRule(t, shared, "shared-goto", "goto_statement()")
	configureSharedRules(t, shared)
	report, status, err := runHookTest(t, "--all")
	if err != nil || status != 1 {
		t.Fatalf("shared only: report=%+v status=%d err=%v", report, status, err)
	}
	if len(report.Findings) != 1 || report.Findings[0].ID != "shared-goto" || report.Findings[0].Path != "demo.go" {
		t.Fatalf("shared only findings=%+v", report.Findings)
	}
}

func TestHookSharedOnlyCheckoutFromSubdirectoryUsesGitRoot(t *testing.T) {
	root := t.TempDir()
	gitHookTest(t, root, "init")
	t.Setenv("GREPPLE_CACHE_DIR", t.TempDir())
	writeHookTestFile(t, root, "a.go", gotoSource)
	subdirectory := filepath.Join(root, "sub")
	if err := os.MkdirAll(subdirectory, 0o755); err != nil {
		t.Fatal(err)
	}
	shared := t.TempDir()
	writeHookRule(t, shared, "shared-goto", "goto_statement()")
	configureSharedRules(t, shared)
	t.Chdir(subdirectory)
	report, status, err := runHookTest(t, "--all")
	if err != nil || status != 1 || report.Files != 1 {
		t.Fatalf("subdirectory all: report=%+v status=%d err=%v", report, status, err)
	}
	if len(report.Findings) != 1 || report.Findings[0].Path != "a.go" {
		t.Fatalf("subdirectory all findings=%+v", report.Findings)
	}
	changed, changedStatus, changedErr := runHookTest(t)
	if changedErr != nil || changedStatus != 1 || changed.Mode != "changed" {
		t.Fatalf("subdirectory changed: report=%+v status=%d err=%v", changed, changedStatus, changedErr)
	}
	if len(changed.Findings) != 1 || changed.Findings[0].Path != "a.go" {
		t.Fatalf("subdirectory changed findings=%+v", changed.Findings)
	}
}

func TestHookDoesNotAdoptAncestorSharedRulesAsScanRoot(t *testing.T) {
	base := t.TempDir()
	shared := filepath.Join(base, ".grepple", "hooks")
	writeHookRule(t, shared, "shared-goto", "goto_statement()")
	checkout := filepath.Join(base, "src", "repo")
	writeHookTestFile(t, checkout, "a.go", gotoSource)
	gitHookTest(t, checkout, "init")
	writeHookTestFile(t, filepath.Join(base, "other"), "b.go", gotoSource)
	t.Chdir(checkout)
	t.Setenv("GREPPLE_CACHE_DIR", t.TempDir())
	configureSharedRules(t, shared)
	report, status, err := runHookTest(t, "--all")
	if err != nil || status != 1 {
		t.Fatalf("ancestor rules: report=%+v status=%d err=%v", report, status, err)
	}
	if len(report.Findings) != 1 || report.Findings[0].Path != "a.go" {
		t.Fatalf("ancestor rules findings=%+v", report.Findings)
	}
}

func TestHookKeepsModuleRootWhenSharedDirectoryIsItsOwnHooks(t *testing.T) {
	monorepo := t.TempDir()
	gitHookTest(t, monorepo, "init")
	service := filepath.Join(monorepo, "svc")
	writeHookRule(t, filepath.Join(service, ".grepple", "hooks"), "service-goto", "goto_statement()")
	writeHookTestFile(t, filepath.Join(service, "pkg"), "a.go", gotoSource)
	writeHookTestFile(t, filepath.Join(monorepo, "other"), "b.go", gotoSource)
	t.Setenv("GREPPLE_CACHE_DIR", t.TempDir())
	configureSharedRules(t, filepath.Join(service, ".grepple", "hooks"))
	t.Chdir(filepath.Join(service, "pkg"))
	report, status, err := runHookTest(t, "--all")
	if err != nil || status != 1 {
		t.Fatalf("module root: report=%+v status=%d err=%v", report, status, err)
	}
	if len(report.Findings) != 1 || report.Findings[0].Path != "pkg/a.go" {
		t.Fatalf("module root findings=%+v", report.Findings)
	}
}

func TestCheckRepositoryRelationUsesSharedRules(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("GREPPLE_CACHE_DIR", t.TempDir())
	writeHookTestFile(t, root, "a/one.ts", "const shared = 1;\n")
	writeHookTestFile(t, root, "b/two.ts", "const shared = 2;\n")
	shared := t.TempDir()
	if err := os.WriteFile(filepath.Join(shared, "duplicate-symbol.yaml"), []byte(duplicateHookYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	configureSharedRules(t, shared)
	findings, err := CheckRepositoryRelation(context.Background(), root, "duplicate-symbol")
	if err != nil || len(findings) != 2 {
		t.Fatalf("shared relation findings=%+v err=%v", findings, err)
	}
}

func TestCheckRepositoryFileRuleUsesSharedRules(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("GREPPLE_CACHE_DIR", t.TempDir())
	writeHookTestFile(t, root, "a.go", gotoSource)
	shared := t.TempDir()
	writeHookRule(t, shared, "shared-goto", "goto_statement()")
	configureSharedRules(t, shared)
	findings, err := CheckRepositoryFileRule(context.Background(), root, "shared-goto")
	if err != nil || len(findings) != 1 || findings[0].Path != "a.go" {
		t.Fatalf("shared file rule findings=%+v err=%v", findings, err)
	}
}

func TestRepositoryRootSharedOnlyUsesGitRoot(t *testing.T) {
	root := t.TempDir()
	gitHookTest(t, root, "init")
	packageDirectory := filepath.Join(root, "pkg")
	writeHookTestFile(t, packageDirectory, "a.go", gotoSource)
	shared := t.TempDir()
	writeHookRule(t, shared, "shared-goto", "goto_statement()")
	configureSharedRules(t, shared)
	resolved, err := RepositoryRoot(packageDirectory)
	if err != nil || resolved != root {
		t.Fatalf("repository root=%q err=%v", resolved, err)
	}
}

func TestRepositoryRootRejectsMissingStart(t *testing.T) {
	shared := t.TempDir()
	writeHookRule(t, shared, "shared-goto", "goto_statement()")
	configureSharedRules(t, shared)
	if _, err := RepositoryRoot(filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Fatal("missing start directory accepted")
	}
}

func TestCheckRepositoryRelationRejectsFileStart(t *testing.T) {
	shared := t.TempDir()
	writeHookRule(t, shared, "shared-goto", "goto_statement()")
	configureSharedRules(t, shared)
	file := filepath.Join(t.TempDir(), "a.go")
	if err := os.WriteFile(file, []byte("package demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := CheckRepositoryRelation(context.Background(), file, "shared-goto"); err == nil {
		t.Fatal("file used as a hook start")
	}
}

func TestHookRejectsDuplicateIdentifierAcrossDirectories(t *testing.T) {
	root := testHookRepository(t)
	writeHookTestFile(t, root, "demo.go", "package demo\n")
	shared := t.TempDir()
	writeHookRule(t, shared, "go-empty-if", "if_statement()")
	configureSharedRules(t, shared)
	_, _, err := runHookTest(t, "--all")
	if err == nil {
		t.Fatal("duplicate identifier accepted")
	}
	repositoryRule := filepath.Join(root, ".grepple", "hooks", "go-empty-if.yaml")
	sharedRule := filepath.Join(shared, "go-empty-if.yaml")
	message := err.Error()
	if !strings.Contains(message, repositoryRule) || !strings.Contains(message, sharedRule) {
		t.Fatalf("duplicate identifier error does not name both files: %v", err)
	}
	if strings.Index(message, sharedRule) > strings.Index(message, repositoryRule) {
		t.Fatalf("shared rules loaded before repository rules: %v", err)
	}
}

func TestHookAcceptsSharedDirectoryEqualRepository(t *testing.T) {
	root := testHookRepository(t)
	writeHookTestFile(t, root, "demo.go", "package demo\n")
	writeHookTestFile(t, root, "sub/nested.go", gotoSource)
	repositoryRules := filepath.Join(root, ".grepple", "hooks")
	alias := filepath.Join(t.TempDir(), "hooks-alias")
	if err := os.Symlink(repositoryRules, alias); err != nil {
		t.Fatal(err)
	}
	for _, directory := range []string{repositoryRules, repositoryRules + string(os.PathSeparator), alias} {
		configureSharedRules(t, directory)
		report, status, err := runHookTest(t, "--all")
		if err != nil || status != 0 {
			t.Fatalf("shared %q: report=%+v status=%d err=%v", directory, report, status, err)
		}
		if strings.Join(report.Hooks, ",") != "go-direct-dot-import,go-empty-if" {
			t.Fatalf("shared %q hooks=%v", directory, report.Hooks)
		}
	}
}

func TestHookKeepsRepositoryRootFromSubdirectoryWhenSharedDirectoryIsItsOwnHooks(t *testing.T) {
	root := testHookRepository(t)
	writeHookTestFile(t, root, "sub/nested.go", "package demo\nfunc demo() {\n\tif true {}\n}\n")
	t.Chdir(filepath.Join(root, "sub"))
	t.Setenv("GREPPLE_CACHE_DIR", t.TempDir())
	configureSharedRules(t, filepath.Join(root, ".grepple", "hooks"))
	report, status, err := runHookTest(t, "--all")
	if err != nil || status != 1 {
		t.Fatalf("equal directory from subdirectory: report=%+v status=%d err=%v", report, status, err)
	}
	if len(report.Findings) != 1 || report.Findings[0].Path != "sub/nested.go" {
		t.Fatalf("equal directory from subdirectory findings=%+v", report.Findings)
	}
}

func TestHookRejectsSharedDirectoryThatIsAFile(t *testing.T) {
	root := testHookRepository(t)
	writeHookTestFile(t, root, "demo.go", "package demo\n")
	file := filepath.Join(t.TempDir(), "rules.yaml")
	if err := os.WriteFile(file, []byte("version: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	configureSharedRules(t, file)
	_, _, err := runHookTest(t, "--all")
	if err == nil || !strings.Contains(err.Error(), "is not a directory") {
		t.Fatalf("shared file: err=%v", err)
	}
}

func TestHookRejectsRelativeSharedDirectory(t *testing.T) {
	root := testHookRepository(t)
	writeHookTestFile(t, root, "demo.go", "package demo\n")
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"anchors":{},"hooks":{"rules_dir":"rules"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GREPPLE_SETTINGS", path)
	_, _, err := runHookTest(t, "--all")
	if err == nil || !strings.Contains(err.Error(), "absolute") {
		t.Fatalf("relative rules dir: err=%v", err)
	}
}

func TestHookRejectsMissingSharedDirectory(t *testing.T) {
	root := testHookRepository(t)
	writeHookTestFile(t, root, "demo.go", "package demo\n")
	configureSharedRules(t, filepath.Join(root, "absent"))
	_, _, err := runHookTest(t, "--all")
	if err == nil || !strings.Contains(err.Error(), "rules_dir") {
		t.Fatalf("missing shared directory: err=%v", err)
	}
}

func TestHookReportsUnreadableRepositoryConfiguration(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permission checks do not apply to root")
	}
	root := testHookRepository(t)
	writeHookTestFile(t, root, "demo.go", "package demo\n")
	shared := t.TempDir()
	writeHookRule(t, shared, "shared-goto", "goto_statement()")
	configureSharedRules(t, shared)
	configuration := filepath.Join(root, ".grepple")
	t.Cleanup(func() { _ = os.Chmod(configuration, 0o755) })
	if err := os.Chmod(configuration, 0o000); err != nil {
		t.Fatal(err)
	}
	_, _, err := runHookTest(t, "--all")
	if err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("unreadable configuration: err=%v", err)
	}
}
