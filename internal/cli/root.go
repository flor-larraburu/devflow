package cli

import "github.com/spf13/cobra"

var version = "0.1.0"

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "ragit",
		Short:         "Wrapper de git para crear Merge Requests en GitLab on-prem",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(newPushCmd())
	root.AddCommand(newGetCmd())
	root.AddCommand(newCheckCmd())
	return root
}

func Execute() error {
	return newRootCmd().Execute()
}
