package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rios0rios0/autobump/internal/domain/commands"
	"github.com/rios0rios0/autobump/internal/infrastructure/controllers"
)

func TestInjectAppContext(t *testing.T) {
	t.Parallel()

	t.Run("should create app context without panic", func(t *testing.T) {
		t.Parallel()

		// given / when
		app := injectAppContext()

		// then
		require.NotNil(t, app)
		assert.NotNil(t, app.GetControllers())
	})
}

func TestInjectRootController(t *testing.T) {
	t.Parallel()

	t.Run("should inject the root controller without panic", func(t *testing.T) {
		t.Parallel()

		// given / when
		ctrl := injectRootController()

		// then
		require.NotNil(t, ctrl)
	})
}

func TestInjectProviderRegistry(t *testing.T) {
	t.Parallel()

	t.Run("should inject provider registry without panic", func(t *testing.T) {
		t.Parallel()

		// given / when
		registry := injectProviderRegistry()

		// then
		require.NotNil(t, registry)
	})
}

func TestBuildRootCommand(t *testing.T) {
	t.Parallel()

	t.Run("should create root command with expected metadata", func(t *testing.T) {
		t.Parallel()

		// given
		ctrl := injectRootController()

		// when
		cmd := buildRootCommand(ctrl)

		// then
		require.NotNil(t, cmd)
		assert.Equal(t, "autobump [path]", cmd.Use)
		assert.NotNil(t, cmd.PersistentFlags().Lookup("config"))
		assert.NotNil(t, cmd.PersistentFlags().Lookup("verbose"))
		assert.NotNil(t, cmd.Flags().Lookup("language"))
	})
}

func TestAddSubcommands(t *testing.T) {
	t.Parallel()

	t.Run("should add subcommands to root command", func(t *testing.T) {
		t.Parallel()

		// given
		ctrl := injectRootController()
		appCtx := injectAppContext()
		rootCmd := buildRootCommand(ctrl)

		// when
		addSubcommands(rootCmd, appCtx, ctrl)

		// then
		assert.True(t, rootCmd.HasSubCommands())
	})

	t.Run("should register the run, version and self-update subcommands", func(t *testing.T) {
		t.Parallel()

		// given
		ctrl := injectRootController()
		appCtx := injectAppContext()
		rootCmd := buildRootCommand(ctrl)
		addSubcommands(rootCmd, appCtx, ctrl)

		// when / then
		for _, name := range []string{"run", "version", "self-update"} {
			subCmd, _, err := rootCmd.Find([]string{name})
			require.NoError(t, err)
			require.NotNil(t, subCmd)
			assert.Equal(t, name, subCmd.Name())
		}
	})

	t.Run("should keep local as a hidden deprecated command", func(t *testing.T) {
		t.Parallel()

		// given -- `local` was removed, but registering nothing in its place is worse than
		// a deprecation notice: the bare word would fall through to the root command's
		// positional argument and be treated as a path, so `autobump local` would report
		// that ./local does not exist rather than that the command is gone
		ctrl := injectRootController()
		appCtx := injectAppContext()
		rootCmd := buildRootCommand(ctrl)
		addSubcommands(rootCmd, appCtx, ctrl)

		// when
		localCmd, _, err := rootCmd.Find([]string{"local"})

		// then
		require.NoError(t, err)
		require.NotNil(t, localCmd)
		assert.Equal(t, "local", localCmd.Name())
		assert.True(t, localCmd.Hidden, "it must not appear in --help")
	})

	t.Run("should register batch as hidden deprecated command", func(t *testing.T) {
		t.Parallel()

		// given
		ctrl := injectRootController()
		appCtx := injectAppContext()
		rootCmd := buildRootCommand(ctrl)
		addSubcommands(rootCmd, appCtx, ctrl)

		// when
		batchCmd, _, err := rootCmd.Find([]string{"batch"})

		// then
		require.NoError(t, err)
		require.NotNil(t, batchCmd)
		assert.Equal(t, "batch", batchCmd.Name())
		assert.True(t, batchCmd.Hidden)
	})

	t.Run("should register discover as hidden deprecated command", func(t *testing.T) {
		t.Parallel()

		// given
		ctrl := injectRootController()
		appCtx := injectAppContext()
		rootCmd := buildRootCommand(ctrl)
		addSubcommands(rootCmd, appCtx, ctrl)

		// when
		discoverCmd, _, err := rootCmd.Find([]string{"discover"})

		// then
		require.NoError(t, err)
		require.NotNil(t, discoverCmd)
		assert.Equal(t, "discover", discoverCmd.Name())
		assert.True(t, discoverCmd.Hidden)
	})
}

func TestSubcommandExecution(t *testing.T) {
	t.Parallel()

	t.Run("should return the run subcommand's failure when its config cannot be read", func(t *testing.T) {
		t.Parallel()

		// given
		ctrl := injectRootController()
		appCtx := injectAppContext()
		rootCmd := buildRootCommand(ctrl)
		addSubcommands(rootCmd, appCtx, ctrl)

		runCmd, _, err := rootCmd.Find([]string{"run"})
		require.NoError(t, err)
		runCmd.Flags().Bool("verbose", false, "")
		runCmd.Flags().String("config", "/nonexistent/config.yaml", "")

		// when
		err = runCmd.RunE(runCmd, []string{})

		// then
		require.ErrorContains(t, err, "failed to read config")
	})

	t.Run("should return the deprecated local subcommand's failure when its config cannot be read", func(t *testing.T) {
		t.Parallel()

		// given
		ctrl := injectRootController()
		appCtx := injectAppContext()
		rootCmd := buildRootCommand(ctrl)
		addSubcommands(rootCmd, appCtx, ctrl)

		localCmd, _, err := rootCmd.Find([]string{"local"})
		require.NoError(t, err)
		localCmd.Flags().Bool("verbose", false, "")
		localCmd.Flags().String("config", "/nonexistent/config.yaml", "")

		// when
		err = localCmd.RunE(localCmd, []string{})

		// then
		require.ErrorContains(t, err, "failed to read config")
	})

	t.Run("should return the deprecated batch command's failure when its config cannot be read", func(t *testing.T) {
		t.Parallel()

		// given
		ctrl := injectRootController()
		appCtx := injectAppContext()
		rootCmd := buildRootCommand(ctrl)
		addSubcommands(rootCmd, appCtx, ctrl)

		batchCmd, _, err := rootCmd.Find([]string{"batch"})
		require.NoError(t, err)
		// Add required flags that batch inherits from root via persistent flags
		batchCmd.Flags().Bool("verbose", false, "")
		batchCmd.Flags().String("config", "/nonexistent/config.yaml", "")

		// when -- batch delegates to RunController.Execute
		err = batchCmd.RunE(batchCmd, []string{})

		// then
		require.ErrorContains(t, err, "failed to read config")
	})

	t.Run("should return the deprecated discover command's failure when its config cannot be read", func(t *testing.T) {
		t.Parallel()

		// given
		ctrl := injectRootController()
		appCtx := injectAppContext()
		rootCmd := buildRootCommand(ctrl)
		addSubcommands(rootCmd, appCtx, ctrl)

		discoverCmd, _, err := rootCmd.Find([]string{"discover"})
		require.NoError(t, err)
		discoverCmd.Flags().Bool("verbose", false, "")
		discoverCmd.Flags().String("config", "/nonexistent/config.yaml", "")

		// when
		err = discoverCmd.RunE(discoverCmd, []string{})

		// then
		require.ErrorContains(t, err, "failed to read config")
	})
}

func TestBuildRootCommandRunE(t *testing.T) {
	t.Parallel()

	t.Run("should show help when no args provided", func(t *testing.T) {
		t.Parallel()

		// given
		ctrl := injectRootController()
		cmd := buildRootCommand(ctrl)

		// when
		err := cmd.RunE(cmd, []string{})

		// then -- RunE calls Help() which returns nil
		require.NoError(t, err)
	})

	t.Run("should return the root controller's failure when args provided", func(t *testing.T) {
		t.Parallel()

		// given
		cfgPath := writeNothingToRunConfig(t)

		// when -- the path does not exist, which used to be logged with the run still passing
		_, err := executeCommandLine(t, "--config", cfgPath, "/nonexistent/path")

		// then
		require.ErrorIs(t, err, commands.ErrProjectPathDoesNotExist)
	})
}

// executeCommandLine runs args through autobump's whole command tree, as main does, and
// returns everything cobra printed and the error main would log before exiting non-zero.
func executeCommandLine(t *testing.T, args ...string) (string, error) {
	t.Helper()

	ctrl := injectRootController()
	rootCmd := buildRootCommand(ctrl)
	addSubcommands(rootCmd, injectAppContext(), ctrl)

	var output bytes.Buffer
	rootCmd.SetOut(&output)
	rootCmd.SetErr(&output)
	rootCmd.SetArgs(args)

	err := rootCmd.Execute()
	return output.String(), err
}

// writeNothingToRunConfig writes an operator configuration that names no provider and no
// project, so a command fails without reaching a repository.
func writeNothingToRunConfig(t *testing.T) string {
	t.Helper()

	cfgPath := filepath.Join(t.TempDir(), "autobump.yaml")
	require.NoError(t, os.WriteFile(cfgPath, []byte("languages:\n  golang:\n    extensions:\n      - 'go'\n"), 0o600))
	return cfgPath
}

func TestCommandFailure(t *testing.T) {
	t.Parallel()

	t.Run("should return a run's failure without the usage or cobra's echo when it fails", func(t *testing.T) {
		t.Parallel()

		// given
		cfgPath := writeNothingToRunConfig(t)

		// when
		output, err := executeCommandLine(t, "run", "--config", cfgPath)

		// then -- main logs the failure once and exits non-zero; cobra adds nothing to it
		require.ErrorIs(t, err, controllers.ErrNoProvidersOrProjects)
		assert.NotContains(t, output, "Usage:")
		assert.NotContains(t, output, "Error:")
	})

	t.Run("should return a path's failure without the usage or cobra's echo when it fails", func(t *testing.T) {
		t.Parallel()

		// given
		cfgPath := writeNothingToRunConfig(t)

		// when
		output, err := executeCommandLine(t, "--config", cfgPath, "/nonexistent/path")

		// then
		require.ErrorIs(t, err, commands.ErrProjectPathDoesNotExist)
		assert.NotContains(t, output, "Usage:")
		assert.NotContains(t, output, "Error:")
	})

	t.Run("should still print the usage and the error when the command line is invalid", func(t *testing.T) {
		t.Parallel()

		// given -- the root command takes one path at most

		// when
		output, err := executeCommandLine(t, "one", "two")

		// then
		require.Error(t, err)
		assert.Contains(t, output, "Error: accepts at most 1 arg(s), received 2")
		assert.Contains(t, output, "Usage:")
	})
}
