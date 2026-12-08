package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/piyush-gambhir/whatsapp-cli/cli-go/internal/build"
	"github.com/piyush-gambhir/whatsapp-cli/cli-go/internal/graph"
	"github.com/piyush-gambhir/whatsapp-cli/cli-go/internal/report"
)

// reportRepo receives bug reports.
const reportRepo = "piyush-gambhir/whatsapp-cli"

// recentFailure is how old the last failure may be and still be attached by default.
const recentFailure = 15 * time.Minute

// stateDir is where report-bug keeps the last failure and its rate limit. The
// CLI has no config file (settings come from the environment), so this follows
// the sibling CLIs: $XDG_CONFIG_HOME/whatsapp-cli, else ~/.config/whatsapp-cli.
func stateDir() string {
	if base := os.Getenv("XDG_CONFIG_HOME"); base != "" {
		return filepath.Join(base, "whatsapp-cli")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "whatsapp-cli")
}

// reportConfig describes this CLI to the report package. graph.facebook.com
// is the same for everyone; phone numbers and account ids in errors are
// scrubbed as long numbers.
func reportConfig() report.Config {
	return report.Config{
		App:          "whatsapp",
		Repo:         reportRepo,
		Dir:          stateDir(),
		Version:      build.Version,
		Commit:       build.Commit,
		Auth:         reportAuthType(),
		AllowedHosts: []string{"graph.facebook.com", "github.com"},
	}
}

// reportAuthType names the auth method in use, never the credential.
func reportAuthType() string {
	if os.Getenv("WHATSAPP_ACCESS_TOKEN") != "" {
		return "access_token"
	}
	return ""
}

func (a *app) reportBugCmd() *cobra.Command {
	var title, desc string
	var noLast, last, dryRun bool
	c := &cobra.Command{
		Use:     "report-bug",
		Aliases: []string{"bug"},
		Short:   "Report a bug in this CLI to its maintainers (scrubbed GitHub issue)",
		Long: `Report a bug in this CLI as a public GitHub issue on ` + reportRepo + `.

Use it when the CLI itself misbehaves: a crash, wrong or missing output, a
confusing error, a flag that does not work, or a missing feature you needed.
Not for token or permission problems, typos, or Meta outages.

The last failed whatsapp command (if it failed in the last 15 minutes) is
attached automatically. Everything is scrubbed before it leaves your machine:
the command keeps only its words and flag names, and tokens, emails, URLs,
hosts, IPs, phone numbers, account and phone number ids, and quoted text are
removed from the error and from your title and description, as are the values
you typed if Meta echoes them back. The report includes the CLI version, OS
and auth method, never your account.

Reports are public. To turn reporting off, set NO_BUG_REPORTS=1 (every CLI by
this author) or WHATSAPP_NO_BUG_REPORTS=1 (this one): nothing is recorded and
report-bug refuses to file.

The CLI stays read-only for WhatsApp: this command writes to GitHub, not to
WhatsApp, needs no WhatsApp credentials, and sends nothing to Meta.

Filed with the GitHub CLI (gh) when it is installed and signed in; an open
report with the same title gets a comment instead of a duplicate. Without gh,
a prefilled link to open the issue is printed. At most 5 reports a day.`,
		Example: `  whatsapp report-bug -t "templates list ignores --category" -d "Ran templates list --category utility; got marketing templates"
  whatsapp report-bug -t "crash on analytics pricing" --dry-run`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			rc := reportConfig()
			r := report.Report{Title: title, Description: desc}
			if !noLast {
				f, err := report.LastFailure(rc)
				switch {
				case err == nil && (last || failedRecently(f.At)):
					r.Failure = f
				case last:
					return err
				}
			}
			if dryRun {
				t, body := report.Preview(rc, r)
				return a.print(map[string]any{"title": t, "body": body, "repo": rc.Repo})
			}
			res, err := report.Submit(rc, r)
			if err != nil {
				return err
			}
			switch res.Action {
			case "created":
				fmt.Fprintf(a.errOut, "Filed %s\n", res.URL)
			case "commented":
				fmt.Fprintf(a.errOut, "An open report has the same title; added this occurrence to %s\n", res.URL)
			default:
				fmt.Fprintln(a.errOut, "GitHub CLI (gh) is not available or not signed in. Open this link to file the report:")
			}
			return a.print(res)
		},
	}
	c.Flags().StringVarP(&title, "title", "t", "", "one line: what broke (required)")
	c.Flags().StringVarP(&desc, "description", "d", "", "what you ran, what you expected, what happened instead")
	c.Flags().BoolVar(&last, "last", false, "attach the last failed command even if it is older than 15 minutes")
	c.Flags().BoolVar(&noLast, "no-last", false, "do not attach the last failed command")
	c.Flags().BoolVar(&dryRun, "dry-run", false, "show the report without filing it")
	c.MarkFlagsMutuallyExclusive("last", "no-last")
	return c
}

func failedRecently(at string) bool {
	t, err := time.Parse(time.RFC3339, at)
	return err == nil && time.Since(t) < recentFailure
}

// maskedCommandLine renders args with every value replaced, for bug reports,
// and returns the values so they can be removed from the error text too.
func maskedCommandLine(root *cobra.Command, args []string) (string, []string) {
	cur := root
	isCommand := func(word string, _ int) bool {
		for _, c := range cur.Commands() {
			if c.Name() == word || slices.Contains(c.Aliases, word) {
				cur = c
				return true
			}
		}
		return false
	}
	takesValue := func(name string) bool {
		for c := cur; c != nil; c = c.Parent() {
			for _, fs := range []*pflag.FlagSet{c.Flags(), c.PersistentFlags()} {
				var f *pflag.Flag
				if len(name) == 1 {
					f = fs.ShorthandLookup(name)
				} else {
					f = fs.Lookup(name)
				}
				if f != nil {
					return f.NoOptDefVal == ""
				}
			}
		}
		return false
	}
	return report.MaskArgsValues("whatsapp", args, isCommand, takesValue)
}

// recordFailure keeps a scrubbed copy of a failed command for report-bug.
// Graph errors are recorded without their trace id.
func recordFailure(root *cobra.Command, args []string, err error) {
	if len(args) > 0 && (args[0] == "report-bug" || args[0] == "bug") {
		return
	}
	if apiErr, ok := errors.AsType[*graph.Error](err); ok {
		err = fmt.Errorf("graph API %d (code %d, subcode %d, type %s): %s", apiErr.Status, apiErr.Code, apiErr.Subcode, apiErr.Type, apiErr.Message)
	}
	rc := reportConfig()
	masked, values := maskedCommandLine(root, args)
	rc.Values = values
	report.RecordFailure(rc, masked, err)
}
