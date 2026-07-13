package cli

import "github.com/spf13/cobra"

func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
        Use:   "cmdx",
        Short: "cmdx saves and runs short aliases for shell commands",
        Long:  "cmdx lets you save frequently used shell commands under short names and run them quickly.",
    }

	defaultPath, err := defaultConfigPath()
	if err != nil {
		defaultPath = "commands.yaml" // Fallback to a default path if the function is unimplemented
	}

	root.PersistentFlags().StringVar(&cfgPath, "config", defaultPath, "path to the configuration file")

	root.AddCommand(newAddCmd())
	root.AddCommand(newListCmd())

	return root
}

func defaultConfigPath() (string, error) {
	// Return the default config path
	panic("unimplemented")
}

