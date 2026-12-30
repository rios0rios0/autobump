package commands_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rios0rios0/autobump/configs"
	"github.com/rios0rios0/autobump/internal/domain/commands"
	"github.com/rios0rios0/autobump/internal/domain/entities"
	"github.com/rios0rios0/autobump/test/domain/entitybuilders"
)

// forkProjectConfig is a fork's own .autobump.yaml, verbatim: the YAML quoting of the
// pattern is part of what these tests prove, so it is not rebuilt from a Go string.
const forkProjectConfig = `changelog_path: 'CHANGELOG_PROPRIETARY.md'
versioning: 'fork-dot'

# Fork modes rewrite only the version files declared here. "forkVersion" in the root
# package.json carries the fork's four-part version, which the release pipeline checks
# against the tag; "version" keeps the upstream X.Y.Z and is left alone.
languages:
  typescript:
    version_files:
      - path: 'package.json'
        patterns: ['("forkVersion":\s*")[^"]+(")']
`

// forkPackageJSON is the top of a fork's package.json: the upstream "version", the fork's
// own "forkVersion" right below it, and a nested "version" that no rewrite may reach.
const forkPackageJSON = `{
  "name": "upstream-dashboards",
  "description": "A browser based analytics and search dashboard.",
  "keywords": [
    "dashboards",
    "analytics"
  ],
  "private": true,
  "version": "3.3.0",
  "forkVersion": "3.3.0.28",
  "branch": "main",
  "types": "./upstream_dashboards.d.ts",
  "build": {
    "number": 8467,
    "version": "3.3.0"
  }
}
`

const forkChangelog = "# Changelog\n\n## [Unreleased]\n\n### Fixed\n\n- fixed the sidebar background\n\n" +
	"## [3.3.0.28] - 2026-12-01\n\n### Fixed\n\n- raised the job timeout\n"

// forkRepo is a fork's checkout, committed, with the four configuration layers resolved
// the way a release resolves them and the language detected from its files.
type forkRepo struct {
	path     string
	worktree *git.Worktree
	ctx      *commands.RepoContext
}

type forkRepoFiles struct {
	projectConfig  string
	operatorConfig string
	changelogName  string
	changelog      string
	packageJSON    string
}

func newForkRepo(t *testing.T, files forkRepoFiles) forkRepo {
	t.Helper()

	repoPath, repo := createTestRepo(t)
	wt, err := repo.Worktree()
	require.NoError(t, err)

	for name, content := range map[string]string{
		".autobump.yaml":    files.projectConfig,
		files.changelogName: files.changelog,
		"package.json":      files.packageJSON,
		"tsconfig.json":     "{}\n",
		"yarn.lock":         "# yarn lockfile v1\n",
	} {
		require.NoError(t, os.WriteFile(filepath.Join(repoPath, name), []byte(content), 0o644))
		_, err = wt.Add(name)
		require.NoError(t, err)
	}
	_, err = wt.Commit("added the fork's files", &git.CommitOptions{
		Author: &object.Signature{Name: "Test", Email: "test@test.com", When: time.Now()},
	})
	require.NoError(t, err)

	globalConfig := builtInDefaults(t)
	if files.operatorConfig != "" {
		//nolint:exhaustruct // Optional stays false: a file the operator named must be read
		globalConfig, err = entities.ApplyLayer(globalConfig, entities.ConfigLayer{
			Name:   entities.LayerOperatorConfig,
			Origin: "/home/operator/.autobump.yaml",
			Data:   []byte(files.operatorConfig),
			Scope:  entities.ScopeOperator,
			Strict: true,
		})
		require.NoError(t, err)
	}

	projectConfig := entitybuilders.NewProjectConfigBuilder().WithPath(repoPath).BuildProjectConfig()
	globalConfig = commands.LoadProjectConfigOverrides(globalConfig, projectConfig, repoPath)

	projectConfig.Language, err = commands.DetectProjectLanguage(globalConfig, repoPath)
	require.NoError(t, err)

	return forkRepo{
		path:     repoPath,
		worktree: wt,
		ctx: &commands.RepoContext{
			Repo:          repo,
			Worktree:      wt,
			GlobalConfig:  globalConfig,
			ProjectConfig: projectConfig,
		},
	}
}

// builtInDefaults resolves the defaults shipped in the binary, the base every run starts
// from, so their own package.json entry is in play exactly as it is in the field.
func builtInDefaults(t *testing.T) *entities.GlobalConfig {
	t.Helper()

	//nolint:exhaustruct // the built-in defaults have no origin an operator can look at
	config, err := entities.ApplyLayer(&entities.GlobalConfig{}, entities.ConfigLayer{
		Name:   entities.LayerBuiltInDefaults,
		Data:   configs.Default,
		Scope:  entities.ScopeRestricted,
		Strict: true,
	})
	require.NoError(t, err)

	return config
}

func (r forkRepo) release(t *testing.T, changelogName string) string {
	t.Helper()

	require.NoError(t, commands.UpdateChangelogAndVersionFiles(r.ctx, filepath.Join(r.path, changelogName)))

	content, err := os.ReadFile(filepath.Join(r.path, "package.json"))
	require.NoError(t, err)

	return string(content)
}

func (r forkRepo) packageJSONStaging(t *testing.T) git.StatusCode {
	t.Helper()

	status, err := r.worktree.Status()
	require.NoError(t, err)

	return status.File("package.json").Staging
}

func TestUpdateChangelogAndVersionFilesForkModes(t *testing.T) {
	t.Parallel()

	t.Run("should detect a fork with package.json, tsconfig.json and yarn.lock as typescript", func(t *testing.T) {
		t.Parallel()

		// given
		repo := newForkRepo(t, forkRepoFiles{
			projectConfig: forkProjectConfig,
			changelogName: "CHANGELOG_PROPRIETARY.md",
			changelog:     forkChangelog,
			packageJSON:   forkPackageJSON,
		})

		// when
		language := repo.ctx.ProjectConfig.Language

		// then -- the declaration is keyed by this name, so it is pinned here
		assert.Equal(t, "typescript", language)
	})

	t.Run("should write the fork version into the field the fork declares and nowhere else", func(t *testing.T) {
		t.Parallel()

		// given
		repo := newForkRepo(t, forkRepoFiles{
			projectConfig: forkProjectConfig,
			changelogName: "CHANGELOG_PROPRIETARY.md",
			changelog:     forkChangelog,
			packageJSON:   forkPackageJSON,
		})

		// when
		content := repo.release(t, "CHANGELOG_PROPRIETARY.md")

		// then
		assert.Equal(t, "3.3.0.29", repo.ctx.ProjectConfig.NewVersion)
		assert.Contains(t, content, "  \"forkVersion\": \"3.3.0.29\",\n  \"branch\": \"main\",\n")
		assert.Contains(t, content, "  \"private\": true,\n  \"version\": \"3.3.0\",\n")
		assert.Contains(t, content, "    \"version\": \"3.3.0\"\n")
		assert.Equal(t, git.Modified, repo.packageJSONStaging(t))
	})

	t.Run("should write the fork-dash version into the declared field", func(t *testing.T) {
		t.Parallel()

		// given
		repo := newForkRepo(t, forkRepoFiles{
			projectConfig: "versioning: 'fork-dash'\nlanguages:\n  typescript:\n    version_files:\n" +
				"      - path: 'package.json'\n        patterns: ['(\"forkVersion\":\\s*\")[^\"]+(\")']\n",
			changelogName: "CHANGELOG.md",
			changelog: "## [Unreleased]\n\n### Changed\n\n- changed the link color\n\n" +
				"## [1.21.0-14] - 2026-11-20\n",
			packageJSON: "{\n  \"version\": \"1.21.0\",\n  \"forkVersion\": \"1.21.0-14\"\n}\n",
		})

		// when
		content := repo.release(t, "CHANGELOG.md")

		// then
		assert.JSONEq(t, "{\n  \"version\": \"1.21.0\",\n  \"forkVersion\": \"1.21.0-15\"\n}\n", content)
	})

	t.Run("should rewrite no version file when the fork declares none", func(t *testing.T) {
		t.Parallel()

		// given -- the built-in package.json entry is in the configuration, as it always is
		repo := newForkRepo(t, forkRepoFiles{
			projectConfig: "changelog_path: 'CHANGELOG_PROPRIETARY.md'\nversioning: 'fork-dot'\n",
			changelogName: "CHANGELOG_PROPRIETARY.md",
			changelog:     forkChangelog,
			packageJSON:   forkPackageJSON,
		})

		// when
		content := repo.release(t, "CHANGELOG_PROPRIETARY.md")

		// then
		assert.Equal(t, "3.3.0.29", repo.ctx.ProjectConfig.NewVersion)
		assert.JSONEq(t, forkPackageJSON, content)
	})

	t.Run("should not apply a version file the operator's own configuration declares", func(t *testing.T) {
		t.Parallel()

		// given -- the operator's file is not the fork speaking for itself
		repo := newForkRepo(t, forkRepoFiles{
			projectConfig: "changelog_path: 'CHANGELOG_PROPRIETARY.md'\nversioning: 'fork-dot'\n",
			operatorConfig: "languages:\n  typescript:\n    version_files:\n" +
				"      - path: 'package.json'\n        patterns: ['(\"forkVersion\":\\s*\")[^\"]+(\")']\n",
			changelogName: "CHANGELOG_PROPRIETARY.md",
			changelog:     forkChangelog,
			packageJSON:   forkPackageJSON,
		})

		// when
		content := repo.release(t, "CHANGELOG_PROPRIETARY.md")

		// then
		assert.JSONEq(t, forkPackageJSON, content)
	})

	t.Run("should keep rewriting the built-in version files in semver mode", func(t *testing.T) {
		t.Parallel()

		// given
		repo := newForkRepo(t, forkRepoFiles{
			projectConfig: "refresh: false\n",
			changelogName: "CHANGELOG.md",
			changelog:     "## [Unreleased]\n\n### Added\n\n- added a panel\n\n## [3.3.0] - 2026-11-20\n",
			packageJSON:   forkPackageJSON,
		})

		// when
		content := repo.release(t, "CHANGELOG.md")

		// then
		assert.Equal(t, "3.4.0", repo.ctx.ProjectConfig.NewVersion)
		assert.Contains(t, content, "  \"version\": \"3.4.0\",\n  \"forkVersion\": \"3.3.0.28\",\n")
		assert.Contains(t, content, "    \"version\": \"3.3.0\"\n")
	})
}

func TestForkReleaseVersionFiles(t *testing.T) {
	t.Parallel()

	const checklist = "\n### Review Checklist\n\n" +
		"- [ ] Verify build passes\n- [ ] Verify tests pass\n- [ ] Review changelog entries\n"

	// Both forks carry the package.json and the VERSION file. They differ only in what their
	// own .autobump.yaml declares.
	testCases := []struct {
		name          string
		projectConfig string
		expected      string
	}{
		{
			name:          "should name no version file in the pull request when the fork declares none",
			projectConfig: "versioning: 'fork-dot'\n",
			expected:      checklist + "\n---\n",
		},
		{
			name: "should name only the declared version file in the pull request when the fork declares one",
			projectConfig: "versioning: 'fork-dot'\nlanguages:\n  typescript:\n    version_files:\n" +
				"      - path: 'VERSION'\n        patterns: ['(^)\\S+($)']\n",
			expected: "- Updated version in `VERSION`\n" + checklist + "- [ ] Verify version file updates\n\n---\n",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			// given
			repo := newForkRepo(t, forkRepoFiles{
				projectConfig: testCase.projectConfig,
				changelogName: "CHANGELOG.md",
				changelog:     forkChangelog,
				packageJSON:   forkPackageJSON,
			})
			require.NoError(t, os.WriteFile(filepath.Join(repo.path, "VERSION"), []byte("3.3.0.28"), 0o600))
			repo.release(t, "CHANGELOG.md")

			// when
			description := commands.GeneratePRDescription(repo.ctx)

			// then
			assert.Contains(t, description,
				"### Changes\n\n- Updated `CHANGELOG.md` with the new version and date\n"+testCase.expected)
		})
	}

	t.Run("should leave an uncommitted edit out of the release when the fork does not declare the file",
		func(t *testing.T) {
			t.Parallel()

			// given
			repo := newForkRepo(t, forkRepoFiles{
				projectConfig: "versioning: 'fork-dot'\n",
				changelogName: "CHANGELOG.md",
				changelog:     forkChangelog,
				packageJSON:   forkPackageJSON,
			})
			edited := strings.Replace(forkPackageJSON, "upstream-dashboards", "renamed-dashboards", 1)
			require.NoError(t, os.WriteFile(filepath.Join(repo.path, "package.json"), []byte(edited), 0o600))

			// when
			content := repo.release(t, "CHANGELOG.md")

			// then
			assert.Equal(t, edited, content)
			assert.Equal(t, git.Unmodified, repo.packageJSONStaging(t))
		})
}
