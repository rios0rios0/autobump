package commands_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	logger "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/dig"

	"github.com/rios0rios0/autobump/internal/domain/commands"
	"github.com/rios0rios0/autobump/internal/domain/entities"
	"github.com/rios0rios0/autobump/internal/infrastructure/repositories"
	"github.com/rios0rios0/autobump/test/domain/entitybuilders"
	gitInfra "github.com/rios0rios0/gitforge/v4/pkg/git/infrastructure"
	gitforgeEntities "github.com/rios0rios0/gitforge/v4/pkg/global/domain/entities"
)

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

func TestSetupRepo(t *testing.T) {
	t.Parallel()

	t.Run("should set worktree and head when repo is valid", func(t *testing.T) {
		t.Parallel()

		// given
		repoPath, repo := createTestRepo(t)
		ctx := &commands.RepoContext{
			Repo: repo,
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithPath(repoPath).
				BuildProjectConfig(),
		}

		// when
		err := commands.SetupRepo(ctx)

		// then
		require.NoError(t, err)
		assert.NotNil(t, ctx.Worktree)
		assert.NotNil(t, ctx.Head)
	})

	t.Run("should open repo from path when repo is nil", func(t *testing.T) {
		t.Parallel()

		// given
		repoPath, _ := createTestRepo(t)
		ctx := &commands.RepoContext{
			Repo: nil,
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithPath(repoPath).
				BuildProjectConfig(),
		}

		// when
		err := commands.SetupRepo(ctx)

		// then
		require.NoError(t, err)
		assert.NotNil(t, ctx.Repo)
		assert.NotNil(t, ctx.Worktree)
		assert.NotNil(t, ctx.Head)
	})

	t.Run("should return error when repo path is invalid", func(t *testing.T) {
		t.Parallel()

		// given
		ctx := &commands.RepoContext{
			Repo: nil,
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithPath("/nonexistent/path").
				BuildProjectConfig(),
		}

		// when
		err := commands.SetupRepo(ctx)

		// then
		require.Error(t, err)
	})
}

func TestCreateBumpBranch(t *testing.T) {
	t.Parallel()

	t.Run("should create bump branch when changelog has unreleased entries", func(t *testing.T) {
		t.Parallel()

		// given
		repoPath, repo := createTestRepo(t)
		changelogPath := filepath.Join(repoPath, "CHANGELOG.md")
		content := "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- added feature\n\n## [1.0.0] - 2026-01-01\n\n### Added\n\n- added initial release\n"
		require.NoError(t, os.WriteFile(changelogPath, []byte(content), 0o644))

		wt, err := repo.Worktree()
		require.NoError(t, err)
		head, err := repo.Head()
		require.NoError(t, err)

		ctx := &commands.RepoContext{
			Repo:     repo,
			Worktree: wt,
			Head:     head,
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithPath(repoPath).
				BuildProjectConfig(),
		}

		// when
		branchName, status, err := commands.CreateBumpBranch(ctx, changelogPath)

		// then
		require.NoError(t, err)
		assert.Equal(t, "chore/bump-1.1.0", branchName)
		assert.Equal(t, entities.BranchCreated, status)
		assert.Equal(t, "1.1.0", ctx.ProjectConfig.NewVersion)
	})

	t.Run("should return BranchExistsNoPR when branch already exists", func(t *testing.T) {
		t.Parallel()

		// given
		repoPath, repo := createTestRepo(t)
		changelogPath := filepath.Join(repoPath, "CHANGELOG.md")
		content := "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- added feature\n\n## [1.0.0] - 2026-01-01\n\n### Added\n\n- added initial release\n"
		require.NoError(t, os.WriteFile(changelogPath, []byte(content), 0o644))

		wt, err := repo.Worktree()
		require.NoError(t, err)
		head, err := repo.Head()
		require.NoError(t, err)

		// Create the branch first
		err = wt.Checkout(&git.CheckoutOptions{
			Branch: plumbing.NewBranchReferenceName("chore/bump-1.1.0"),
			Create: true,
		})
		require.NoError(t, err)
		// Switch back to initial branch
		err = wt.Checkout(&git.CheckoutOptions{
			Branch: head.Name(),
		})
		require.NoError(t, err)

		ctx := &commands.RepoContext{
			Repo:     repo,
			Worktree: wt,
			Head:     head,
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithPath(repoPath).
				BuildProjectConfig(),
		}

		// when
		branchName, status, err := commands.CreateBumpBranch(ctx, changelogPath)

		// then
		require.NoError(t, err)
		assert.Equal(t, "chore/bump-1.1.0", branchName)
		assert.Equal(t, entities.BranchExistsNoPR, status)
	})
}

func TestCheckoutToMainBranch(t *testing.T) {
	t.Parallel()

	t.Run("should checkout to main branch when main exists", func(t *testing.T) {
		t.Parallel()

		// given
		repoPath, repo := createTestRepo(t)

		// Rename branch to main
		head, err := repo.Head()
		require.NoError(t, err)
		err = repo.Storer.SetReference(plumbing.NewHashReference("refs/heads/main", head.Hash()))
		require.NoError(t, err)

		wt, err := repo.Worktree()
		require.NoError(t, err)
		err = wt.Checkout(&git.CheckoutOptions{Branch: plumbing.NewBranchReferenceName("main")})
		require.NoError(t, err)

		// Create and switch to a feature branch
		err = wt.Checkout(&git.CheckoutOptions{
			Branch: plumbing.NewBranchReferenceName("feature/test"),
			Create: true,
		})
		require.NoError(t, err)

		ctx := &commands.RepoContext{
			Worktree: wt,
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithPath(repoPath).
				BuildProjectConfig(),
		}

		// when
		err = commands.CheckoutToMainBranch(ctx)

		// then
		require.NoError(t, err)
	})

	t.Run("should return to a default branch that is neither main nor master", func(t *testing.T) {
		t.Parallel()

		// given a fork-style clone working on `custom`, left on a bump branch
		repo := cloneRemoteWithDefaultBranch(t, "custom")
		commands.RecordRemoteDefaultBranch(repo)
		wt, err := repo.Worktree()
		require.NoError(t, err)
		require.NoError(t, wt.Checkout(&git.CheckoutOptions{
			Branch: plumbing.NewBranchReferenceName("chore/bump-1.0.0"),
			Create: true,
		}))

		ctx := &commands.RepoContext{Repo: repo, Worktree: wt}

		// when
		err = commands.CheckoutToMainBranch(ctx)

		// then
		require.NoError(t, err)
		head, err := repo.Head()
		require.NoError(t, err)
		assert.Equal(t, plumbing.NewBranchReferenceName("custom"), head.Name())
	})
}

func TestResolveDefaultBranch(t *testing.T) {
	t.Parallel()

	t.Run("should return main when no remote HEAD exists", func(t *testing.T) {
		t.Parallel()

		// given
		_, repo := createTestRepo(t)

		// when
		branch := commands.ResolveDefaultBranch(repo)

		// then
		assert.Equal(t, "main", branch)
	})

	t.Run("should return the default branch of a cloned remote once it is recorded", func(t *testing.T) {
		t.Parallel()

		// given a go-git clone of a remote whose default branch is neither main nor master
		repo := cloneRemoteWithDefaultBranch(t, "custom")

		// when
		commands.RecordRemoteDefaultBranch(repo)
		branch := commands.ResolveDefaultBranch(repo)

		// then
		assert.Equal(t, "custom", branch)
	})

	t.Run("should leave a detached clone to the fallback", func(t *testing.T) {
		t.Parallel()

		// given a clone whose HEAD is not on any branch
		repo := cloneRemoteWithDefaultBranch(t, "custom")
		head, err := repo.Head()
		require.NoError(t, err)
		require.NoError(t, repo.Storer.SetReference(plumbing.NewHashReference(plumbing.HEAD, head.Hash())))

		// when
		commands.RecordRemoteDefaultBranch(repo)
		branch := commands.ResolveDefaultBranch(repo)

		// then
		assert.Equal(t, "main", branch)
	})
}

// cloneRemoteWithDefaultBranch clones, with go-git as the run does, a bare remote whose
// HEAD points at defaultBranch, and returns the clone.
func cloneRemoteWithDefaultBranch(t *testing.T, defaultBranch string) *git.Repository {
	t.Helper()

	source, bareDir := createTestRepoWithRemote(t)
	head, err := source.Head()
	require.NoError(t, err)
	require.NoError(t, source.Push(&git.PushOptions{
		RemoteName: "origin",
		RefSpecs: []config.RefSpec{
			config.RefSpec(head.Name().String() + ":refs/heads/" + defaultBranch),
		},
	}))

	bare, err := git.PlainOpen(bareDir)
	require.NoError(t, err)
	require.NoError(t, bare.Storer.SetReference(plumbing.NewSymbolicReference(
		plumbing.HEAD, plumbing.NewBranchReferenceName(defaultBranch),
	)))

	clone, err := git.PlainClone(t.TempDir(), false, &git.CloneOptions{URL: bareDir})
	require.NoError(t, err)
	return clone
}

func TestAddFilesToWorktree(t *testing.T) {
	t.Parallel()

	t.Run("should add version files to worktree when they exist", func(t *testing.T) {
		t.Parallel()

		// given
		repoPath, repo := createTestRepo(t)
		wt, err := repo.Worktree()
		require.NoError(t, err)

		// Write a version file
		pomPath := filepath.Join(repoPath, "pom.xml")
		require.NoError(t, os.WriteFile(pomPath, []byte("<project><version>1.0.0</version></project>"), 0o644))

		changelogPath := filepath.Join(repoPath, "CHANGELOG.md")
		require.NoError(t, os.WriteFile(changelogPath, []byte("# Changelog\n"), 0o644))

		ctx := &commands.RepoContext{
			Worktree: wt,
			GlobalConfig: entitybuilders.NewGlobalConfigBuilder().
				WithLanguagesConfig(map[string]entities.LanguageConfig{
					"java": {
						VersionFiles: []entities.VersionFile{
							{Path: "pom.xml", Patterns: []string{`(<version>)[^<]+(</version>)`}},
						},
					},
				}).BuildGlobalConfig(),
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithPath(repoPath).
				WithLanguage("java").
				BuildProjectConfig(),
		}

		// when
		err = commands.AddFilesToWorktree(ctx, changelogPath, nil, nil)

		// then
		require.NoError(t, err)
		status, statusErr := wt.Status()
		require.NoError(t, statusErr)
		assert.Contains(t, status, "pom.xml")
		assert.Contains(t, status, "CHANGELOG.md")
	})
}

func TestUpdateChangelogAndVersionFiles(t *testing.T) {
	t.Parallel()

	t.Run("should update changelog and version files when both exist", func(t *testing.T) {
		t.Parallel()

		// given
		repoPath, repo := createTestRepo(t)
		wt, err := repo.Worktree()
		require.NoError(t, err)

		changelogPath := filepath.Join(repoPath, "CHANGELOG.md")
		changelogContent := "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- added feature\n\n## [1.0.0] - 2026-01-01\n\n### Added\n\n- added initial release\n"
		require.NoError(t, os.WriteFile(changelogPath, []byte(changelogContent), 0o644))

		pomPath := filepath.Join(repoPath, "pom.xml")
		require.NoError(
			t,
			os.WriteFile(pomPath, []byte("<project>\n    <version>1.0.0</version>\n</project>\n"), 0o644),
		)

		ctx := &commands.RepoContext{
			Repo:     repo,
			Worktree: wt,
			GlobalConfig: entitybuilders.NewGlobalConfigBuilder().
				WithLanguagesConfig(map[string]entities.LanguageConfig{
					"java": {
						VersionFiles: []entities.VersionFile{
							{Path: "pom.xml", Patterns: []string{`(\s*<version>)[^<]+(</version>)`}},
						},
					},
				}).BuildGlobalConfig(),
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithPath(repoPath).
				WithLanguage("java").
				BuildProjectConfig(),
		}

		// when
		err = commands.UpdateChangelogAndVersionFiles(ctx, changelogPath)

		// then
		require.NoError(t, err)
		assert.Equal(t, "1.1.0", ctx.ProjectConfig.NewVersion)

		pomContent, readErr := os.ReadFile(pomPath)
		require.NoError(t, readErr)
		assert.Contains(t, string(pomContent), "<version>1.1.0</version>")
	})
}

// TestUpdateChangelogAndVersionFilesUnknownLanguage is deliberately not parallel: it records
// what the standard logger, which every test shares, is told.
//
//nolint:paralleltest // test reads the shared standard logger
func TestUpdateChangelogAndVersionFilesUnknownLanguage(t *testing.T) {
	t.Run("should warn and release the changelog alone when no configuration knows the language", func(t *testing.T) {
		// given
		repoPath, repo := createTestRepo(t)
		commitChangelog(t, repo, repoPath, "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- added feature\n\n"+
			"## [1.0.0] - 2026-01-01\n\n### Added\n\n- added initial release\n")
		wt, err := repo.Worktree()
		require.NoError(t, err)
		ctx := &commands.RepoContext{
			Repo:     repo,
			Worktree: wt,
			GlobalConfig: entitybuilders.NewGlobalConfigBuilder().
				WithLanguagesConfig(map[string]entities.LanguageConfig{"java": {}, "go": {}}).
				BuildGlobalConfig(),
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithPath(repoPath).
				WithLanguage("ruby").
				BuildProjectConfig(),
		}
		logs := recordLogs(t)

		// when
		err = commands.UpdateChangelogAndVersionFiles(ctx, filepath.Join(repoPath, "CHANGELOG.md"))

		// then
		require.NoError(t, err)
		assert.Equal(t, "1.1.0", ctx.ProjectConfig.NewVersion)
		assert.Contains(t, logs.messagesAt(logger.WarnLevel),
			"Language 'ruby' not found in config (it has go, java), skipping version file updates")

		status, err := wt.Status()
		require.NoError(t, err)
		assert.Equal(t, "M  CHANGELOG.md\n", status.String())
	})
}

// These cannot join TestUpdateChangelogAndVersionFiles above: it calls t.Parallel(), and
// t.Setenv -- which is how the stand-in package manager reaches PATH -- is refused
// anywhere under a parallel ancestor.
//
//nolint:paralleltest // test mutates global state or uses t.Setenv
func TestUpdateChangelogAndVersionFilesRefresh(t *testing.T) {
	// This sub-test and the one below are deliberately not parallel: they use t.Setenv to
	// put a stand-in package manager on PATH, which the runtime forbids in a parallel test.
	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should stage the refreshed file when the refresh regenerates it", func(t *testing.T) {
		// given
		// Copying the rewritten version out of package.json is what proves the refresh ran
		// after the rewrite rather than before it.
		repoPath, wt, ctx := buildRefreshCtx(
			t, "grep version package.json > package-lock.json",
		)

		// when
		err := commands.UpdateChangelogAndVersionFiles(ctx, filepath.Join(repoPath, "CHANGELOG.md"))

		// then
		require.NoError(t, err)
		assert.Equal(t, "1.1.0", ctx.ProjectConfig.NewVersion)

		lockContent, readErr := os.ReadFile(filepath.Join(repoPath, "package-lock.json"))
		require.NoError(t, readErr)
		assert.Contains(t, string(lockContent), "1.1.0")

		status, statusErr := wt.Status()
		require.NoError(t, statusErr)
		assert.Contains(t, status, "package-lock.json")
		assert.Contains(t, status, "package.json")
		assert.Contains(t, status, "CHANGELOG.md")
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should fail the release when the refresh fails", func(t *testing.T) {
		// given -- continuing past a failed refresh would open exactly the pull request the
		// refresh exists to prevent: green locally, rejected by the first CI install
		repoPath, wt, ctx := buildRefreshCtx(t, "exit 1")

		// when
		err := commands.UpdateChangelogAndVersionFiles(ctx, filepath.Join(repoPath, "CHANGELOG.md"))

		// then
		require.Error(t, err)
		status, statusErr := wt.Status()
		require.NoError(t, statusErr)
		assert.NotContains(t, status, "package-lock.json")
	})
}

// buildRefreshCtx creates a TypeScript repository holding a releasable changelog, a
// package.json at 1.0.0 and a package-lock.json, with the refresh turned on and a
// stand-in `npm` on PATH running the given shell script.
//
// The stand-in is a hand-rolled double, not a mock: a real executable, found by the real
// exec.LookPath and run by the real process machinery. It exists because AutoBump now owns
// the argv -- a configuration file cannot supply one any more -- so a test that needs the
// refresh to fail, or to write a known file, has to stand in for the manager itself rather
// than configure a command.
//
// The caller must not be parallel: t.Setenv is what puts the double on PATH.
func buildRefreshCtx(
	t *testing.T, script string,
) (string, *git.Worktree, *commands.RepoContext) {
	t.Helper()

	binDir := t.TempDir()
	require.NoError(t, os.WriteFile(
		filepath.Join(binDir, "npm"), []byte("#!/bin/sh\n"+script+"\n"), 0o700,
	))
	// Prepended rather than replacing PATH: the script still needs the ordinary tools.
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	repoPath, repo := createTestRepo(t)
	wt, err := repo.Worktree()
	require.NoError(t, err)

	changelogContent := "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- added feature\n\n" +
		"## [1.0.0] - 2026-01-01\n\n### Added\n\n- added initial release\n"
	require.NoError(
		t, os.WriteFile(filepath.Join(repoPath, "CHANGELOG.md"), []byte(changelogContent), 0o644),
	)
	// packageManager is what identifies npm here. A lockfile would identify it too, but
	// writing one as a fixture would leave it in the worktree whether the refresh ran or
	// not, and "the refresh did not stage anything" is exactly what one of these asserts.
	require.NoError(t, os.WriteFile(
		filepath.Join(repoPath, "package.json"),
		[]byte("{\n  \"version\": \"1.0.0\",\n  \"packageManager\": \"npm@11.0.0\"\n}\n"), 0o644,
	))

	refresh := true
	ctx := &commands.RepoContext{
		Repo:     repo,
		Worktree: wt,
		GlobalConfig: entitybuilders.NewGlobalConfigBuilder().
			WithLanguagesConfig(map[string]entities.LanguageConfig{
				"typescript": {
					Refresh: &refresh,
					VersionFiles: []entities.VersionFile{
						{Path: "package.json", Patterns: []string{`(\s*"version":\s*")\d+\.\d+\.\d+(",)`}},
					},
				},
			}).BuildGlobalConfig(),
		ProjectConfig: entitybuilders.NewProjectConfigBuilder().
			WithPath(repoPath).
			WithLanguage("typescript").
			BuildProjectConfig(),
	}

	return repoPath, wt, ctx
}

// buildCommitCtx stages a file in repo and returns a RepoContext whose global Git
// config carries the given identity. Shared by the TestCommitChanges sub-tests.
func buildCommitCtx(
	t *testing.T, repo *git.Repository, repoPath, globalName, globalEmail string,
) *commands.RepoContext {
	t.Helper()

	wt, err := repo.Worktree()
	require.NoError(t, err)

	testFile := filepath.Join(repoPath, "test.txt")
	require.NoError(t, os.WriteFile(testFile, []byte("test content"), 0o644))
	_, err = wt.Add("test.txt")
	require.NoError(t, err)

	// Minimal git config without signing to avoid SSH agent issues
	globalGitConfig := &config.Config{}
	globalGitConfig.Raw = config.NewConfig().Raw
	globalGitConfig.Raw.Section("user").SetOption("name", globalName)
	globalGitConfig.Raw.Section("user").SetOption("email", globalEmail)

	return &commands.RepoContext{
		Repo:            repo,
		Worktree:        wt,
		GlobalGitConfig: globalGitConfig,
		GlobalConfig:    entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig(),
		ProjectConfig: entitybuilders.NewProjectConfigBuilder().
			WithNewVersion("1.0.0").
			BuildProjectConfig(),
	}
}

func TestCommitChanges(t *testing.T) {
	t.Parallel()

	t.Run("should create a commit when changes are staged", func(t *testing.T) {
		t.Parallel()

		// given
		repoPath, repo := createTestRepo(t)
		ctx := buildCommitCtx(t, repo, repoPath, "Test User", "test@test.com")

		// when
		hash, err := commands.CommitChanges(ctx)

		// then
		require.NoError(t, err)
		assert.NotEqual(t, plumbing.ZeroHash, hash)
		commit, commitErr := repo.CommitObject(hash)
		require.NoError(t, commitErr)
		assert.Contains(t, commit.Message, "chore(bump): bumped version to 1.0.0")
	})

	t.Run("should use the local repo identity over the global one when set", func(t *testing.T) {
		t.Parallel()

		// given
		repoPath, repo := createTestRepo(t)

		// Set a repo-local identity that differs from the global one
		localCfg, err := repo.Config()
		require.NoError(t, err)
		localCfg.Raw.Section("user").SetOption("name", "Local User")
		localCfg.Raw.Section("user").SetOption("email", "local@repo.com")
		require.NoError(t, repo.Storer.SetConfig(localCfg))

		// Global identity must NOT be used when a local one is present
		ctx := buildCommitCtx(t, repo, repoPath, "Global User", "global@global.com")

		// when
		hash, err := commands.CommitChanges(ctx)

		// then
		require.NoError(t, err)
		commit, commitErr := repo.CommitObject(hash)
		require.NoError(t, commitErr)
		assert.Equal(t, "Local User", commit.Author.Name)
		assert.Equal(t, "local@repo.com", commit.Author.Email)
	})
}

func TestAddCurrentVersionWithTag(t *testing.T) {
	t.Parallel()

	t.Run("should skip gracefully when repo has no tags", func(t *testing.T) {
		t.Parallel()

		// given
		repoPath, repo := createTestRepo(t)
		changelogPath := filepath.Join(repoPath, "CHANGELOG.md")
		require.NoError(t, os.WriteFile(changelogPath, []byte("# Changelog\n\n## [Unreleased]\n"), 0o644))

		ctx := &commands.RepoContext{
			Repo: repo,
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithPath(repoPath).
				BuildProjectConfig(),
		}

		// when
		err := commands.AddCurrentVersion(ctx, changelogPath)

		// then
		require.NoError(t, err)
	})

	t.Run("should append version to changelog when repo has a lightweight tag", func(t *testing.T) {
		t.Parallel()

		// given
		repoPath, repo := createTestRepo(t)
		head, err := repo.Head()
		require.NoError(t, err)

		// Create a lightweight tag
		err = repo.Storer.SetReference(
			plumbing.NewHashReference(plumbing.NewTagReferenceName("v1.0.0"), head.Hash()),
		)
		require.NoError(t, err)

		changelogPath := filepath.Join(repoPath, "CHANGELOG.md")
		require.NoError(t, os.WriteFile(changelogPath, []byte("# Changelog\n\n## [Unreleased]\n"), 0o644))

		ctx := &commands.RepoContext{
			Repo: repo,
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithPath(repoPath).
				BuildProjectConfig(),
		}

		// when
		err = commands.AddCurrentVersion(ctx, changelogPath)

		// then
		require.NoError(t, err)
		content, readErr := os.ReadFile(changelogPath)
		require.NoError(t, readErr)
		assert.Contains(t, string(content), "[1.0.0]")
	})

	t.Run("should leave the changelog unchanged when the latest tag is not a semantic version", func(t *testing.T) {
		t.Parallel()

		// given a fork that carries its upstream's four-part tags
		repoPath, repo := createTestRepo(t)
		head, err := repo.Head()
		require.NoError(t, err)
		require.NoError(t, repo.Storer.SetReference(
			plumbing.NewHashReference(plumbing.NewTagReferenceName("3.1.0.0"), head.Hash()),
		))

		const original = "# Changelog\n\n## [Unreleased]\n"
		changelogPath := filepath.Join(repoPath, "CHANGELOG.md")
		require.NoError(t, os.WriteFile(changelogPath, []byte(original), 0o644))

		ctx := &commands.RepoContext{
			Repo: repo,
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithPath(repoPath).
				BuildProjectConfig(),
		}

		// when
		err = commands.AddCurrentVersion(ctx, changelogPath)

		// then no version header was written, so in particular no unparseable `[<nil>]` one
		require.NoError(t, err)
		content, readErr := os.ReadFile(changelogPath)
		require.NoError(t, readErr)
		assert.Equal(t, original, string(content))
	})
}

func TestIterateProjects(t *testing.T) {
	t.Parallel()

	t.Run("should return error when project path does not exist and is not remote", func(t *testing.T) {
		t.Parallel()

		// given
		globalConfig := entitybuilders.NewGlobalConfigBuilder().
			WithProjects([]entities.ProjectConfig{
				{Path: "/nonexistent/local/path", Name: "test"},
			}).
			WithLanguagesConfig(map[string]entities.LanguageConfig{}).
			BuildGlobalConfig()

		// when
		err := commands.IterateProjects(globalConfig)

		// then
		require.ErrorIs(t, err, commands.ErrProjectPathDoesNotExist)
		assert.Contains(t, err.Error(), "/nonexistent/local/path: ")
	})

	t.Run("should name every project whose path does not exist when several do not", func(t *testing.T) {
		t.Parallel()

		// given
		globalConfig := entitybuilders.NewGlobalConfigBuilder().
			WithProjects([]entities.ProjectConfig{
				{Path: "/nonexistent/first", Name: "first"},
				{Path: "/nonexistent/second", Name: "second"},
			}).
			WithLanguagesConfig(map[string]entities.LanguageConfig{}).
			BuildGlobalConfig()

		// when
		err := commands.IterateProjects(globalConfig)

		// then
		require.ErrorIs(t, err, commands.ErrProjectPathDoesNotExist)
		assert.Contains(t, err.Error(), "/nonexistent/first: ")
		assert.Contains(t, err.Error(), "/nonexistent/second: ")
	})
}

// unparseableChlogFragment carries the defect that stopped every release of
// medhub-life/.github-private for six weeks: text continued onto the `time:` line, which then
// no longer parses as a timestamp.
const unparseableChlogFragment = "kind: 'Fixed'\nbody: 'fixed the parser'\n" +
	"time: 2026-11-03T01:48:28.640490767Z; and kept the rest\n"

// createReleasedRepo creates a repository whose changelog has nothing unreleased, which
// ProcessRepo finishes without error and without a release.
func createReleasedRepo(t *testing.T) string {
	t.Helper()

	repoPath, _ := createTestRepo(t)
	changelog := "# Changelog\n\n## [Unreleased]\n\n## [1.0.0] - 2026-01-01\n\n### Added\n\n- added initial release\n"
	require.NoError(t, os.WriteFile(filepath.Join(repoPath, "CHANGELOG.md"), []byte(changelog), 0o600))
	return repoPath
}

// createUnparseableRepo creates a released repository carrying unparseableChlogFragment, so
// ProcessRepo fails on it the way it failed on medhub-life/.github-private.
func createUnparseableRepo(t *testing.T) string {
	t.Helper()

	repoPath := createReleasedRepo(t)
	writeFragment(t, repoPath, "1793670508640532574-e23d.yaml", unparseableChlogFragment)
	return repoPath
}

// TestCloneRepoIfNeeded is deliberately not parallel: it mutates package-level globals that other tests read.
func TestCloneRepoIfNeeded(t *testing.T) {
	registry := repositories.NewProviderRegistry()
	commands.SetProviderRegistry(registry)
	commands.SetGitOperations(gitInfra.NewGitOperations(registry))

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should return empty string for local path", func(t *testing.T) {
		// given
		ctx := &commands.RepoContext{
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithPath("/some/local/path").
				BuildProjectConfig(),
		}

		// when
		tmpDir, err := commands.CloneRepoIfNeeded(ctx)

		// then
		require.NoError(t, err)
		assert.Empty(t, tmpDir)
	})

	t.Run("should attempt clone for https:// path", func(t *testing.T) {
		// given
		fakeHome := t.TempDir()
		t.Setenv("HOME", fakeHome)
		require.NoError(t, os.WriteFile(
			filepath.Join(fakeHome, ".gitconfig"),
			[]byte("[user]\n\tname = Test User\n\temail = test@test.com\n"),
			0o644,
		))

		globalGitConfig := &config.Config{}
		globalGitConfig.Raw = config.NewConfig().Raw
		globalGitConfig.Raw.Section("user").SetOption("name", "Test User")
		globalGitConfig.Raw.Section("user").SetOption("email", "test@test.com")

		ctx := &commands.RepoContext{
			GlobalConfig:    entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig(),
			GlobalGitConfig: globalGitConfig,
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithPath("https://github.com/example/nonexistent-repo.git").
				BuildProjectConfig(),
		}

		// when
		workspace, err := commands.CloneRepoIfNeeded(ctx)
		t.Cleanup(func() { commands.RemoveWorkspace(workspace) })

		// then -- should fail at clone (invalid repo), and still hand back the workspace
		// the clone was attempted in, so the caller can remove it
		require.Error(t, err)
		assert.DirExists(t, workspace)
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should attempt clone for git@ path", func(t *testing.T) {
		// given
		globalGitConfig := &config.Config{}
		globalGitConfig.Raw = config.NewConfig().Raw
		globalGitConfig.Raw.Section("user").SetOption("name", "Test User")
		globalGitConfig.Raw.Section("user").SetOption("email", "test@test.com")

		ctx := &commands.RepoContext{
			GlobalConfig:    entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig(),
			GlobalGitConfig: globalGitConfig,
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithPath("git@github.com:example/nonexistent-repo.git").
				BuildProjectConfig(),
		}

		// when
		workspace, err := commands.CloneRepoIfNeeded(ctx)
		t.Cleanup(func() { commands.RemoveWorkspace(workspace) })

		// then -- should fail at clone (no auth), and still hand back the workspace the
		// clone was attempted in, so the caller can remove it
		require.Error(t, err)
		assert.DirExists(t, workspace)
	})
}

// TestPushChanges is deliberately not parallel: it mutates package-level globals that other tests read.
//
//nolint:paralleltest // test mutates global state or uses t.Setenv
func TestPushChanges(t *testing.T) {
	registry := repositories.NewProviderRegistry()
	commands.SetProviderRegistry(registry)
	commands.SetGitOperations(gitInfra.NewGitOperations(registry))

	t.Run("should return error when repo has no remote", func(t *testing.T) {
		// given
		_, repo := createTestRepo(t)
		globalGitConfig := &config.Config{}
		globalGitConfig.Raw = config.NewConfig().Raw
		globalGitConfig.Raw.Section("user").SetOption("name", "Test")
		globalGitConfig.Raw.Section("user").SetOption("email", "test@test.com")

		ctx := &commands.RepoContext{
			Repo:            repo,
			GlobalGitConfig: globalGitConfig,
			GlobalConfig:    entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig(),
			ProjectConfig:   entitybuilders.NewProjectConfigBuilder().BuildProjectConfig(),
		}

		// when
		err := commands.PushChanges(ctx, "chore/bump-1.0.0")

		// then
		require.Error(t, err)
	})
}

// TestCreatePullRequest is deliberately not parallel: it mutates package-level globals that other tests read.
//
//nolint:paralleltest // test mutates global state or uses t.Setenv
func TestCreatePullRequest(t *testing.T) {
	registry := repositories.NewProviderRegistry()
	commands.SetProviderRegistry(registry)
	commands.SetGitOperations(gitInfra.NewGitOperations(registry))

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should return nil when no token is found", func(t *testing.T) {
		// given
		_, repo := createTestRepo(t)
		ctx := &commands.RepoContext{
			Repo:         repo,
			GlobalConfig: entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig(),
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithNewVersion("1.0.0").
				BuildProjectConfig(),
		}

		// when
		err := commands.CreatePullRequest(ctx, repo, "chore/bump-1.0.0", gitforgeEntities.GITHUB)

		// then
		require.NoError(t, err)
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should return nil when service type is unsupported", func(t *testing.T) {
		// given
		_, repo := createTestRepo(t)
		ctx := &commands.RepoContext{
			Repo:         repo,
			GlobalConfig: entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig(),
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithNewVersion("1.0.0").
				BuildProjectConfig(),
		}

		// when
		err := commands.CreatePullRequest(ctx, repo, "chore/bump-1.0.0", gitforgeEntities.UNKNOWN)

		// then
		require.NoError(t, err)
	})
}

// TestCreateAndCheckoutPullRequest is deliberately not parallel: it mutates package-level globals that other tests read.
//
//nolint:paralleltest // test mutates global state or uses t.Setenv
func TestCreateAndCheckoutPullRequest(t *testing.T) {
	registry := repositories.NewProviderRegistry()
	commands.SetProviderRegistry(registry)
	commands.SetGitOperations(gitInfra.NewGitOperations(registry))

	t.Run("should return error when repo has no remote", func(t *testing.T) {
		// given
		_, repo := createTestRepo(t)
		wt, err := repo.Worktree()
		require.NoError(t, err)

		ctx := &commands.RepoContext{
			Repo:         repo,
			Worktree:     wt,
			GlobalConfig: entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig(),
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithNewVersion("1.0.0").
				BuildProjectConfig(),
		}

		// when
		err = commands.CreateAndCheckoutPullRequest(ctx, "chore/bump-1.0.0")

		// then
		require.Error(t, err)
	})
}

// TestHandleExistingBranchWithoutPR is deliberately not parallel: it mutates package-level globals that other tests read.
//
//nolint:paralleltest // test mutates global state or uses t.Setenv
func TestHandleExistingBranchWithoutPR(t *testing.T) {
	registry := repositories.NewProviderRegistry()
	commands.SetProviderRegistry(registry)
	commands.SetGitOperations(gitInfra.NewGitOperations(registry))

	t.Run("should return nil when PR check fails gracefully", func(t *testing.T) {
		// given -- repo without remote, PR check will fail
		_, repo := createTestRepo(t)
		wt, err := repo.Worktree()
		require.NoError(t, err)

		ctx := &commands.RepoContext{
			Repo:         repo,
			Worktree:     wt,
			GlobalConfig: entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig(),
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithNewVersion("1.0.0").
				BuildProjectConfig(),
		}

		// when
		err = commands.HandleExistingBranchWithoutPR(ctx, "chore/bump-1.0.0")

		// then -- should return nil (logs warning but doesn't propagate error)
		require.NoError(t, err)
	})
}

// TestCheckPullRequestExists is deliberately not parallel: it mutates package-level globals that other tests read.
//
//nolint:paralleltest // test mutates global state or uses t.Setenv
func TestCheckPullRequestExists(t *testing.T) {
	registry := repositories.NewProviderRegistry()
	commands.SetProviderRegistry(registry)
	commands.SetGitOperations(gitInfra.NewGitOperations(registry))

	t.Run("should return false when no token is found", func(t *testing.T) {
		// given -- repo without remote
		_, repo := createTestRepo(t)
		ctx := &commands.RepoContext{
			Repo:          repo,
			GlobalConfig:  entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig(),
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().BuildProjectConfig(),
		}

		// when
		exists, err := commands.CheckPullRequestExists(ctx, "chore/bump-1.0.0")

		// then -- can't determine service type without remote, error is returned
		require.Error(t, err)
		assert.False(t, exists)
	})
}

func TestGeneratePRDescriptionExtended(t *testing.T) {
	t.Parallel()

	t.Run("should use custom changelog path when set", func(t *testing.T) {
		t.Parallel()

		// given
		ctx := &commands.RepoContext{
			GlobalConfig: entitybuilders.NewGlobalConfigBuilder().
				WithLanguagesConfig(map[string]entities.LanguageConfig{}).
				BuildGlobalConfig(),
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithName("test-project").
				WithNewVersion("1.5.0").
				WithChangelogPath("docs/CHANGES.md").
				BuildProjectConfig(),
		}

		// when
		description := commands.GeneratePRDescription(ctx)

		// then
		assert.Contains(t, description, "docs/CHANGES.md")
		assert.Contains(t, description, "1.5.0")
	})
}

// TestCommitAndPushChanges is deliberately not parallel: it mutates package-level globals that other tests read.
//
//nolint:paralleltest // test mutates global state or uses t.Setenv
func TestCommitAndPushChanges(t *testing.T) {
	registry := repositories.NewProviderRegistry()
	commands.SetProviderRegistry(registry)
	commands.SetGitOperations(gitInfra.NewGitOperations(registry))

	t.Run("should return error when nothing is staged", func(t *testing.T) {
		// given
		_, repo := createTestRepo(t)
		wt, err := repo.Worktree()
		require.NoError(t, err)

		globalGitConfig := &config.Config{}
		globalGitConfig.Raw = config.NewConfig().Raw
		globalGitConfig.Raw.Section("user").SetOption("name", "Test")
		globalGitConfig.Raw.Section("user").SetOption("email", "test@test.com")

		ctx := &commands.RepoContext{
			Repo:            repo,
			Worktree:        wt,
			GlobalGitConfig: globalGitConfig,
			GlobalConfig:    entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig(),
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithNewVersion("1.0.0").
				BuildProjectConfig(),
		}

		// when
		err = commands.CommitAndPushChanges(ctx, "chore/bump-1.0.0")

		// then -- commit with nothing staged creates an empty commit, then push fails (no remote)
		require.Error(t, err)
	})
}

// createTestRepoWithRemote creates a local repo with a bare remote for testing push/PR
// operations, returning the repository and the path of the bare remote.
func createTestRepoWithRemote(t *testing.T) (*git.Repository, string) {
	t.Helper()

	// Create bare remote
	bareDir := t.TempDir()
	_, err := git.PlainInit(bareDir, true)
	require.NoError(t, err)

	// Create working repo
	workDir := t.TempDir()
	repo, err := git.PlainInit(workDir, false)
	require.NoError(t, err)

	// Add remote
	_, err = repo.CreateRemote(&config.RemoteConfig{
		Name: "origin",
		URLs: []string{bareDir},
	})
	require.NoError(t, err)

	// Create initial commit
	wt, err := repo.Worktree()
	require.NoError(t, err)
	readmePath := filepath.Join(workDir, "README.md")
	require.NoError(t, os.WriteFile(readmePath, []byte("# Test\n"), 0o644))
	_, err = wt.Add("README.md")
	require.NoError(t, err)
	_, err = wt.Commit("initial commit", &git.CommitOptions{
		Author: &object.Signature{Name: "Test", Email: "test@test.com", When: time.Now()},
	})
	require.NoError(t, err)

	// Push to remote
	err = repo.Push(&git.PushOptions{RemoteName: "origin"})
	require.NoError(t, err)

	return repo, bareDir
}

// TestPushChangesWithRemote is deliberately not parallel: it mutates package-level globals that other tests read.
//
//nolint:paralleltest // test mutates global state or uses t.Setenv
func TestPushChangesWithRemote(t *testing.T) {
	registry := repositories.NewProviderRegistry()
	commands.SetProviderRegistry(registry)
	commands.SetGitOperations(gitInfra.NewGitOperations(registry))

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should return error for unsupported remote URL scheme", func(t *testing.T) {
		// given a remote whose URL uses a scheme no transport knows how to reach
		repo, _ := createTestRepoWithRemote(t)
		require.NoError(t, repo.DeleteRemote("origin"))
		_, err := repo.CreateRemote(&config.RemoteConfig{
			Name: "origin",
			URLs: []string{"nonsense://example.com/org/repo.git"},
		})
		require.NoError(t, err)

		ctx := &commands.RepoContext{
			Repo:            repo,
			GlobalGitConfig: newTestGlobalGitConfig(),
			GlobalConfig:    entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig(),
			ProjectConfig:   entitybuilders.NewProjectConfigBuilder().BuildProjectConfig(),
		}

		// when
		err = commands.PushChanges(ctx, "chore/bump-1.0.0")

		// then
		require.Error(t, err)
		assert.Contains(t, err.Error(), "unsupported")
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should push to a remote living on the local filesystem", func(t *testing.T) {
		// given a bare remote reachable by path, which needs no transport authentication
		repo, bareDir := createTestRepoWithRemote(t)
		head, err := repo.Head()
		require.NoError(t, err)

		const branchName = "chore/bump-1.0.0"
		require.NoError(t, repo.Storer.SetReference(
			plumbing.NewHashReference(plumbing.ReferenceName("refs/heads/"+branchName), head.Hash()),
		))

		ctx := &commands.RepoContext{
			Repo:            repo,
			GlobalGitConfig: newTestGlobalGitConfig(),
			GlobalConfig:    entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig(),
			ProjectConfig:   entitybuilders.NewProjectConfigBuilder().BuildProjectConfig(),
		}

		// when
		err = commands.PushChanges(ctx, branchName)

		// then the branch reaches the bare remote
		require.NoError(t, err)
		bare, err := git.PlainOpen(bareDir)
		require.NoError(t, err)
		_, err = bare.Reference(plumbing.ReferenceName("refs/heads/"+branchName), false)
		assert.NoError(t, err, "the pushed branch should exist on the remote")
	})
}

// TestSetupChangelogWithRemote is deliberately not parallel: it mutates package-level globals that other tests read.
//
//nolint:paralleltest // test mutates global state or uses t.Setenv
func TestSetupChangelogWithRemote(t *testing.T) {
	registry := repositories.NewProviderRegistry()
	commands.SetProviderRegistry(registry)
	commands.SetGitOperations(gitInfra.NewGitOperations(registry))

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should push the new changelog on its own branch and leave the default branch alone", func(t *testing.T) {
		// given AutoBump's own clone of a repository whose default branch lives on a remote
		// reachable by path
		repo, bareDir := createTestRepoWithRemote(t)
		wt, err := repo.Worktree()
		require.NoError(t, err)
		head, err := repo.Head()
		require.NoError(t, err)
		dir := wt.Filesystem.Root()

		ctx := &commands.RepoContext{
			Repo:            repo,
			Worktree:        wt,
			Head:            head,
			GlobalGitConfig: newTestGlobalGitConfig(),
			GlobalConfig:    entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig(),
			ProjectConfig:   entitybuilders.NewProjectConfigBuilder().WithPath(dir).BuildProjectConfig(),
			Cloned:          true,
		}

		// when
		existed, err := commands.SetupChangelog(ctx, filepath.Join(dir, "CHANGELOG.md"))

		// then the proposal reached the remote and the default branch received no direct push
		require.NoError(t, err)
		assert.False(t, existed)
		bare, err := git.PlainOpen(bareDir)
		require.NoError(t, err)
		remoteDefault, err := bare.Reference(head.Name(), false)
		require.NoError(t, err)
		assert.Equal(t, head.Hash(), remoteDefault.Hash(), "the default branch must not receive the changelog directly")
		assertBranchHasFile(t, bare, commands.InitialChangelogBranch, "CHANGELOG.md")
	})
}

// assertBranchHasFile asserts that the tip of branch carries file.
func assertBranchHasFile(t *testing.T, repo *git.Repository, branch, file string) {
	t.Helper()

	ref, err := repo.Reference(plumbing.NewBranchReferenceName(branch), true)
	require.NoError(t, err, "the branch %s should exist", branch)
	commit, err := repo.CommitObject(ref.Hash())
	require.NoError(t, err)
	_, err = commit.File(file)
	assert.NoError(t, err, "the branch %s should carry %s", branch, file)
}

// newTestGlobalGitConfig builds the minimal global git config the push helpers read.
func newTestGlobalGitConfig() *config.Config {
	globalGitConfig := &config.Config{}
	globalGitConfig.Raw = config.NewConfig().Raw
	globalGitConfig.Raw.Section("user").SetOption("name", "Test")
	globalGitConfig.Raw.Section("user").SetOption("email", "test@test.com")
	return globalGitConfig
}

// TestCreatePullRequestWithRemote is deliberately not parallel: it mutates package-level globals that other tests read.
//
//nolint:paralleltest // test mutates global state or uses t.Setenv
func TestCreatePullRequestWithRemote(t *testing.T) {
	container := dig.New()
	require.NoError(t, repositories.RegisterProviders(container))
	var registry *repositories.ProviderRegistry
	require.NoError(t, container.Invoke(func(r *repositories.ProviderRegistry) {
		registry = r
	}))
	commands.SetProviderRegistry(registry)
	commands.SetGitOperations(gitInfra.NewGitOperations(registry))

	t.Run("should attempt PR creation with token and remote", func(t *testing.T) {
		// given
		repo, _ := createTestRepoWithRemote(t)
		ctx := &commands.RepoContext{
			Repo: repo,
			GlobalConfig: entitybuilders.NewGlobalConfigBuilder().
				WithGitHubAccessToken("ghp_fake_token").
				BuildGlobalConfig(),
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithNewVersion("1.0.0").
				WithName("test-project").
				BuildProjectConfig(),
		}

		// when -- will fail at API call (fake token) but exercises the provider and URL resolution paths
		err := commands.CreatePullRequest(ctx, repo, "chore/bump-1.0.0", gitforgeEntities.GITHUB)

		// then -- we expect an error from the provider/API layer, but the call path must succeed
		// through resolveToken, getForgeProvider, and GetRemoteRepoURL.
		require.Error(t, err)
	})
}

// TestCheckPullRequestExistsWithToken is deliberately not parallel: it mutates package-level globals that other tests read.
//
//nolint:paralleltest // test mutates global state or uses t.Setenv
func TestCheckPullRequestExistsWithToken(t *testing.T) {
	container := dig.New()
	require.NoError(t, repositories.RegisterProviders(container))
	var registry *repositories.ProviderRegistry
	require.NoError(t, container.Invoke(func(r *repositories.ProviderRegistry) {
		registry = r
	}))
	commands.SetProviderRegistry(registry)
	commands.SetGitOperations(gitInfra.NewGitOperations(registry))

	t.Run("should check PR existence with token for GitHub remote", func(t *testing.T) {
		// given
		repo, _ := createTestRepoWithRemote(t)
		ctx := &commands.RepoContext{
			Repo: repo,
			GlobalConfig: entitybuilders.NewGlobalConfigBuilder().
				WithGitHubAccessToken("ghp_fake_token").
				BuildGlobalConfig(),
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().BuildProjectConfig(),
		}

		// when -- service type can't be detected from local bare URL
		exists, _ := commands.CheckPullRequestExists(ctx, "chore/bump-1.0.0")

		// then -- returns false because local bare remote has unsupported URL scheme
		assert.False(t, exists)
	})
}

func TestAddFilesToWorktreeExtended(t *testing.T) {
	t.Parallel()

	t.Run("should skip non-existent version files without error", func(t *testing.T) {
		t.Parallel()

		// given
		repoPath, repo := createTestRepo(t)
		wt, err := repo.Worktree()
		require.NoError(t, err)

		changelogPath := filepath.Join(repoPath, "CHANGELOG.md")
		require.NoError(t, os.WriteFile(changelogPath, []byte("# Changelog\n"), 0o644))

		ctx := &commands.RepoContext{
			Worktree: wt,
			GlobalConfig: entitybuilders.NewGlobalConfigBuilder().
				WithLanguagesConfig(map[string]entities.LanguageConfig{
					"ruby": {
						VersionFiles: []entities.VersionFile{
							{Path: "nonexistent.rb", Patterns: []string{`(version = ')\d+\.\d+\.\d+(')`}},
						},
					},
				}).BuildGlobalConfig(),
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithPath(repoPath).
				WithLanguage("ruby").
				BuildProjectConfig(),
		}

		// when
		err = commands.AddFilesToWorktree(ctx, changelogPath, nil, nil)

		// then
		require.NoError(t, err)
	})

	t.Run("should stage the removed fragments and the placeholder that keeps their directory", func(t *testing.T) {
		t.Parallel()

		// given -- a released chlog project: the fragments are committed, and consuming
		// them empties the directory Git would otherwise drop from the tree
		repoPath, repo := createTestRepo(t)
		wt, err := repo.Worktree()
		require.NoError(t, err)

		fragment := writeFragment(t, repoPath, "100-a1b2.yaml", "kind: Added\nbody: added OAuth2 login\n")
		_, err = wt.Add(filepath.Join(".changes", "unreleased", "100-a1b2.yaml"))
		require.NoError(t, err)
		_, err = wt.Commit("added a fragment", &git.CommitOptions{
			Author: &object.Signature{Name: "Test", Email: "test@test.com", When: time.Now()},
		})
		require.NoError(t, err)

		changelogPath := filepath.Join(repoPath, "CHANGELOG.md")
		require.NoError(t, os.WriteFile(changelogPath, []byte("# Changelog\n"), 0o644))

		ctx := &commands.RepoContext{
			Worktree: wt,
			GlobalConfig: entitybuilders.NewGlobalConfigBuilder().
				WithLanguagesConfig(map[string]entities.LanguageConfig{}).BuildGlobalConfig(),
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithPath(repoPath).
				WithLanguage("").
				BuildProjectConfig(),
		}

		consumed, err := commands.ConsumeChlogFragments(ctx)
		require.NoError(t, err)
		require.NotNil(t, consumed)
		assert.NoFileExists(t, fragment)

		// when
		err = commands.AddFilesToWorktree(ctx, changelogPath, nil, consumed)

		// then
		require.NoError(t, err)
		status, statusErr := wt.Status()
		require.NoError(t, statusErr)
		assert.Equal(t, git.Deleted, status.File(filepath.Join(".changes", "unreleased", "100-a1b2.yaml")).Staging)
		assert.Equal(t, git.Added, status.File(filepath.Join(".changes", "unreleased", ".gitkeep")).Staging)
	})

	t.Run("should add changelog when no version files configured", func(t *testing.T) {
		t.Parallel()

		// given
		repoPath, repo := createTestRepo(t)
		wt, err := repo.Worktree()
		require.NoError(t, err)

		changelogPath := filepath.Join(repoPath, "CHANGELOG.md")
		require.NoError(t, os.WriteFile(changelogPath, []byte("# Changelog\n"), 0o644))

		ctx := &commands.RepoContext{
			Worktree: wt,
			GlobalConfig: entitybuilders.NewGlobalConfigBuilder().
				WithLanguagesConfig(map[string]entities.LanguageConfig{}).
				BuildGlobalConfig(),
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithPath(repoPath).
				WithLanguage("").
				BuildProjectConfig(),
		}

		// when
		err = commands.AddFilesToWorktree(ctx, changelogPath, nil, nil)

		// then
		require.NoError(t, err)
	})
}

// TestCheckPullRequestExistsWithRemote is deliberately not parallel: it mutates package-level globals that other tests read.
//
//nolint:paralleltest // test mutates global state or uses t.Setenv
func TestCheckPullRequestExistsWithRemote(t *testing.T) {
	container := dig.New()
	require.NoError(t, repositories.RegisterProviders(container))
	var registry *repositories.ProviderRegistry
	require.NoError(t, container.Invoke(func(r *repositories.ProviderRegistry) {
		registry = r
	}))
	commands.SetProviderRegistry(registry)
	commands.SetGitOperations(gitInfra.NewGitOperations(registry))

	t.Run("should return false with no token for local bare remote", func(t *testing.T) {
		// given
		repo, _ := createTestRepoWithRemote(t)
		ctx := &commands.RepoContext{
			Repo:          repo,
			GlobalConfig:  entitybuilders.NewGlobalConfigBuilder().BuildGlobalConfig(),
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().BuildProjectConfig(),
		}

		// when -- no token set, so it returns (false, nil)
		exists, err := commands.CheckPullRequestExists(ctx, "chore/bump-1.0.0")

		// then
		require.NoError(t, err)
		assert.False(t, exists)
	})
}

// TestHandleExistingBranchWithRemote is deliberately not parallel: it mutates package-level globals that other tests read.
//
//nolint:paralleltest // test mutates global state or uses t.Setenv
func TestHandleExistingBranchWithRemote(t *testing.T) {
	container := dig.New()
	require.NoError(t, repositories.RegisterProviders(container))
	var registry *repositories.ProviderRegistry
	require.NoError(t, container.Invoke(func(r *repositories.ProviderRegistry) {
		registry = r
	}))
	commands.SetProviderRegistry(registry)
	commands.SetGitOperations(gitInfra.NewGitOperations(registry))

	t.Run("should attempt to create PR when no PR exists for branch", func(t *testing.T) {
		// given
		repo, _ := createTestRepoWithRemote(t)
		wt, err := repo.Worktree()
		require.NoError(t, err)

		ctx := &commands.RepoContext{
			Repo:     repo,
			Worktree: wt,
			GlobalConfig: entitybuilders.NewGlobalConfigBuilder().
				WithGitHubAccessToken("ghp_fake").
				BuildGlobalConfig(),
			ProjectConfig: entitybuilders.NewProjectConfigBuilder().
				WithNewVersion("1.0.0").
				BuildProjectConfig(),
		}

		// when
		err = commands.HandleExistingBranchWithoutPR(ctx, "chore/bump-1.0.0")

		// then -- may fail at PR creation but the path is fully exercised
		// If it fails, it should be from PR creation, not from check
		if err != nil {
			assert.Contains(t, err.Error(), "pull request")
		}
	})
}

func TestResolveDefaultBranchWithRemote(t *testing.T) {
	t.Parallel()

	t.Run("should resolve branch from remote HEAD when set", func(t *testing.T) {
		t.Parallel()

		// given
		repo, _ := createTestRepoWithRemote(t)

		// Set remote HEAD
		head, err := repo.Head()
		require.NoError(t, err)
		err = repo.Storer.SetReference(
			plumbing.NewSymbolicReference("refs/remotes/origin/HEAD", head.Name()),
		)
		require.NoError(t, err)

		// when
		branch := commands.ResolveDefaultBranch(repo)

		// then
		assert.NotEmpty(t, branch)
	})
}

// TestIterateProjectsExtended is deliberately not parallel: it mutates package-level globals that other tests read.
func TestIterateProjectsExtended(t *testing.T) {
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
	t.Run("should process local repo and skip when unreleased is empty", func(t *testing.T) {
		// given
		repoPath, _ := createTestRepo(t)
		changelogPath := filepath.Join(repoPath, "CHANGELOG.md")
		content := "# Changelog\n\n## [Unreleased]\n\n## [1.0.0] - 2026-01-01\n\n### Added\n\n- added initial release\n"
		require.NoError(t, os.WriteFile(changelogPath, []byte(content), 0o644))

		globalConfig := entitybuilders.NewGlobalConfigBuilder().
			WithProjects([]entities.ProjectConfig{
				{Path: repoPath, Name: "test", Language: "golang"},
			}).
			WithLanguagesConfig(map[string]entities.LanguageConfig{}).
			BuildGlobalConfig()

		// when
		err := commands.IterateProjects(globalConfig)

		// then
		require.NoError(t, err)
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should handle mix of local and remote paths", func(t *testing.T) {
		// given
		globalConfig := entitybuilders.NewGlobalConfigBuilder().
			WithProjects([]entities.ProjectConfig{
				{Path: "/nonexistent/local", Name: "local"},
				{Path: "https://github.com/nonexistent/repo.git", Name: "remote"},
			}).
			WithLanguagesConfig(map[string]entities.LanguageConfig{}).
			BuildGlobalConfig()

		// when
		err := commands.IterateProjects(globalConfig)

		// then -- remote clone will fail (no auth), but both paths are exercised
		require.Error(t, err)
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should name every failed project and keep going when a later project succeeds", func(t *testing.T) {
		// given -- the first and last projects fail the way medhub-life/.github-private did,
		// and the one between them succeeds: neither the failure nor the success may stop the
		// run, and the success must not hide the failure before it
		brokenFirst := createUnparseableRepo(t)
		healthy := createReleasedRepo(t)
		brokenLast := createUnparseableRepo(t)

		globalConfig := entitybuilders.NewGlobalConfigBuilder().
			WithProjects([]entities.ProjectConfig{
				{Path: brokenFirst, Name: "broken-first", Language: "golang"},
				{Path: healthy, Name: "healthy", Language: "golang"},
				{Path: brokenLast, Name: "broken-last", Language: "golang"},
			}).
			WithLanguagesConfig(map[string]entities.LanguageConfig{}).
			BuildGlobalConfig()

		// when
		err := commands.IterateProjects(globalConfig)

		// then
		require.Error(t, err)
		assert.Contains(t, err.Error(), brokenFirst+": failed to parse chlog fragment")
		assert.Contains(t, err.Error(), brokenLast+": failed to parse chlog fragment")
		assert.Contains(t, err.Error(), `extra text: "; and kept the rest"`)
		assert.NotContains(t, err.Error(), healthy+": ")
	})

	//nolint:paralleltest // test mutates global state or uses t.Setenv
	t.Run("should return nil when every project succeeds", func(t *testing.T) {
		// given
		globalConfig := entitybuilders.NewGlobalConfigBuilder().
			WithProjects([]entities.ProjectConfig{
				{Path: createReleasedRepo(t), Name: "first", Language: "golang"},
				{Path: createReleasedRepo(t), Name: "second", Language: "golang"},
			}).
			WithLanguagesConfig(map[string]entities.LanguageConfig{}).
			BuildGlobalConfig()

		// when
		err := commands.IterateProjects(globalConfig)

		// then
		require.NoError(t, err)
	})
}
