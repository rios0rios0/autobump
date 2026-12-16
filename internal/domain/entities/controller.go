package entities

import "github.com/spf13/cobra"

// Controller is the interface that all CLI controllers must implement.
//
// Execute returns the command's failure rather than only logging it: the error is what
// makes the process exit non-zero, so a scheduled job that runs AutoBump fails with it.
type Controller interface {
	GetBind() ControllerBind
	Execute(command *cobra.Command, arguments []string) error
}

// ControllerBind holds the Cobra command metadata for a controller.
type ControllerBind struct {
	Use   string
	Short string
	Long  string
}
