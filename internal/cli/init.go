package cli

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"
)

const MaxTitleBytes = 100

// Init subcommand: creates a new quest directory.
func Init(out io.Writer, title string) error {
	if len(title) > MaxTitleBytes {
		return fmt.Errorf("title too long, max is %d bytes, got %d", MaxTitleBytes, len(title))
	}

	epicDirName := "."
	if err := os.Chdir(epicDirName); err != nil {
		return fmt.Errorf("changing directory to %q: %v", epicDirName, err)
	}

	const rfc3999Hour = "200601021504"
	slugDate := time.Now().UTC().Format(rfc3999Hour)

	slugTitle := generateSlug(title)
	dirName := fmt.Sprintf("%s_%s", slugDate, slugTitle)

	if err := os.Mkdir(dirName, 0o755); err != nil {
		return fmt.Errorf("creating directory %s: %v", epicDirName, err)
	}

	return nil
}

var whitespace = regexp.MustCompile(`\s+`) // one or more whitespace

func generateSlug(s string) string {
	clean := whitespace.ReplaceAllString(s, "_")
	lower := strings.ToLower(clean)

	return lower
}
