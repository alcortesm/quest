package cobra

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/alcortesm/quest/internal/cli"
)

// Do is the main entry point of the quest cli.
func Do(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if args == nil {
		args = []string{} // nil makes cobra fallback to os.Args
	}

	root := newRootCmd()
	root.SetArgs(args[1:])
	root.SetIn(stdin)
	root.SetOut(stdout)
	root.SetErr(stderr)

	return root.Execute()
}

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "quest",
		Short:         "Manage quest directories for you.",
		SilenceUsage:  true, // don't dump usage on every runtime error
		SilenceErrors: true, // main prints the error, not cobra
	}

	root.AddCommand(newVersionCmd())
	root.AddCommand(newInitCmd())

	return root
}

func newVersionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "version",
		Short: "show version information",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cli.Version(cmd.OutOrStdout())
		},
	}

	return cmd
}

func newInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "initialises a new quest directory",
		RunE: func(cmd *cobra.Command, _ []string) error {
			title, err := cmd.Flags().GetString("title")
			if err != nil {
				return fmt.Errorf("getting title flag: %v", err)
			}

			epicDir, err := cmd.Flags().GetString("epic")
			if err != nil {
				return fmt.Errorf("getting epic flag: %v", err)
			}

			return cli.Init(cmd.OutOrStdout(), title, epicDir)
		},
	}

	cmd.Flags().String("title", "", "the title of the quest (required)")
	cmd.MarkFlagRequired("title")
	cmd.Flags().String("epic", ".", "the epic directory")

	return cmd
}
