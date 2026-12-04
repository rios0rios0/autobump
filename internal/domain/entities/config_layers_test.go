package entities_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rios0rios0/autobump/internal/domain/entities"
)

// operatorLayer builds the layer the operator's own configuration is applied as: the only
// one that may name a credential, and the only one decoded strictly.
func operatorLayer(content string) entities.ConfigLayer {
	//nolint:exhaustruct // Optional stays false: a file the operator named must be read
	return entities.ConfigLayer{
		Name:   entities.LayerOperatorConfig,
		Origin: "/home/operator/.autobump.yaml",
		Data:   []byte(content),
		Scope:  entities.ScopeOperator,
		Strict: true,
	}
}

// defaultsLayer builds the built-in-defaults layer.
func defaultsLayer(content string) entities.ConfigLayer {
	//nolint:exhaustruct // the built-in defaults have no origin an operator can look at
	return entities.ConfigLayer{
		Name:   entities.LayerBuiltInDefaults,
		Data:   []byte(content),
		Scope:  entities.ScopeRestricted,
		Strict: true,
	}
}

func TestApplyLayer(t *testing.T) {
	t.Parallel()

	t.Run("should leave a key the layer omits exactly as it was", func(t *testing.T) {
		t.Parallel()

		// given
		base := &entities.GlobalConfig{Versioning: "fork-dot", GitHubAccessToken: "ghp_base"}

		// when
		result, err := entities.ApplyLayer(base, operatorLayer("changelog_path: 'DOCS.md'\n"))

		// then
		require.NoError(t, err)
		assert.Equal(t, "DOCS.md", result.ChangelogPath)
		assert.Equal(t, "fork-dot", result.Versioning, "an omitted key is not a decision")
		assert.Equal(t, "ghp_base", result.GitHubAccessToken)
	})

	t.Run("should let a later layer set false over an earlier true", func(t *testing.T) {
		t.Parallel()

		// given -- this is the property that makes pointers unnecessary for scalars:
		// yaml.v3 writes only the keys the document carries, so "absent" and "false" stay
		// distinguishable without any field changing type
		enabled := true
		base := &entities.GlobalConfig{ExcludeForks: true, DetectChlog: &enabled}

		// when
		result, err := entities.ApplyLayer(
			base, operatorLayer("exclude_forks: false\ndetect_chlog: false\n"),
		)

		// then
		require.NoError(t, err)
		assert.False(t, result.ExcludeForks)
		require.NotNil(t, result.DetectChlog)
		assert.False(t, *result.DetectChlog)
	})

	t.Run("should treat a comments-only document as a layer with nothing to say", func(t *testing.T) {
		t.Parallel()

		// given -- the shipped defaults are nearly all comments, so an empty decode
		// reporting io.EOF must not read as a broken layer
		base := &entities.GlobalConfig{Versioning: "fork-dash"}

		// when
		result, err := entities.ApplyLayer(base, defaultsLayer("# nothing but a comment\n"))

		// then
		require.NoError(t, err)
		assert.Equal(t, "fork-dash", result.Versioning)
	})

	t.Run("should replace a slice wholesale", func(t *testing.T) {
		t.Parallel()

		// given
		base := &entities.GlobalConfig{
			Projects: []entities.ProjectConfig{{Path: "/old/one"}, {Path: "/old/two"}},
		}

		// when
		result, err := entities.ApplyLayer(base, operatorLayer("projects:\n  - path: '/new'\n"))

		// then
		require.NoError(t, err)
		require.Len(t, result.Projects, 1)
		assert.Equal(t, "/new", result.Projects[0].Path)
	})

	t.Run("should deep-merge languages instead of replacing them", func(t *testing.T) {
		t.Parallel()

		// given -- yaml.v3 decodes each map value into a fresh zero element, so without the
		// re-merge this layer would drop go's extensions along with its version files
		base := &entities.GlobalConfig{
			LanguagesConfig: map[string]entities.LanguageConfig{
				"go":     {Extensions: []string{"go"}, VersionFiles: []entities.VersionFile{{Path: "main.go"}}},
				"python": {Extensions: []string{"py"}},
			},
		}

		// when
		result, err := entities.ApplyLayer(base, operatorLayer(
			"languages:\n  go:\n    version_files:\n      - path: 'docs/docs.go'\n",
		))

		// then
		require.NoError(t, err)
		assert.Equal(t, []string{"go"}, result.LanguagesConfig["go"].Extensions)
		require.Len(t, result.LanguagesConfig["go"].VersionFiles, 2)
		assert.Contains(t, result.LanguagesConfig, "python", "an untouched language must survive")
	})

	t.Run("should reject an unknown key in a strict layer", func(t *testing.T) {
		t.Parallel()

		// when
		result, err := entities.ApplyLayer(
			&entities.GlobalConfig{}, operatorLayer("no_such_key: true\n"),
		)

		// then
		require.Error(t, err, "a typo in the operator's own file is theirs to hear about")
		assert.Nil(t, result)
	})

	t.Run("should leave the accumulation untouched when the layer fails", func(t *testing.T) {
		t.Parallel()

		// given
		base := &entities.GlobalConfig{Versioning: "fork-dot", ChangelogPath: "DOCS.md"}

		// when
		_, err := entities.ApplyLayer(base, operatorLayer("versioning: 'semver'\nbroken: [\n"))

		// then
		require.Error(t, err)
		assert.Equal(t, "fork-dot", base.Versioning, "apply is atomic: nothing lands on a failure")
		assert.Equal(t, "DOCS.md", base.ChangelogPath)
	})

	t.Run("should not mutate the configuration it was given", func(t *testing.T) {
		t.Parallel()

		// given
		base := &entities.GlobalConfig{
			Versioning:      "fork-dot",
			LanguagesConfig: map[string]entities.LanguageConfig{"go": {Extensions: []string{"go"}}},
		}

		// when
		result, err := entities.ApplyLayer(base, operatorLayer(
			"versioning: 'semver'\nlanguages:\n  python:\n    extensions:\n      - 'py'\n",
		))

		// then
		require.NoError(t, err)
		assert.Equal(t, "semver", result.Versioning)
		assert.Equal(t, "fork-dot", base.Versioning)
		assert.NotContains(t, base.LanguagesConfig, "python")
	})

	t.Run("should reset a pointer key a later layer sets to null", func(t *testing.T) {
		t.Parallel()

		// given -- yaml.v3 zeroes a pointer, map or slice on an explicit null, so an
		// opt-out toggle can be handed back to the default rather than only flipped
		enabled := true
		base := &entities.GlobalConfig{DetectChlog: &enabled}

		// when
		result, err := entities.ApplyLayer(base, operatorLayer("detect_chlog: null\n"))

		// then
		require.NoError(t, err)
		assert.Nil(t, result.DetectChlog, "nil is 'unset', which resolves to the default")
	})

	t.Run("should leave a scalar key a later layer sets to null", func(t *testing.T) {
		t.Parallel()

		// given -- and yaml.v3 does NOT zero a string or a bool on null, so `versioning:
		// null` inherits rather than clearing. Worth pinning because the asymmetry is
		// surprising and the empty string is what "unset" means for these fields.
		base := &entities.GlobalConfig{Versioning: "fork-dot"}

		// when
		result, err := entities.ApplyLayer(base, operatorLayer("versioning: null\n"))

		// then
		require.NoError(t, err)
		assert.Equal(t, "fork-dot", result.Versioning)
	})

	t.Run("should refuse a removed key in the operator's own file", func(t *testing.T) {
		t.Parallel()

		// given -- yaml.v3 would say only "field refresh_commands not found in type
		// LanguageConfig", which tells an operator nothing about what to write instead
		layer := operatorLayer(
			"languages:\n  typescript:\n    refresh_commands:\n      - run: ['yarn']\n",
		)

		// when
		result, err := entities.ApplyLayer(&entities.GlobalConfig{}, layer)

		// then
		require.ErrorIs(t, err, entities.ErrRemovedConfigKey)
		assert.Contains(t, err.Error(), "refresh: true")
		assert.Nil(t, result)
	})

	t.Run("should ignore a removed key in a repository's own file", func(t *testing.T) {
		t.Parallel()

		// given -- a repository's refresh commands were already dropped before this
		// release, so continuing is what that path has always done
		layer := restrictedLayer(
			"languages:\n  typescript:\n    refresh_commands:\n      - run: ['yarn']\n",
		)

		// when
		result, err := entities.ApplyLayer(&entities.GlobalConfig{}, layer)

		// then
		require.NoError(t, err)
		assert.NotNil(t, result)
	})
}

func TestResolveGlobalConfig(t *testing.T) {
	t.Parallel()

	t.Run("should apply the layers in order", func(t *testing.T) {
		t.Parallel()

		// given
		layers := []entities.ConfigLayer{
			defaultsLayer("versioning: 'semver'\nchangelog_path: 'CHANGELOG.md'\n"),
			operatorLayer("versioning: 'fork-dot'\n"),
		}

		// when
		result, err := entities.ResolveGlobalConfig(layers)

		// then
		require.NoError(t, err)
		assert.Equal(t, "fork-dot", result.Versioning, "the later layer wins")
		assert.Equal(t, "CHANGELOG.md", result.ChangelogPath, "the earlier layer survives")
	})

	t.Run("should merge languages across three layers", func(t *testing.T) {
		t.Parallel()

		// given
		layers := []entities.ConfigLayer{
			defaultsLayer(
				"languages:\n  typescript:\n    extensions: ['ts']\n" +
					"    version_files:\n      - path: 'package.json'\n        patterns: ['a']\n",
			),
			operatorLayer("languages:\n  typescript:\n    extensions: ['tsx']\n"),
			restrictedLayer(
				"languages:\n  typescript:\n    version_files:\n" +
					"      - path: 'package.json'\n        patterns: ['b']\n" +
					"      - path: 'plugins/*/package.json'\n        patterns: ['c']\n",
			),
		}

		// when
		result, err := entities.ResolveGlobalConfig(layers)

		// then
		typescript := result.LanguagesConfig["typescript"]
		require.NoError(t, err)
		assert.Equal(t, []string{"ts", "tsx"}, typescript.Extensions)
		require.Len(t, typescript.VersionFiles, 2,
			"version files still match by path at the third layer, not only the second")
		assert.Equal(t, []string{"b"}, typescript.VersionFiles[0].Patterns)
		assert.Equal(t, "plugins/*/package.json", typescript.VersionFiles[1].Path)
	})

	t.Run("should skip an optional layer that cannot be decoded", func(t *testing.T) {
		t.Parallel()

		// given
		//nolint:exhaustruct // Strict stays false: `main` may be newer than this binary
		published := entities.ConfigLayer{
			Name:     entities.LayerPublishedDefaults,
			Origin:   entities.DefaultConfigURL,
			Data:     []byte("this is not: [ yaml\n"),
			Scope:    entities.ScopeRestricted,
			Optional: true,
		}
		layers := []entities.ConfigLayer{
			defaultsLayer("versioning: 'semver'\n"), published,
		}

		// when
		result, err := entities.ResolveGlobalConfig(layers)

		// then
		require.NoError(t, err, "an unreachable or broken remote must not stop a release")
		assert.Equal(t, "semver", result.Versioning)
	})

	t.Run("should fail when a required layer cannot be decoded", func(t *testing.T) {
		t.Parallel()

		// given
		layers := []entities.ConfigLayer{operatorLayer("this is not: [ yaml\n")}

		// when
		result, err := entities.ResolveGlobalConfig(layers)

		// then
		require.Error(t, err, "a file the operator named must be readable")
		assert.Nil(t, result)
	})

	t.Run("should resolve a token file over the folded configuration", func(t *testing.T) {
		t.Parallel()

		// given -- finalisation runs once, at the end. Running it per layer would read a
		// token path off disk even when the next layer replaced it.
		layers := []entities.ConfigLayer{
			defaultsLayer("# nothing\n"),
			operatorLayer("github_access_token: 'ghp_inline'\nprojects:\n  - path: '/a/repo.git'\n"),
		}

		// when
		result, err := entities.ResolveGlobalConfig(layers)

		// then
		require.NoError(t, err)
		assert.Equal(t, "ghp_inline", result.GitHubAccessToken)
		assert.Equal(t, "repo", result.Projects[0].Name)
	})
}

// TestResolveGlobalConfigEnvironment is deliberately not parallel: it calls t.Setenv, which
// the runtime forbids in a parallel test, and it records the standard logger, which every
// test in the package shares.
func TestResolveGlobalConfigEnvironment(t *testing.T) {
	t.Run("should expand the operator's ${ENV_VAR} reference in a top-level token", func(t *testing.T) {
		// given -- the shape that sent a literal `${GH_TOKEN}` to GitHub, which refused it
		t.Setenv("AUTOBUMP_TEST_GITHUB_TOKEN", "fixture-github-token-placeholder")
		layers := []entities.ConfigLayer{
			defaultsLayer("# nothing\n"),
			operatorLayer("github_access_token: '${AUTOBUMP_TEST_GITHUB_TOKEN}'\n"),
		}

		// when
		result, err := entities.ResolveGlobalConfig(layers)

		// then
		require.NoError(t, err)
		assert.Equal(t, "fixture-github-token-placeholder", result.GitHubAccessToken)
	})

	t.Run("should expand only the reference left after folding, never one a later layer replaced", func(t *testing.T) {
		// given -- resolved per layer, the replaced reference would be expanded, and warned
		// about, on the way past
		t.Setenv("AUTOBUMP_TEST_GITHUB_TOKEN", "fixture-github-token-placeholder")
		t.Setenv("AUTOBUMP_TEST_REPLACED_TOKEN", "")
		require.NoError(t, os.Unsetenv("AUTOBUMP_TEST_REPLACED_TOKEN"))
		logs := recordLogs(t)
		layers := []entities.ConfigLayer{
			operatorLayer("github_access_token: '${AUTOBUMP_TEST_REPLACED_TOKEN}'\n"),
			operatorLayer("github_access_token: '${AUTOBUMP_TEST_GITHUB_TOKEN}'\n"),
		}

		// when
		result, err := entities.ResolveGlobalConfig(layers)

		// then
		require.NoError(t, err)
		assert.Equal(t, "fixture-github-token-placeholder", result.GitHubAccessToken)
		assert.False(t, logs.mentions("AUTOBUMP_TEST_REPLACED_TOKEN"),
			"a reference replaced by a later layer must never be resolved")
	})
}

// TestApplyProjectLayerRefresh covers the path a release actually takes: the repository's
// own .autobump.yaml is folded onto both the configuration and the `projects[]` entry, and
// RefreshEnabled is then asked whether to regenerate the lockfile.
//
// This is the flow that shipped three backstage-plugin-code-health releases with a stale
// yarn.lock, because `refresh: true` could previously only come from the operator's file.
func TestApplyProjectLayerRefresh(t *testing.T) {
	t.Parallel()

	t.Run("should enable the refresh from the repository's own file", func(t *testing.T) {
		t.Parallel()

		// given
		projectConfig := &entities.ProjectConfig{} //nolint:exhaustruct // the layer fills it
		layer := restrictedLayer("languages:\n  typescript:\n    refresh: true\n")

		// when
		config, err := entities.ApplyProjectLayer(
			&entities.GlobalConfig{}, projectConfig, layer, //nolint:exhaustruct // ditto
		)

		// then
		require.NoError(t, err)
		assert.True(t, entities.RefreshEnabled(config, projectConfig, "typescript"))
	})

	t.Run("should carry a top-level refresh onto the project entry", func(t *testing.T) {
		t.Parallel()

		// given
		projectConfig := &entities.ProjectConfig{} //nolint:exhaustruct // the layer fills it
		layer := restrictedLayer("refresh: true\n")

		// when
		config, err := entities.ApplyProjectLayer(
			&entities.GlobalConfig{}, projectConfig, layer, //nolint:exhaustruct // ditto
		)

		// then
		require.NoError(t, err)
		require.NotNil(t, projectConfig.Refresh)
		assert.True(t, *projectConfig.Refresh)
		assert.True(t, entities.RefreshEnabled(config, projectConfig, "typescript"))
	})

	t.Run("should let the repository switch an inherited refresh off", func(t *testing.T) {
		t.Parallel()

		// given -- off has always been honoured, and still is
		enabled := true
		base := &entities.GlobalConfig{Refresh: &enabled} //nolint:exhaustruct // only this key
		projectConfig := &entities.ProjectConfig{}        //nolint:exhaustruct // the layer fills it
		layer := restrictedLayer("refresh: false\n")

		// when
		config, err := entities.ApplyProjectLayer(base, projectConfig, layer)

		// then
		require.NoError(t, err)
		assert.False(t, entities.RefreshEnabled(config, projectConfig, "typescript"))
	})

	for _, testCase := range refreshVetoCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			// given -- the veto has to come from a real operator document, because
			// it is the key's *presence* there that separates "the operator said
			// no" from "nobody said anything". The repository is folded afterwards,
			// as it is in a real run.
			layers := make([]entities.ConfigLayer, 0, len(testCase.operatorDocs)+1)
			layers = append(layers, defaultsLayer("# nothing\n"))
			for _, doc := range testCase.operatorDocs {
				layers = append(layers, operatorLayer(doc))
			}

			base, err := entities.ResolveGlobalConfig(layers)
			require.NoError(t, err)

			projectConfig := &entities.ProjectConfig{} //nolint:exhaustruct // the layer fills it

			// when
			config, err := entities.ApplyProjectLayer(
				base, projectConfig, restrictedLayer(testCase.projectDoc),
			)

			// then -- the resolved answer is what matters, not just the entry:
			// RefreshEnabled reads projectConfig.Refresh before anything on
			// GlobalConfig, so a veto guarding only the latter would be read past
			require.NoError(t, err)
			assert.Equal(t, testCase.enabled,
				entities.RefreshEnabled(config, projectConfig, "typescript"))

			if !testCase.enabled {
				assert.Nil(t, projectConfig.Refresh,
					"a vetoed enable must not reach the project entry at all")
			}
		})
	}
}

// vetoCase is one operator position put to a repository asking for a refresh.
type vetoCase struct {
	name         string
	operatorDocs []string
	projectDoc   string
	enabled      bool
}

// refreshVetoCases covers the four positions an operator can be in. The
// omitted-key row is the one the feature exists for and the one a veto must not
// swallow; the rest are what the first cut of this change got wrong by assuming
// layer order supplied a veto it did not.
func refreshVetoCases() []vetoCase {
	return []vetoCase{
		{
			name:         "an explicit operator refresh:false vetoes the repository",
			operatorDocs: []string{"refresh: false\n"},
			projectDoc:   "refresh: true\n",
			enabled:      false,
		},
		{
			name:         "the veto reaches a per-language enable too",
			operatorDocs: []string{"refresh: false\n"},
			projectDoc:   "languages:\n  typescript:\n    refresh: true\n",
			enabled:      false,
		},
		{
			name:         "an omitted key is not a veto",
			operatorDocs: []string{"bump_branch_prefix: 'chore/bump-'\n"},
			projectDoc:   "refresh: true\n",
			enabled:      true,
		},
		{
			name:         "a later operator document lifts an earlier veto",
			operatorDocs: []string{"refresh: false\n", "refresh: true\n"},
			projectDoc:   "refresh: true\n",
			enabled:      true,
		},
	}
}

// TestApplyProjectLayerSkip covers the repository's opt-out. `skip` takes a repository out
// of every release, so it is honoured from the repository's own .autobump.yaml and from no
// other layer: a skip shipped in the binary or fetched over the network would stop every
// release a run reaches at once.
func TestApplyProjectLayerSkip(t *testing.T) {
	t.Parallel()

	t.Run("should carry the skip and its reason when the repository's own file sets them", func(t *testing.T) {
		t.Parallel()

		// given
		projectConfig := &entities.ProjectConfig{} //nolint:exhaustruct // the layer fills it
		layer := restrictedLayer("skip: true\nreason: 'released upstream'\n")

		// when
		_, err := entities.ApplyProjectLayer(
			&entities.GlobalConfig{}, projectConfig, layer, //nolint:exhaustruct // ditto
		)

		// then
		require.NoError(t, err)
		assert.True(t, projectConfig.IsSkipped())
		assert.Equal(t, "released upstream", projectConfig.SkipReason())
	})

	t.Run("should skip without a reason when the repository's own file gives none", func(t *testing.T) {
		t.Parallel()

		// given
		projectConfig := &entities.ProjectConfig{} //nolint:exhaustruct // the layer fills it
		layer := restrictedLayer("skip: true\n")

		// when
		_, err := entities.ApplyProjectLayer(
			&entities.GlobalConfig{}, projectConfig, layer, //nolint:exhaustruct // ditto
		)

		// then
		require.NoError(t, err)
		assert.True(t, projectConfig.IsSkipped())
		assert.Empty(t, projectConfig.SkipReason())
	})

	t.Run("should not skip when the repository's own file omits the key", func(t *testing.T) {
		t.Parallel()

		// given -- a reason on its own asks for nothing
		projectConfig := &entities.ProjectConfig{} //nolint:exhaustruct // the layer fills it
		layer := restrictedLayer("versioning: 'fork-dot'\nreason: 'no skip was asked for'\n")

		// when
		_, err := entities.ApplyProjectLayer(
			&entities.GlobalConfig{}, projectConfig, layer, //nolint:exhaustruct // ditto
		)

		// then -- the rest of the document still applies
		require.NoError(t, err)
		assert.False(t, projectConfig.IsSkipped())
		assert.Empty(t, projectConfig.SkipReason())
		assert.Equal(t, entities.VersioningForkDot, projectConfig.Versioning)
	})

	t.Run("should not skip when the repository's own file sets the key to false", func(t *testing.T) {
		t.Parallel()

		// given
		projectConfig := &entities.ProjectConfig{} //nolint:exhaustruct // the layer fills it
		layer := restrictedLayer("skip: false\nreason: 'kept for later'\n")

		// when
		_, err := entities.ApplyProjectLayer(
			&entities.GlobalConfig{}, projectConfig, layer, //nolint:exhaustruct // ditto
		)

		// then
		require.NoError(t, err)
		assert.False(t, projectConfig.IsSkipped())
		assert.Empty(t, projectConfig.SkipReason())
	})

	t.Run("should collapse a multi-line reason onto one line when the skip is carried", func(t *testing.T) {
		t.Parallel()

		// given -- the reason is logged, and a second line in it would print as a log line
		// of its own
		projectConfig := &entities.ProjectConfig{} //nolint:exhaustruct // the layer fills it
		layer := restrictedLayer(
			"skip: true\nreason: |\n  mirror of the upstream repository\n" +
				"  level=info msg=\"Successfully processed project\"\n",
		)

		// when
		_, err := entities.ApplyProjectLayer(
			&entities.GlobalConfig{}, projectConfig, layer, //nolint:exhaustruct // ditto
		)

		// then
		require.NoError(t, err)
		assert.True(t, projectConfig.IsSkipped())
		assert.Equal(t,
			"mirror of the upstream repository level=info msg=\"Successfully processed project\"",
			projectConfig.SkipReason(),
		)
	})

	t.Run("should not skip any project when only the defaults set the key", func(t *testing.T) {
		t.Parallel()

		// given -- the shipped and the fetched defaults both decode through the same
		// restricted schema as the repository's file
		base, err := entities.ResolveGlobalConfig([]entities.ConfigLayer{
			defaultsLayer("skip: true\nreason: 'shipped in the binary'\n"),
			publishedLayer("skip: true\nreason: 'fetched from the network'\n"),
		})
		require.NoError(t, err)

		projectConfig := &entities.ProjectConfig{} //nolint:exhaustruct // the layer fills it

		// when
		_, err = entities.ApplyProjectLayer(base, projectConfig, restrictedLayer("versioning: 'semver'\n"))

		// then
		require.NoError(t, err)
		assert.False(t, projectConfig.IsSkipped())
		assert.Empty(t, projectConfig.SkipReason())
	})

	t.Run("should refuse a skip in an entry of the operator's own projects list", func(t *testing.T) {
		t.Parallel()

		// given -- an operator who does not want a project released leaves it out of
		// `projects[]`; the skip is the repository's to declare, not the operator's
		layer := operatorLayer("projects:\n  - path: '/home/operator/repo'\n    skip: true\n")

		// when
		cfg, err := entities.ApplyLayer(&entities.GlobalConfig{}, layer) //nolint:exhaustruct // empty base

		// then
		require.Error(t, err)
		assert.Nil(t, cfg)
		assert.Contains(t, err.Error(), "skip")
	})

	t.Run("should report no skip when the project entry is nil", func(t *testing.T) {
		t.Parallel()

		// given
		var projectConfig *entities.ProjectConfig

		// when
		skipped := projectConfig.IsSkipped()
		reason := projectConfig.SkipReason()

		// then
		assert.False(t, skipped)
		assert.Empty(t, reason)
	})
}

func TestApplyProjectLayerDeclaredVersionFiles(t *testing.T) {
	t.Parallel()

	t.Run("should record the version files the repository's own file declares", func(t *testing.T) {
		t.Parallel()

		// given
		projectConfig := &entities.ProjectConfig{} //nolint:exhaustruct // the layer fills it
		layer := restrictedLayer(
			"languages:\n  typescript:\n    version_files:\n" +
				"      - path: 'package.json'\n        patterns: ['(\"forkVersion\":\\s*\")[^\"]+(\")']\n",
		)

		// when
		_, err := entities.ApplyProjectLayer(
			&entities.GlobalConfig{}, projectConfig, layer, //nolint:exhaustruct // ditto
		)

		// then
		require.NoError(t, err)
		assert.Equal(t, []entities.VersionFile{{
			Path:     "package.json",
			Patterns: []string{`("forkVersion":\s*")[^"]+(")`},
		}}, projectConfig.DeclaredVersionFiles("typescript"))
		assert.Nil(t, projectConfig.DeclaredVersionFiles("go"))
	})

	t.Run("should record nothing when the repository's own file declares no version files", func(t *testing.T) {
		t.Parallel()

		// given -- the built-in defaults already carry a typescript version file
		base := &entities.GlobalConfig{ //nolint:exhaustruct // only the languages matter
			LanguagesConfig: map[string]entities.LanguageConfig{
				"typescript": { //nolint:exhaustruct // only the version files matter
					VersionFiles: []entities.VersionFile{{Path: "package.json", Patterns: []string{"x"}}},
				},
			},
		}
		projectConfig := &entities.ProjectConfig{} //nolint:exhaustruct // the layer fills it
		layer := restrictedLayer("versioning: 'fork-dot'\nlanguages:\n  typescript:\n    refresh: false\n")

		// when
		config, err := entities.ApplyProjectLayer(base, projectConfig, layer)

		// then
		require.NoError(t, err)
		assert.Nil(t, projectConfig.DeclaredVersionFiles("typescript"))
		assert.Len(t, config.LanguagesConfig["typescript"].VersionFiles, 1)
	})
}
