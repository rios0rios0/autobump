package controllers_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/dig"

	"github.com/rios0rios0/autobump/internal/domain/commands"
	"github.com/rios0rios0/autobump/internal/domain/entities"
	"github.com/rios0rios0/autobump/internal/infrastructure/controllers"
	"github.com/rios0rios0/autobump/internal/infrastructure/repositories"
	gitInfra "github.com/rios0rios0/gitforge/v4/pkg/git/infrastructure"
)

func TestNewRootController(t *testing.T) {
	t.Parallel()

	t.Run("should create a non-nil controller", func(t *testing.T) {
		t.Parallel()

		// given / when
		ctrl := controllers.NewRootController()

		// then
		require.NotNil(t, ctrl)
	})
}

func TestRootControllerAddFlags(t *testing.T) {
	t.Parallel()

	t.Run("should add the language flag and bound the positional path", func(t *testing.T) {
		t.Parallel()

		// given -- these belong to the root command now, which is why AddFlags also sets
		// Args: one definition rather than the two the `local` subcommand used to need
		ctrl := controllers.NewRootController()
		cmd := &cobra.Command{}

		// when
		ctrl.AddFlags(cmd)

		// then
		flag := cmd.Flags().Lookup("language")
		require.NotNil(t, flag)
		assert.Equal(t, "l", flag.Shorthand)
		require.NotNil(t, cmd.Args)
		require.NoError(t, cmd.Args(cmd, []string{"."}))
		assert.Error(t, cmd.Args(cmd, []string{"one", "two"}))
	})
}

func TestNewRunController(t *testing.T) {
	t.Parallel()

	t.Run("should create a non-nil controller", func(t *testing.T) {
		t.Parallel()

		// given
		registry := repositories.NewProviderRegistry()

		// when
		ctrl := controllers.NewRunController(registry)

		// then
		require.NotNil(t, ctrl)
	})
}

func TestRunControllerGetBind(t *testing.T) {
	t.Parallel()

	t.Run("should return bind with run command metadata", func(t *testing.T) {
		t.Parallel()

		// given
		registry := repositories.NewProviderRegistry()
		ctrl := controllers.NewRunController(registry)

		// when
		bind := ctrl.GetBind()

		// then
		assert.Equal(t, "run", bind.Use)
		assert.NotEmpty(t, bind.Short)
		assert.NotEmpty(t, bind.Long)
	})
}

func TestRunControllerAddFlags(t *testing.T) {
	t.Parallel()

	t.Run("should not panic when adding flags", func(t *testing.T) {
		t.Parallel()

		// given
		registry := repositories.NewProviderRegistry()
		ctrl := controllers.NewRunController(registry)
		cmd := &cobra.Command{}

		// when
		ctrl.AddFlags(cmd)

		// then -- AddFlags is a no-op, just verify no panic
		assert.NotNil(t, cmd)
	})
}

func TestNewControllers(t *testing.T) {
	t.Parallel()

	t.Run("should aggregate controllers into a slice", func(t *testing.T) {
		t.Parallel()

		// given
		run := controllers.NewRunController(repositories.NewProviderRegistry())
		selfUpdate := controllers.NewSelfUpdateController(commands.NewSelfUpdateCommand(
			func(_, _ bool) error { return nil },
		))
		version := controllers.NewVersionController(commands.NewVersionCommand())

		// when
		result := controllers.NewControllers(run, selfUpdate, version)

		// then -- RootController is deliberately absent: this slice is what becomes
		// subcommands, and there is no `local` subcommand any more
		require.NotNil(t, result)
		assert.Len(t, *result, 3)
		assert.IsType(t, (*[]entities.Controller)(nil), result)
	})
}

// createTestRepo creates a real git repo in a temp dir with an initial commit.
func createTestRepo(t *testing.T) (string, *git.Repository) {
	t.Helper()
	tmpDir := t.TempDir()
	repo, err := git.PlainInit(tmpDir, false)
	require.NoError(t, err)

	wt, err := repo.Worktree()
	require.NoError(t, err)

	readmePath := filepath.Join(tmpDir, "README.md")
	require.NoError(t, os.WriteFile(readmePath, []byte("# Test\n"), 0o644))
	_, err = wt.Add("README.md")
	require.NoError(t, err)

	_, err = wt.Commit("initial commit", &git.CommitOptions{
		Author: &object.Signature{
			Name:  "Test",
			Email: "test@test.com",
			When:  time.Now(),
		},
	})
	require.NoError(t, err)

	return tmpDir, repo
}

// createReleasedRepo creates a repository whose changelog has nothing unreleased, which
// AutoBump processes without error and without a release.
func createReleasedRepo(t *testing.T) string {
	t.Helper()

	repoPath, _ := createTestRepo(t)
	changelog := "# Changelog\n\n## [Unreleased]\n\n## [1.0.0] - 2026-01-01\n\n### Added\n\n- added initial release\n"
	require.NoError(t, os.WriteFile(filepath.Join(repoPath, "CHANGELOG.md"), []byte(changelog), 0o600))
	return repoPath
}

// createUnparseableRepo creates a released repository carrying the chlog fragment that
// stopped every release of medhub-life/.github-private for six weeks: text continued onto
// its `time:` line, which then no longer parses as a timestamp.
func createUnparseableRepo(t *testing.T) string {
	t.Helper()

	repoPath := createReleasedRepo(t)
	unreleasedDir := filepath.Join(repoPath, ".changes", "unreleased")
	// The directory needs the owner execute bit for traversal, so 0o700 is least-privilege.
	// nosemgrep: go.lang.correctness.permissions.file_permission.incorrect-default-permission
	require.NoError(t, os.MkdirAll(unreleasedDir, 0o700))
	require.NoError(t, os.WriteFile(
		filepath.Join(unreleasedDir, "1793670508640532574-e23d.yaml"),
		[]byte("kind: 'Fixed'\nbody: 'fixed the parser'\ntime: 2026-11-03T01:48:28.640490767Z; and kept the rest\n"),
		0o600,
	))
	return repoPath
}

// writeConfigFile writes a YAML config to a temp file and returns its path.
func writeConfigFile(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	configPath := filepath.Join(dir, "autobump.yaml")
	require.NoError(t, os.WriteFile(configPath, []byte(content), 0o644))
	return configPath
}

func TestRegisterProviders(t *testing.T) {
	t.Parallel()

	t.Run("should register all providers without error", func(t *testing.T) {
		t.Parallel()

		// given
		container := dig.New()
		require.NoError(t, repositories.RegisterProviders(container))

		// when
		err := controllers.RegisterProviders(container)

		// then
		require.NoError(t, err)
	})

	t.Run("should allow resolving controllers after registration", func(t *testing.T) {
		t.Parallel()

		// given
		container := dig.New()
		require.NoError(t, container.Provide(func() commands.SelfUpdateRunnerFunc {
			return func(_, _ bool) error { return nil }
		}))
		require.NoError(t, commands.RegisterProviders(container))
		require.NoError(t, repositories.RegisterProviders(container))
		require.NoError(t, controllers.RegisterProviders(container))

		// when
		var result *[]entities.Controller
		err := container.Invoke(func(c *[]entities.Controller) {
			result = c
		})

		// then
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Len(t, *result, 3, "run, self-update and version -- RootController is not a subcommand")
	})

	t.Run("should return error when dependency is missing", func(t *testing.T) {
		t.Parallel()

		// given
		container := dig.New()
		require.NoError(t, controllers.RegisterProviders(container))

		// when -- RunController depends on ProviderRegistry which was not registered
		var result *[]entities.Controller
		err := container.Invoke(func(c *[]entities.Controller) {
			result = c
		})

		// then
		require.Error(t, err)
		assert.Nil(t, result)
	})
}

// errOffline stands in for an unreachable GitHub.
var errOffline = errors.New("offline")

// offlineFetch is the published-defaults fetch for a machine with no network. Every test
// below uses it: the layering takes bytes, so none of it needs a network, and the old
// shape reached raw.githubusercontent.com on every single sub-test.
func offlineFetch(string) ([]byte, error) { return nil, errOffline }

func TestResolveConfigLayers(t *testing.T) {
	t.Parallel()

	t.Run("should fold the operator's file onto the built-in defaults", func(t *testing.T) {
		t.Parallel()

		// given
		configPath := writeConfigFile(t, `
languages:
  golang:
    extensions:
      - 'go'
    version_files:
      - path: 'go.mod'
        patterns: ['(go )\d+\.\d+']
`)

		// when
		cfg, err := controllers.ResolveWithFetch(configPath, offlineFetch)

		// then
		require.NoError(t, err)
		require.NotNil(t, cfg)
		assert.Contains(t, cfg.LanguagesConfig, "golang")
		assert.Contains(t, cfg.LanguagesConfig, "typescript",
			"the built-in defaults are the base, so the languages the operator did not "+
				"mention must still be there")
	})

	t.Run("should return an error when the named config does not exist", func(t *testing.T) {
		t.Parallel()

		// given
		nonexistentPath := filepath.Join(t.TempDir(), "nonexistent.yaml")

		// when
		cfg, err := controllers.ResolveWithFetch(nonexistentPath, offlineFetch)

		// then
		require.Error(t, err, "a file the operator named by hand must be readable")
		assert.Nil(t, cfg)
	})

	t.Run("should return an error when the named config is invalid YAML", func(t *testing.T) {
		t.Parallel()

		// given
		configPath := writeConfigFile(t, `invalid: [yaml: broken`)

		// when
		cfg, err := controllers.ResolveWithFetch(configPath, offlineFetch)

		// then
		require.Error(t, err)
		assert.Nil(t, cfg)
	})

	t.Run("should return an error when the bump branch prefix is unusable", func(t *testing.T) {
		t.Parallel()

		// given -- caught at startup, before a single branch has been listed, let alone
		// deleted
		configPath := writeConfigFile(t, "bump_branch_prefix: 'chore/'\n")

		// when
		cfg, err := controllers.ResolveWithFetch(configPath, offlineFetch)

		// then
		require.Error(t, err)
		assert.Nil(t, cfg)
	})
}

// These cannot join TestResolveConfigLayers above: they resolve the operator layer from
// $HOME, so they need t.Setenv to stop reading the developer's own configuration -- and
// t.Setenv is refused anywhere under a parallel ancestor.
func TestResolveConfigLayersFromHome(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should run on the built-in defaults alone", func(t *testing.T) {
		// given -- no -c, nothing in $HOME, and the published defaults unreachable
		// when
		cfg, err := controllers.ResolveWithFetch("", offlineFetch)

		// then
		require.NoError(t, err, "no configuration of one's own is not an error")
		require.NotNil(t, cfg)
		assert.NotEmpty(t, cfg.LanguagesConfig)
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should fold the published defaults when they can be fetched", func(t *testing.T) {
		// given
		published := func(string) ([]byte, error) {
			return []byte("languages:\n  brandnew:\n    extensions: ['bn']\n"), nil
		}

		// when
		cfg, err := controllers.ResolveWithFetch("", published)

		// then
		require.NoError(t, err)
		assert.Contains(t, cfg.LanguagesConfig, "brandnew",
			"a language added on main must reach an installed binary without a release")
		assert.Contains(t, cfg.LanguagesConfig, "typescript")
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should ignore a credential the published defaults try to set", func(t *testing.T) {
		// given -- bytes fetched over the network are not the operator speaking
		published := func(string) ([]byte, error) {
			return []byte("github_access_token: 'ghp_from_the_internet'\n"), nil
		}

		// when
		cfg, err := controllers.ResolveWithFetch("", published)

		// then
		require.NoError(t, err)
		assert.Empty(t, cfg.GitHubAccessToken)
	})
}

func TestConfigLayerAssembly(t *testing.T) {
	t.Parallel()

	t.Run("should assemble the three operator-facing layers in order", func(t *testing.T) {
		t.Parallel()

		// given
		configPath := writeConfigFile(t, "versioning: 'semver'\n")
		published := func(string) ([]byte, error) { return []byte("# empty\n"), nil }

		// when
		names, err := controllers.LayerNamesWithFetch(configPath, published)

		// then
		require.NoError(t, err)
		assert.Equal(t, []string{
			entities.LayerBuiltInDefaults,
			entities.LayerPublishedDefaults,
			entities.LayerOperatorConfig,
		}, names)
	})

	t.Run("should omit the published defaults when they cannot be fetched", func(t *testing.T) {
		t.Parallel()

		// given
		configPath := writeConfigFile(t, "versioning: 'semver'\n")

		// when
		names, err := controllers.LayerNamesWithFetch(configPath, offlineFetch)

		// then
		require.NoError(t, err)
		assert.Equal(t, []string{
			entities.LayerBuiltInDefaults,
			entities.LayerOperatorConfig,
		}, names)
	})
}

// newTestCmd builds the bare command the controllers read their flags from.
func newTestCmd() *cobra.Command {
	cmd := &cobra.Command{} //nolint:exhaustruct // a bare command is the point: the flags below are what the controllers read
	cmd.Flags().Bool("verbose", false, "")
	cmd.Flags().String("config", "", "")
	return cmd
}

func TestRootControllerExecute(t *testing.T) {
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	require.NoError(t, os.WriteFile(
		filepath.Join(fakeHome, ".gitconfig"),
		[]byte("[user]\n\tname = Test User\n\temail = test@test.com\n"),
		0o644,
	))

	registry := repositories.NewProviderRegistry()
	commands.SetProviderRegistry(registry)
	commands.SetGitOperations(gitInfra.NewGitOperations(registry))

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should return an error when the config file cannot be read", func(t *testing.T) {
		// given
		ctrl := controllers.NewRootController()
		cmd := newTestCmd()
		ctrl.AddFlags(cmd)
		require.NoError(t, cmd.Flags().Set("config", "/nonexistent/config.yaml"))

		// when
		err := ctrl.Execute(cmd, []string{})

		// then
		require.ErrorContains(t, err, "failed to read config")
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should set verbose log level when verbose flag is set", func(t *testing.T) {
		// given
		configContent := "languages:\n  golang:\n    extensions:\n      - 'go'\n"
		cfgPath := writeConfigFile(t, configContent)

		ctrl := controllers.NewRootController()
		cmd := newTestCmd()
		ctrl.AddFlags(cmd)
		require.NoError(t, cmd.Flags().Set("verbose", "true"))
		require.NoError(t, cmd.Flags().Set("config", cfgPath))

		// when
		err := ctrl.Execute(cmd, []string{"/nonexistent/path"})

		// then
		require.ErrorIs(t, err, commands.ErrProjectPathDoesNotExist)
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should return an error naming the repo path when it does not exist", func(t *testing.T) {
		// given
		configContent := "languages:\n  golang:\n    extensions:\n      - 'go'\n"
		cfgPath := writeConfigFile(t, configContent)

		ctrl := controllers.NewRootController()
		cmd := newTestCmd()
		ctrl.AddFlags(cmd)
		require.NoError(t, cmd.Flags().Set("config", cfgPath))

		// when
		err := ctrl.Execute(cmd, []string{"/nonexistent/repo/path"})

		// then
		require.ErrorIs(t, err, commands.ErrProjectPathDoesNotExist)
		assert.Contains(t, err.Error(), "/nonexistent/repo/path")
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should use provided language flag", func(t *testing.T) {
		// given
		repoPath, _ := createTestRepo(t)
		changelogPath := filepath.Join(repoPath, "CHANGELOG.md")
		content := "# Changelog\n\n## [Unreleased]\n\n## [1.0.0] - 2026-01-01\n\n### Added\n\n- added initial release\n"
		require.NoError(t, os.WriteFile(changelogPath, []byte(content), 0o644))

		configContent := "languages:\n  golang:\n    extensions:\n      - 'go'\n"
		cfgPath := writeConfigFile(t, configContent)

		ctrl := controllers.NewRootController()
		cmd := newTestCmd()
		ctrl.AddFlags(cmd)
		require.NoError(t, cmd.Flags().Set("config", cfgPath))
		require.NoError(t, cmd.Flags().Set("language", "golang"))

		// when
		err := ctrl.Execute(cmd, []string{repoPath})

		// then
		require.NoError(t, err)
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should detect language when language flag is empty", func(t *testing.T) {
		// given
		repoPath, repo := createTestRepo(t)

		goModPath := filepath.Join(repoPath, "go.mod")
		require.NoError(t, os.WriteFile(goModPath, []byte("module example.com/test\n\ngo 1.21\n"), 0o644))
		wt, err := repo.Worktree()
		require.NoError(t, err)
		_, err = wt.Add("go.mod")
		require.NoError(t, err)
		_, err = wt.Commit("add go.mod", &git.CommitOptions{
			Author: &object.Signature{Name: "Test", Email: "test@test.com", When: time.Now()},
		})
		require.NoError(t, err)

		changelogPath := filepath.Join(repoPath, "CHANGELOG.md")
		content := "# Changelog\n\n## [Unreleased]\n\n## [1.0.0] - 2026-01-01\n\n### Added\n\n- added initial release\n"
		require.NoError(t, os.WriteFile(changelogPath, []byte(content), 0o644))

		configContent := "languages:\n  golang:\n    extensions:\n      - 'go'\n"
		cfgPath := writeConfigFile(t, configContent)

		ctrl := controllers.NewRootController()
		cmd := newTestCmd()
		ctrl.AddFlags(cmd)
		require.NoError(t, cmd.Flags().Set("config", cfgPath))

		// when
		err = ctrl.Execute(cmd, []string{repoPath})

		// then
		require.NoError(t, err)
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should return an error when language detection fails", func(t *testing.T) {
		// given -- empty repo with no language markers
		repoPath, _ := createTestRepo(t)
		changelogPath := filepath.Join(repoPath, "CHANGELOG.md")
		content := "# Changelog\n\n## [Unreleased]\n\n## [1.0.0] - 2026-01-01\n\n### Added\n\n- added initial release\n"
		require.NoError(t, os.WriteFile(changelogPath, []byte(content), 0o644))

		cfgPath := writeConfigFile(t, "languages:\n  golang:\n    extensions:\n      - 'go'\n")

		ctrl := controllers.NewRootController()
		cmd := newTestCmd()
		ctrl.AddFlags(cmd)
		require.NoError(t, cmd.Flags().Set("config", cfgPath))

		// when -- language detection fails: there is no go.mod or any other marker
		err := ctrl.Execute(cmd, []string{repoPath})

		// then
		require.ErrorContains(t, err, "failed to detect project language")
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should return an error when the release cannot be pushed", func(t *testing.T) {
		// given
		repoPath, repo := createTestRepo(t)
		changelogPath := filepath.Join(repoPath, "CHANGELOG.md")
		content := "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- added new feature\n\n## [1.0.0] - 2026-01-01\n\n### Added\n\n- added initial release\n"
		require.NoError(t, os.WriteFile(changelogPath, []byte(content), 0o644))

		wt, err := repo.Worktree()
		require.NoError(t, err)
		_, err = wt.Add("CHANGELOG.md")
		require.NoError(t, err)
		_, err = wt.Commit("add changelog", &git.CommitOptions{
			Author: &object.Signature{Name: "Test", Email: "test@test.com", When: time.Now()},
		})
		require.NoError(t, err)

		configContent := "languages:\n  golang:\n    extensions:\n      - 'go'\n"
		cfgPath := writeConfigFile(t, configContent)

		ctrl := controllers.NewRootController()
		cmd := newTestCmd()
		ctrl.AddFlags(cmd)
		require.NoError(t, cmd.Flags().Set("config", cfgPath))
		require.NoError(t, cmd.Flags().Set("language", "golang"))

		// when -- the release is prepared, but the repository has no remote to push it to
		err = ctrl.Execute(cmd, []string{repoPath})

		// then
		require.ErrorContains(t, err, "failed to process repo")
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should return an error naming the chlog fragment when one cannot be parsed", func(t *testing.T) {
		// given -- the defect that stopped medhub-life/.github-private's releases unnoticed
		repoPath := createUnparseableRepo(t)
		cfgPath := writeConfigFile(t, "languages:\n  golang:\n    extensions:\n      - 'go'\n")

		ctrl := controllers.NewRootController()
		cmd := newTestCmd()
		ctrl.AddFlags(cmd)
		require.NoError(t, cmd.Flags().Set("config", cfgPath))
		require.NoError(t, cmd.Flags().Set("language", "golang"))

		// when
		err := ctrl.Execute(cmd, []string{repoPath})

		// then
		require.ErrorContains(t, err, "failed to process repo: failed to parse chlog fragment")
		assert.Contains(t, err.Error(), "1793670508640532574-e23d.yaml")
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should leave the repository untouched when its own .autobump.yaml requests a skip", func(t *testing.T) {
		// given -- the same pending release as above, which a path run would otherwise cut,
		// and a skip committed beside it. A path run names no project, so this also covers
		// the skip being logged under the directory's name.
		repoPath, repo := createTestRepo(t)
		changelog := "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- added new feature\n\n" +
			"## [1.0.0] - 2026-01-01\n\n### Added\n\n- added initial release\n"
		require.NoError(t, os.WriteFile(filepath.Join(repoPath, "CHANGELOG.md"), []byte(changelog), 0o644))
		require.NoError(t, os.WriteFile(
			filepath.Join(repoPath, ".autobump.yaml"), []byte("skip: true\nreason: 'released upstream'\n"), 0o644,
		))

		wt, err := repo.Worktree()
		require.NoError(t, err)
		require.NoError(t, wt.AddWithOptions(&git.AddOptions{All: true}))
		_, err = wt.Commit("add changelog and skip", &git.CommitOptions{
			Author: &object.Signature{Name: "Test", Email: "test@test.com", When: time.Now()},
		})
		require.NoError(t, err)

		headBefore, err := repo.Head()
		require.NoError(t, err)

		cfgPath := writeConfigFile(t, "languages:\n  golang:\n    extensions:\n      - 'go'\n")

		ctrl := controllers.NewRootController()
		cmd := newTestCmd()
		ctrl.AddFlags(cmd)
		require.NoError(t, cmd.Flags().Set("config", cfgPath))
		require.NoError(t, cmd.Flags().Set("language", "golang"))

		// when
		err = ctrl.Execute(cmd, []string{repoPath})

		// then
		require.NoError(t, err)
		written, err := os.ReadFile(filepath.Join(repoPath, "CHANGELOG.md"))
		require.NoError(t, err)
		assert.Equal(t, changelog, string(written), "the changelog must not be released")

		headAfter, err := repo.Head()
		require.NoError(t, err)
		assert.Equal(t, headBefore.String(), headAfter.String(), "HEAD must neither move nor gain a commit")

		branches, err := repo.Branches()
		require.NoError(t, err)
		branchCount := 0
		require.NoError(t, branches.ForEach(func(*plumbing.Reference) error {
			branchCount++
			return nil
		}))
		assert.Equal(t, 1, branchCount, "no bump branch may be created")
	})
}

// TestRunControllerExecute is deliberately not parallel: it mutates package-level globals that other tests read.
func TestRunControllerExecute(t *testing.T) {
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	// Execute sweeps the temporary directory for the workspaces a killed run left
	// behind, and a test has no business sweeping the developer's own.
	t.Setenv("TMPDIR", t.TempDir())
	require.NoError(t, os.WriteFile(
		filepath.Join(fakeHome, ".gitconfig"),
		[]byte("[user]\n\tname = Test User\n\temail = test@test.com\n"),
		0o644,
	))

	registry := repositories.NewProviderRegistry()
	commands.SetProviderRegistry(registry)
	commands.SetGitOperations(gitInfra.NewGitOperations(registry))

	const languages = "languages:\n  golang:\n    extensions:\n      - 'go'\n"
	const githubProvider = "providers:\n  - type: 'github'\n    token: 'fake-token'\n" +
		"    organizations:\n      - 'nonexistent-org'\n"
	project := func(path string) string {
		return "  - path: '" + path + "'\n    language: 'golang'\n"
	}

	// What varies is the config Execute is handed, and what it returns for it: nil when
	// nothing failed, else the failure, which a run that got under way reports under
	// ErrRunFailed. The registry has no discoverer, so a configured provider cannot be
	// initialized: that is the failure the cases with a provider report.
	testCases := []struct {
		name string
		// config receives the path of a repository with nothing to release, for the cases
		// that need one to appear under `projects:`.
		config  func(repoPath string) string
		verbose bool
		// wantErr is the error Execute must return, matched with errors.Is, or nil when it
		// must succeed; wantText is the part of its message that names the failure.
		wantErr  error
		wantText string
	}{
		{
			name:    "should return an error when config has no providers and no projects",
			config:  func(string) string { return languages },
			wantErr: controllers.ErrNoProvidersOrProjects,
		},
		{
			name:   "should return nil when every configured project is processed",
			config: func(repoPath string) string { return languages + "projects:\n" + project(repoPath) },
		},
		{
			name: "should return an error when provider validation fails",
			config: func(string) string {
				return languages + "providers:\n  - type: ''\n    token: ''\n    organizations: []\n"
			},
			wantErr:  controllers.ErrRunFailed,
			wantText: "provider validation failed",
		},
		{
			name:    "should return nil when the verbose flag is set and every project is processed",
			config:  func(repoPath string) string { return languages + "projects:\n" + project(repoPath) },
			verbose: true,
		},
		{
			name:     "should return an error naming the provider when it cannot be initialized",
			config:   func(string) string { return languages + githubProvider },
			wantErr:  controllers.ErrRunFailed,
			wantText: `failed to initialize provider "github"`,
		},
	}

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should return an error when the config file cannot be read", func(t *testing.T) {
		// given
		cmd := newRunControllerCmd(t, "/nonexistent/config.yaml", false)

		// when
		err := controllers.NewRunController(registry).Execute(cmd, []string{})

		// then
		require.ErrorContains(t, err, "failed to read config")
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// given
			cfgPath := writeConfigFile(t, testCase.config(createReleasedRepo(t)))
			cmd := newRunControllerCmd(t, cfgPath, testCase.verbose)

			// when
			err := controllers.NewRunController(registry).Execute(cmd, []string{})

			// then
			if testCase.wantErr == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, testCase.wantErr)
			assert.Contains(t, err.Error(), testCase.wantText)
		})
	}

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should process every project and name each failed one when some fail", func(t *testing.T) {
		// given -- the first and last projects fail the way medhub-life/.github-private did,
		// and the one between them has nothing to release
		brokenFirst := createUnparseableRepo(t)
		healthy := createReleasedRepo(t)
		brokenLast := createUnparseableRepo(t)
		cfgPath := writeConfigFile(
			t, languages+"projects:\n"+project(brokenFirst)+project(healthy)+project(brokenLast),
		)
		cmd := newRunControllerCmd(t, cfgPath, false)

		// when
		err := controllers.NewRunController(registry).Execute(cmd, []string{})

		// then -- the summary the run ends with names each failed project and its error
		require.ErrorIs(t, err, controllers.ErrRunFailed)
		assert.Contains(t, err.Error(), brokenFirst+": failed to parse chlog fragment")
		assert.Contains(t, err.Error(), brokenLast+": failed to parse chlog fragment")
		assert.NotContains(t, err.Error(), healthy+": ")
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should still process the projects and name both failures when a provider fails", func(t *testing.T) {
		// given
		broken := createUnparseableRepo(t)
		cfgPath := writeConfigFile(t, languages+githubProvider+"projects:\n"+project(broken))
		cmd := newRunControllerCmd(t, cfgPath, false)

		// when
		err := controllers.NewRunController(registry).Execute(cmd, []string{})

		// then
		require.ErrorIs(t, err, controllers.ErrRunFailed)
		assert.Contains(t, err.Error(), `failed to initialize provider "github"`)
		assert.Contains(t, err.Error(), broken+": failed to parse chlog fragment")
	})
}

// newRunControllerCmd builds the cobra command the RunController reads its flags from.
func newRunControllerCmd(t *testing.T, cfgPath string, verbose bool) *cobra.Command {
	t.Helper()

	cmd := newTestCmd()
	if verbose {
		require.NoError(t, cmd.Flags().Set("verbose", "true"))
	}
	require.NoError(t, cmd.Flags().Set("config", cfgPath))

	return cmd
}

func TestSelfUpdateControllerExecute(t *testing.T) {
	t.Parallel()

	t.Run("should return nil when the self-update succeeds", func(t *testing.T) {
		t.Parallel()

		// given
		ctrl := controllers.NewSelfUpdateController(commands.NewSelfUpdateCommand(
			func(_, _ bool) error { return nil },
		))
		cmd := &cobra.Command{}
		ctrl.AddFlags(cmd)

		// when
		err := ctrl.Execute(cmd, []string{})

		// then
		require.NoError(t, err)
	})

	t.Run("should return the self-update's error when it fails", func(t *testing.T) {
		t.Parallel()

		// given
		errDownload := errors.New("failed to download new version")
		ctrl := controllers.NewSelfUpdateController(commands.NewSelfUpdateCommand(
			func(_, _ bool) error { return errDownload },
		))
		cmd := &cobra.Command{}
		ctrl.AddFlags(cmd)

		// when
		err := ctrl.Execute(cmd, []string{})

		// then
		require.ErrorIs(t, err, errDownload)
		assert.Contains(t, err.Error(), "self-update failed")
	})
}
