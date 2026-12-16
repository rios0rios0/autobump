package main

import (
	"os"
	"slices"

	"github.com/rios0rios0/cliforge/pkg/selfupdate"
	logger "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"

	"github.com/rios0rios0/autobump/internal"
	"github.com/rios0rios0/autobump/internal/domain/commands"
	"github.com/rios0rios0/autobump/internal/domain/entities"
	"github.com/rios0rios0/autobump/internal/infrastructure/controllers"
	credentialsInfra "github.com/rios0rios0/gitforge/v4/pkg/credentials/infrastructure"
	gitInfra "github.com/rios0rios0/gitforge/v4/pkg/git/infrastructure"
)

// version is set at build time via ldflags.
//

var version = "dev"

// runUpdateCheck performs the update check unless the build is a local dev build
// or the invoked command is one checksForUpdates leaves out.
func runUpdateCheck(command *cobra.Command) {
	if commands.AutobumpVersion == "dev" || !checksForUpdates(command) {
		return
	}
	selfupdate.NewCommand("rios0rios0", "autobump", "autobump", commands.AutobumpVersion).CheckForUpdates()
}

// checksForUpdates reports whether running command also checks for a newer
// release. The self-update and version subcommands skip it, and so does
// shell completion: `completion` runs from a shell's startup file every time a
// shell starts, and cobra's hidden `__complete` on every TAB press. Both exit at
// once, so a lookup started there would never be read and would only use up the
// day's update check. `completion bash` is named `bash`, so a command is judged
// by its ancestor directly under the root.
func checksForUpdates(command *cobra.Command) bool {
	for command.HasParent() && command.Parent().HasParent() {
		command = command.Parent()
	}
	return !slices.Contains([]string{
		"self-update", "version", "completion", cobra.ShellCompRequestCmd,
	}, command.Name())
}

// silenceRunFailure is called once cobra has parsed and validated the command line, as a
// command starts its controller. An error from then on is the run's own failure rather than a
// usage mistake: cobra neither prints the usage text for it nor its own copy of the error, so
// main's log line reports it once before the process exits non-zero.
func silenceRunFailure(command *cobra.Command) {
	command.SilenceUsage = true
	command.SilenceErrors = true
}

func buildRootCommand(rootController *controllers.RootController) *cobra.Command {
	//nolint:exhaustruct // Minimal Command initialization with required fields only
	cmd := &cobra.Command{
		Use:   "autobump [path]",
		Short: "AutoBump is a tool that automatically updates CHANGELOG.md",
		Long: `AutoBump automates the release process: reads CHANGELOG.md, calculates
the next semantic version, updates version files, commits, pushes, and creates PRs.

Supports GitHub, GitLab, and Azure DevOps as Git hosting providers.

Usage modes:
  autobump .                 Bump version in the current directory
  autobump /path             Bump version in a specific directory
  autobump run               Batch mode using a config file (cronjob)`,
		Args: cobra.MaximumNArgs(1),
		PersistentPreRun: func(command *cobra.Command, _ []string) {
			runUpdateCheck(command)
		},
		RunE: func(command *cobra.Command, args []string) error {
			if len(args) == 0 {
				return command.Help()
			}
			silenceRunFailure(command)
			return rootController.Execute(command, args)
		},
	}

	// Global persistent flags
	cmd.PersistentFlags().StringP("config", "c", "", "Path to config file (default: auto-detect)")
	cmd.PersistentFlags().BoolP("verbose", "v", false, "Enable verbose output")
	cmd.PersistentFlags().Bool(
		"skip-cleanup", false,
		"Keep bump branches from previous runs instead of deleting them and closing their PRs",
	)

	// The single-repository flags belong to the root command itself now that there is no
	// `local` subcommand to carry a second copy of them. AddFlags also sets Args, so the
	// positional path is bounded in one place rather than two.
	rootController.AddFlags(cmd)

	return cmd
}

func addSubcommands(
	rootCmd *cobra.Command,
	appContext *internal.AppInternal,
	rootController *controllers.RootController,
) {
	// Find the RunController from registered controllers for deprecation aliases
	var runController *controllers.RunController
	for _, ctrl := range appContext.GetControllers() {
		if rc, ok := ctrl.(*controllers.RunController); ok {
			runController = rc
			break
		}
	}

	for _, controller := range appContext.GetControllers() {
		bind := controller.GetBind()
		ctrl := controller // capture for closure
		//nolint:exhaustruct // Minimal Command initialization with required fields only
		subCmd := &cobra.Command{
			Use:   bind.Use,
			Short: bind.Short,
			Long:  bind.Long,
			RunE: func(command *cobra.Command, arguments []string) error {
				silenceRunFailure(command)
				return ctrl.Execute(command, arguments)
			},
		}

		// Add controller-specific flags
		if rc, ok := ctrl.(*controllers.RunController); ok {
			rc.AddFlags(subCmd)
		}
		if sc, ok := ctrl.(*controllers.SelfUpdateController); ok {
			sc.AddFlags(subCmd)
		}
		if vc, ok := ctrl.(*controllers.VersionController); ok {
			vc.AddFlags(subCmd)
		}

		rootCmd.AddCommand(subCmd)
	}

	// Hidden deprecation aliases for backward compatibility
	//nolint:exhaustruct // Minimal Command initialization with required fields only
	batchCmd := &cobra.Command{
		Use:    "batch",
		Short:  "Deprecated: use 'run' instead",
		Hidden: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			logger.Warn("'batch' is deprecated, use 'run' instead")
			silenceRunFailure(cmd)
			return runController.Execute(cmd, args)
		},
	}
	//nolint:exhaustruct // Minimal Command initialization with required fields only
	discoverCmd := &cobra.Command{
		Use:    "discover",
		Short:  "Deprecated: use 'run' instead",
		Hidden: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			logger.Warn("'discover' is deprecated, use 'run' instead")
			silenceRunFailure(cmd)
			return runController.Execute(cmd, args)
		},
	}
	// `local` is gone, but leaving nothing in its place is worse than a deprecation
	// notice: the bare word would fall through to the root command's positional argument
	// and be treated as a path, so `autobump local` would report that ./local does not
	// exist rather than that the command was removed.
	//nolint:exhaustruct // Minimal Command initialization with required fields only
	localCmd := &cobra.Command{
		Use:    "local",
		Short:  "Deprecated: use 'autobump [path]' instead",
		Hidden: true,
		Args:   cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			logger.Warn("'local' was removed in 3.0.0, use 'autobump [path]' instead")
			silenceRunFailure(cmd)
			return rootController.Execute(cmd, args)
		},
	}
	localCmd.Flags().StringP("language", "l", "", "project language")

	rootCmd.AddCommand(batchCmd, discoverCmd, localCmd)
}

func main() {
	//nolint:exhaustruct // Minimal TextFormatter initialization with required fields only
	logger.SetFormatter(&logger.TextFormatter{
		ForceColors:   true,
		FullTimestamp: true,
	})
	if os.Getenv("DEBUG") == "true" {
		logger.SetLevel(logger.DebugLevel)
	}

	// Bridge the build-time version to the domain package
	commands.AutobumpVersion = version //nolint:reassign // build-time version must be bridged to domain

	// Initialize the provider registry via DIG and create GitOperations with it
	providerRegistry := injectProviderRegistry()
	gitOps := gitInfra.NewGitOperations(providerRegistry)
	commands.SetGitOperations(gitOps)
	commands.SetProviderRegistry(providerRegistry)

	// When the configuration holds no token for a forge, its API calls (opening, checking
	// and closing pull requests) fall back to the forge's token environment variables, then
	// to its CLI: `gh auth token` or `az account get-access-token`. Pushes never do; see
	// resolveAPIToken and collectTokens.
	commands.SetCredentialFallback(credentialsInfra.NewDefaultCredentialResolver())
	installGitLabCIServerHostReader()

	// Every SSH connection go-git opens -- AutoBump's push, clone and remote listing, and
	// gitforge's default SSH agent fallback -- goes through gitforge's SSH transport, which
	// dials the HostName and Port a host alias names in ssh_config (under WSL, the Windows
	// profile's too when git runs ssh.exe), offers the keys the alias's IdentityFile names,
	// and verifies hosts against the known_hosts discovery, Windows profiles included,
	// negotiating only the host key types it records. When IdentitiesOnly leaves an alias no
	// key to offer, its warning also suggests ssh_key_path, which AutoBump offers as a key file.
	gitInfra.InstallSSHTransportWith(gitInfra.SSHTransportOptions{MissingKeyRemedy: "configure it as ssh_key_path"})

	// Inject the root controller and create root command
	rootController := injectRootController()
	rootCmd := buildRootCommand(rootController)

	// Add all subcommands (including deprecation aliases)
	appContext := injectAppContext()
	addSubcommands(rootCmd, appContext, rootController)

	// A command's failure -- a project a run could not process included -- is the exit status,
	// so a scheduled job running AutoBump fails with it instead of passing.
	if err := rootCmd.Execute(); err != nil {
		logger.Error(err)
		os.Exit(1)
	}
}

// installGitLabCIServerHostReader tells the configuration how to learn the GitLab
// server a CI job runs on, which decides where CI_JOB_TOKEN may go: gitforge's
// GitLabCIServerHost, which reads only the job's own CI_SERVER_* variables.
func installGitLabCIServerHostReader() {
	entities.SetGitLabCIServerHostReader(func() (string, error) {
		return credentialsInfra.GitLabCIServerHost(nil)
	})
}
