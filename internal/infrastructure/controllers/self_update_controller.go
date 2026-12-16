package controllers

import (
	"fmt"

	"github.com/rios0rios0/autobump/internal/domain/commands"
	"github.com/rios0rios0/autobump/internal/domain/entities"
	"github.com/spf13/cobra"
)

type SelfUpdateController struct {
	command commands.SelfUpdate
}

func NewSelfUpdateController(command commands.SelfUpdate) *SelfUpdateController {
	return &SelfUpdateController{command: command}
}

func (it *SelfUpdateController) GetBind() entities.ControllerBind {
	return entities.ControllerBind{
		Use:   "self-update",
		Short: "Update autobump to the latest version",
		Long:  "Download and install the latest version of autobump from GitHub releases.",
	}
}

func (it *SelfUpdateController) Execute(cmd *cobra.Command, _ []string) error {
	dryRun, err := cmd.Flags().GetBool("dry-run")
	if err != nil {
		return fmt.Errorf("failed to read --dry-run flag: %w", err)
	}

	force, err := cmd.Flags().GetBool("force")
	if err != nil {
		return fmt.Errorf("failed to read --force flag: %w", err)
	}

	if err = it.command.Execute(dryRun, force); err != nil {
		return fmt.Errorf("self-update failed: %w", err)
	}
	return nil
}

// AddFlags adds self-update-specific flags to the given Cobra command.
func (it *SelfUpdateController) AddFlags(cmd *cobra.Command) {
	cmd.Flags().Bool("dry-run", false, "Show what would be updated without performing it")
	cmd.Flags().Bool("force", false, "Skip confirmation prompts")
	cmd.Args = cobra.NoArgs
}
