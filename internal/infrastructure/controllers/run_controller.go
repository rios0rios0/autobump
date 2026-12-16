package controllers

import (
	"errors"
	"fmt"

	logger "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"

	"github.com/rios0rios0/autobump/internal/domain/commands"
	"github.com/rios0rios0/autobump/internal/domain/entities"
	infraRepos "github.com/rios0rios0/autobump/internal/infrastructure/repositories"
)

var (
	// ErrNoProvidersOrProjects is returned when the configuration gives `run` nothing to process.
	ErrNoProvidersOrProjects = errors.New(
		"no 'providers' or 'projects' configured; add at least one section to the config file",
	)

	// ErrRunFailed heads the summary a run ends with when anything in it failed: the lines
	// after it name each failed project (or provider, or organization) and its error.
	ErrRunFailed = errors.New("the run finished with failures")
)

// RunController handles the "run" subcommand (batch + discover engine).
type RunController struct {
	providerRegistry *infraRepos.ProviderRegistry
}

// NewRunController creates a new RunController.
func NewRunController(
	providerRegistry *infraRepos.ProviderRegistry,
) *RunController {
	return &RunController{
		providerRegistry: providerRegistry,
	}
}

// GetBind returns the Cobra command metadata.
func (it *RunController) GetBind() entities.ControllerBind {
	return entities.ControllerBind{
		Use:   "run",
		Short: "Run the version bump engine",
		Long: `Process repositories in batch mode using a configuration file.

Reads the configuration file to find repositories either from a static
'projects' list or by discovering them via provider APIs ('providers' section).
If both sections are present, both are processed.

This is the main command intended to be used in a cronjob or CI pipeline.`,
	}
}

// Execute runs the batch and/or discover mode based on config content.
//
// One project failing does not stop the others, and providers that cannot be used do not stop
// the static project list. When anything failed, the error returned is the run's final summary,
// naming each failure and its error, so the process exits non-zero instead of reporting success
// over a repository that could not be processed.
func (it *RunController) Execute(cmd *cobra.Command, _ []string) error {
	verbose, _ := cmd.Flags().GetBool("verbose")
	if verbose {
		logger.SetLevel(logger.DebugLevel)
	}

	configPath, _ := cmd.Flags().GetString("config")

	globalConfig, err := findReadAndValidateConfig(configPath)
	if err != nil {
		return fmt.Errorf("failed to read config: %w", err)
	}
	applySkipCleanupFlag(cmd, globalConfig)

	hasProviders := len(globalConfig.Providers) > 0
	hasProjects := len(globalConfig.Projects) > 0

	if !hasProviders && !hasProjects {
		return ErrNoProvidersOrProjects
	}

	// A run that was killed could not remove the clone it was working in, and on a
	// machine that runs AutoBump on a schedule those would pile up from run to run.
	commands.CleanupStaleWorkspaces()

	// Run provider-based discovery if providers are configured
	var providersErr error
	if hasProviders {
		if validateErr := entities.ValidateProviders(globalConfig.Providers); validateErr != nil {
			providersErr = fmt.Errorf("provider validation failed: %w", validateErr)
			logger.Error(providersErr)
		} else {
			logger.Info("Running provider discovery...")
			providersErr = commands.DiscoverAndProcess(cmd.Context(), globalConfig, it.providerRegistry)
		}
	}

	// Run static project list if projects are configured
	var projectsErr error
	if hasProjects {
		logger.Info("Processing static project list...")
		projectsErr = commands.IterateProjects(globalConfig)
	}

	if failures := errors.Join(providersErr, projectsErr); failures != nil {
		return fmt.Errorf("%w:\n%w", ErrRunFailed, failures)
	}
	return nil
}

// AddFlags adds run-specific flags to the given Cobra command.
func (it *RunController) AddFlags(_ *cobra.Command) {}
