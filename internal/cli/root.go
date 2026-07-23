package cli

import "github.com/spf13/cobra"

var version = "0.1.0"

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "devflow",
		Short:         "CLI profesional para gestión de Merge Requests en GitLab con tracking de tiempo en Jira",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(newUninstallCmd())
	root.AddCommand(newInitCmd())
	root.AddCommand(newConfigCmd())
	root.AddCommand(newJiraCmd())
	root.AddCommand(newPushCmd())
	root.AddCommand(newPublishCmd())
	root.AddCommand(newGetCmd())
	root.AddCommand(newMRCmd())
	root.AddCommand(newMRsCmd())
	root.AddCommand(newStaleCmd())
	root.AddCommand(newStackCmd())
	root.AddCommand(newStatusCmd())
	root.AddCommand(newLogCmd())
	root.AddCommand(newStopCmd())
	root.AddCommand(newRestartCmd())
	root.AddCommand(newPendingCmd())
	root.AddCommand(newSyncCmd())
	root.AddCommand(newHookCmd())
	root.AddCommand(newHooksCmd())
	root.AddCommand(newDoctorCmd())
	return root
}

func Execute() error {
	return newRootCmd().Execute()
}
