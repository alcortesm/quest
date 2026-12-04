package cli

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"regexp"
	"strings"
	"time"
)

const MaxTitleBytes = 100

// Init subcommand: creates a new quest directory.
func Init(out io.Writer, title, epicDir string) error {
	switch l := len(title); {
	case l > MaxTitleBytes:
		return fmt.Errorf("title too long, max is %d bytes, got %d", MaxTitleBytes, len(title))
	case l == 0:
		return fmt.Errorf("missing title")
	}

	slog.Info("init call", "title", title, "epicDir", epicDir)

	if err := os.Chdir(epicDir); err != nil {
		return fmt.Errorf("changing directory to %q: %v", epicDir, err)
	}

	const rfc3999Hour = "200601021504"
	slugDate := time.Now().UTC().Format(rfc3999Hour)

	slugTitle := generateSlug(title)
	questDir := fmt.Sprintf("%s_%s", slugDate, slugTitle)

	if err := os.Mkdir(questDir, 0o755); err != nil {
		return fmt.Errorf("creating directory %s: %v", questDir, err)
	}

	fmt.Fprintf(out, "created quest dir at %s/%s\n", epicDir, questDir)

	return nil
}

var whitespace = regexp.MustCompile(`\s+`) // one or more whitespace

func generateSlug(s string) string {
	clean := whitespace.ReplaceAllString(s, "_")
	lower := strings.ToLower(clean)

	return lower
}
