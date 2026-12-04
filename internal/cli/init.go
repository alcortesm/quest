package cli

import (
	"fmt"
	"io"
	"os"
	"time"
)

// Init subcommand: creates a new quest directory.
func Init(out io.Writer) error {
	epicDirName := "."
	if err := os.Chdir(epicDirName); err != nil {
		return fmt.Errorf("changing directory to %q: %v", epicDirName, err)
	}

	const rfc3999Hour = "200601021504"
	slugDate := time.Now().UTC().Format(rfc3999Hour)
	slugTitle := "test_slug_name"
	dirName := fmt.Sprintf("%s_%s", slugDate, slugTitle)

	if err := os.Mkdir(dirName, 0o755); err != nil {
		return fmt.Errorf("creating directory %s: %v", epicDirName, err)
	}

	return nil
}
