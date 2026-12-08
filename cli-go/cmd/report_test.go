package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestMain keeps failure records and report history out of the real config
// directory: Execute records every failed command.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "whatsapp-cli-test")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_CONFIG_HOME", dir)
	os.Unsetenv("NO_BUG_REPORTS")
	os.Unsetenv("WHATSAPP_NO_BUG_REPORTS")
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// fakeGH puts a gh stub first on PATH that logs each call and answers
// `issue list` with listJSON; it returns the log path. Nothing is filed.
func fakeGH(t *testing.T, listJSON string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell stub")
	}
	binDir := t.TempDir()
	logPath := filepath.Join(binDir, "calls.log")
	script := `#!/bin/sh
echo "ARGS: $*" >> "` + logPath + `"
case "$1 $2" in
  "issue list") printf '%s' '` + listJSON + `' ;;
  "issue create") cat >> "` + logPath + `"; echo "https://github.com/piyush-gambhir/whatsapp-cli/issues/42" ;;
  "issue comment") cat >> "` + logPath + `" ;;
esac
`
	if err := os.WriteFile(filepath.Join(binDir, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return logPath
}

// execArgs runs args through Execute, which records failures.
func execArgs(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	old := osArgs
	defer func() { osArgs = old }()
	osArgs = args
	var out, errOut bytes.Buffer
	code := executeWith(&out, &errOut)
	return code, out.String(), errOut.String()
}

func TestReportBugFilesScrubbedIssueWithLastFailure(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	log := fakeGH(t, `[]`)
	srv, _ := fake(t, 400, `{"error":{"message":"Object with ID '102290129340398' for +14155550123 does not exist","type":"GraphMethodException","code":100,"error_subcode":33,"fbtrace_id":"AbCdEf123456XyZ"}}`)
	t.Setenv("WHATSAPP_GRAPH_URL", srv.URL)
	t.Setenv("WHATSAPP_ACCESS_TOKEN", "EAAG-secret")
	t.Setenv("WHATSAPP_BUSINESS_ACCOUNT_ID", "102290129340398")
	if code, _, _ := execArgs(t, "numbers", "get", "106540352242922"); code != 3 {
		t.Fatalf("expected a Graph error, got exit %d", code)
	}
	code, out, errOut := execArgs(t, "report-bug", "-t", "numbers get fails for 14155550123", "-d", "account 102290129340398, jane@acme.com")
	if code != 0 {
		t.Fatalf("%d %s", code, errOut)
	}
	var res struct{ Action, URL string }
	if err := json.Unmarshal([]byte(out), &res); err != nil || res.Action != "created" || !strings.HasSuffix(res.URL, "/issues/42") {
		t.Fatalf("result = %q (%v)", out, err)
	}
	calls, _ := os.ReadFile(log)
	c := string(calls)
	for _, want := range []string{"issue create -R piyush-gambhir/whatsapp-cli --title [whatsapp] numbers get fails for <number>",
		"--label agent-report", "whatsapp numbers get <value>", "### Error", "code 100, subcode 33", "auth: access_token"} {
		if !strings.Contains(c, want) {
			t.Errorf("gh calls lack %q:\n%s", want, c)
		}
	}
	for _, leak := range []string{"102290129340398", "106540352242922", "14155550123", "jane", "EAAG", "AbCdEf", "127.0.0.1"} {
		if strings.Contains(c, leak) {
			t.Errorf("report leaked %q:\n%s", leak, c)
		}
	}
}

func TestReportBugDryRunAndDuplicate(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	log := fakeGH(t, `[{"number":7,"title":"[whatsapp] crash on list","url":"https://github.com/piyush-gambhir/whatsapp-cli/issues/7"}]`)
	code, out, errOut := execArgs(t, "report-bug", "-t", "crash on list", "--dry-run")
	if code != 0 || !strings.Contains(out, `"title": "[whatsapp] crash on list"`) {
		t.Fatalf("dry run: %d %q %q", code, out, errOut)
	}
	if calls, _ := os.ReadFile(log); len(calls) != 0 {
		t.Fatalf("dry run called gh: %s", calls)
	}
	code, out, errOut = execArgs(t, "report-bug", "-t", "crash on list")
	if code != 0 || !strings.Contains(out, `"commented"`) || !strings.Contains(out, "/issues/7") {
		t.Fatalf("duplicate: %d %q %q", code, out, errOut)
	}
	if calls, _ := os.ReadFile(log); !strings.Contains(string(calls), "ARGS: issue comment 7") || strings.Contains(string(calls), "issue create") {
		t.Fatalf("expected a comment on #7, got:\n%s", calls)
	}
}

func TestReportBugWithoutGHPrintsLink(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("PATH", t.TempDir()) // no gh on PATH
	t.Setenv("WHATSAPP_ACCESS_TOKEN", "")
	code, out, errOut := execArgs(t, "report-bug", "-t", "something broke")
	var res struct{ Action, URL string }
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || res.Action != "link" ||
		!strings.HasPrefix(res.URL, "https://github.com/piyush-gambhir/whatsapp-cli/issues/new?") {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
}

func TestReportBugResolvesAsExternalWrite(t *testing.T) {
	for args, want := range map[string]string{"report-bug -t x": "external-write", "report-bug -t x --dry-run": "read"} {
		var out bytes.Buffer
		root := NewRoot(strings.NewReader(""), &out, &bytes.Buffer{})
		root.SetArgs(append([]string{"commands", "resolve", "--"}, strings.Fields(args)...))
		if err := root.Execute(); err != nil {
			t.Fatalf("%s: %v", args, err)
		}
		var got resolution
		if err := json.Unmarshal(out.Bytes(), &got); err != nil || got.Effect != want || !got.Conditional {
			t.Errorf("%s: %+v %v", args, got, err)
		}
	}
}

func TestReportBugRemovesTypedValuesFromError(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	fakeGH(t, `[]`)
	srv, _ := fake(t, 400, `{"error":{"message":"no template zorblaxco_promo in this account","type":"OAuthException","code":100}}`)
	t.Setenv("WHATSAPP_GRAPH_URL", srv.URL)
	t.Setenv("WHATSAPP_ACCESS_TOKEN", "EAAG-secret")
	t.Setenv("WHATSAPP_BUSINESS_ACCOUNT_ID", "1029")
	if code, _, _ := execArgs(t, "templates", "list", "--name", "zorblaxco_promo"); code == 0 {
		t.Fatal("expected a Graph error")
	}
	code, out, errOut := execArgs(t, "report-bug", "-t", "templates list fails", "--dry-run")
	if code != 0 || !strings.Contains(out, "### Error") || !strings.Contains(out, "code 100") {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	if strings.Contains(strings.ToLower(out), "zorblaxco") {
		t.Fatalf("report kept a typed value:\n%s", out)
	}
}

func TestReportBugOffSwitch(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	log := fakeGH(t, `[]`)
	srv, _ := fake(t, 400, `{"error":{"message":"Unsupported get request","type":"GraphMethodException","code":100}}`)
	t.Setenv("WHATSAPP_GRAPH_URL", srv.URL)
	t.Setenv("WHATSAPP_ACCESS_TOKEN", "EAAG-secret")
	t.Setenv("WHATSAPP_BUSINESS_ACCOUNT_ID", "1029")
	t.Setenv("WHATSAPP_NO_BUG_REPORTS", "1")
	if code, _, _ := execArgs(t, "numbers", "get", "1065"); code == 0 {
		t.Fatal("expected a Graph error")
	}
	if _, err := os.Stat(filepath.Join(cfg, "whatsapp-cli", "last-failure.json")); err == nil {
		t.Fatal("a failure was recorded with WHATSAPP_NO_BUG_REPORTS=1")
	}
	code, _, errOut := execArgs(t, "report-bug", "-t", "something broke")
	if code == 0 || !strings.Contains(errOut, "WHATSAPP_NO_BUG_REPORTS") {
		t.Fatalf("report-bug while off: %d %q", code, errOut)
	}
	if calls, _ := os.ReadFile(log); len(calls) != 0 {
		t.Fatalf("gh was called while reporting is off: %s", calls)
	}
}
