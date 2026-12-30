package commands_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rios0rios0/autobump/internal/domain/commands"
	"github.com/rios0rios0/autobump/internal/domain/entities"
)

func TestParseForkVersion(t *testing.T) {
	t.Parallel()

	t.Run("should parse 4-segment fork version when mode is fork-dot", func(t *testing.T) {
		t.Parallel()

		// given
		input := "3.3.0.16"

		// when
		parsed, err := commands.ParseForkVersion(input, entities.VersioningForkDot)

		// then
		require.NoError(t, err)
		require.NotNil(t, parsed)
		assert.Equal(t, "3.3.0", parsed.Upstream)
		assert.Equal(t, ".", parsed.Separator)
		assert.Equal(t, 16, parsed.Fork)
	})

	t.Run("should parse dash-separated fork version when mode is fork-dash", func(t *testing.T) {
		t.Parallel()

		// given
		input := "1.21.0-9"

		// when
		parsed, err := commands.ParseForkVersion(input, entities.VersioningForkDash)

		// then
		require.NoError(t, err)
		assert.Equal(t, "1.21.0", parsed.Upstream)
		assert.Equal(t, "-", parsed.Separator)
		assert.Equal(t, 9, parsed.Fork)
	})

	t.Run("should accept either separator when mode is empty", func(t *testing.T) {
		t.Parallel()

		// given
		dotInput := "v2.5.1.42"
		dashInput := "v2.5.1-42"

		// when
		dotParsed, dotErr := commands.ParseForkVersion(dotInput, "")
		dashParsed, dashErr := commands.ParseForkVersion(dashInput, "")

		// then
		require.NoError(t, dotErr)
		require.NoError(t, dashErr)
		assert.Equal(t, ".", dotParsed.Separator)
		assert.Equal(t, "-", dashParsed.Separator)
		assert.Equal(t, 42, dotParsed.Fork)
		assert.Equal(t, 42, dashParsed.Fork)
	})

	t.Run("should reject 4-segment version when mode is fork-dash", func(t *testing.T) {
		t.Parallel()

		// given
		input := "3.3.0.16"

		// when
		_, err := commands.ParseForkVersion(input, entities.VersioningForkDash)

		// then
		require.Error(t, err)
		assert.ErrorIs(t, err, commands.ErrInvalidForkVersion)
	})

	t.Run("should reject dash-separated version when mode is fork-dot", func(t *testing.T) {
		t.Parallel()

		// given
		input := "1.21.0-9"

		// when
		_, err := commands.ParseForkVersion(input, entities.VersioningForkDot)

		// then
		require.Error(t, err)
		assert.ErrorIs(t, err, commands.ErrInvalidForkVersion)
	})

	t.Run("should reject malformed version strings", func(t *testing.T) {
		t.Parallel()

		// given
		bogusInputs := []string{
			"",
			"3.3.0",
			"3.3.0.",
			"3.3.0.x",
			"foo.bar.baz.1",
			"3.3.0.16-rc1",
		}

		for _, input := range bogusInputs {
			// when
			_, err := commands.ParseForkVersion(input, entities.VersioningForkDot)

			// then
			require.Errorf(t, err, "input %q should fail to parse", input)
		}
	})
}

func TestNextForkVersion(t *testing.T) {
	t.Parallel()

	t.Run("should bump only the trailing digit when mode is fork-dot", func(t *testing.T) {
		t.Parallel()

		// given
		current := "3.3.0.16"

		// when
		next, err := commands.NextForkVersion(current, entities.VersioningForkDot)

		// then
		require.NoError(t, err)
		assert.Equal(t, "3.3.0.17", next)
	})

	t.Run("should bump only the trailing digit when mode is fork-dash", func(t *testing.T) {
		t.Parallel()

		// given
		current := "1.21.0-9"

		// when
		next, err := commands.NextForkVersion(current, entities.VersioningForkDash)

		// then
		require.NoError(t, err)
		assert.Equal(t, "1.21.0-10", next)
	})

	t.Run("should seed initial version when current is empty for fork-dot", func(t *testing.T) {
		t.Parallel()

		// given / when
		next, err := commands.NextForkVersion("", entities.VersioningForkDot)

		// then
		require.NoError(t, err)
		assert.Equal(t, entities.InitialReleaseVersion+".1", next)
	})

	t.Run("should seed initial version when current is empty for fork-dash", func(t *testing.T) {
		t.Parallel()

		// given / when
		next, err := commands.NextForkVersion("", entities.VersioningForkDash)

		// then
		require.NoError(t, err)
		assert.Equal(t, entities.InitialReleaseVersion+"-1", next)
	})

	t.Run("should fail when mode is not a fork mode", func(t *testing.T) {
		t.Parallel()

		// given / when
		_, err := commands.NextForkVersion("1.0.0", entities.VersioningSemver)

		// then
		require.Error(t, err)
		assert.ErrorIs(t, err, commands.ErrInvalidForkVersion)
	})
}

func TestIsForkVersioning(t *testing.T) {
	t.Parallel()

	t.Run("should return true for fork-dot and fork-dash", func(t *testing.T) {
		t.Parallel()

		// given / when / then
		assert.True(t, commands.IsForkVersioning(entities.VersioningForkDot))
		assert.True(t, commands.IsForkVersioning(entities.VersioningForkDash))
	})

	t.Run("should return false for semver and unknown modes", func(t *testing.T) {
		t.Parallel()

		// given / when / then
		assert.False(t, commands.IsForkVersioning(entities.VersioningSemver))
		assert.False(t, commands.IsForkVersioning(""))
		assert.False(t, commands.IsForkVersioning("calver"))
	})
}

func TestFindLatestForkVersion(t *testing.T) {
	t.Parallel()

	t.Run("should find latest fork-dot version while skipping unreleased", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"",
			"## [3.3.0.16] - 2026-04-20",
			"",
			"## [3.3.0.15] - 2026-03-25",
		}

		// when
		parsed, err := commands.FindLatestForkVersion(lines, entities.VersioningForkDot)

		// then
		require.NoError(t, err)
		assert.Equal(t, "3.3.0.16", parsed.String())
	})

	t.Run("should find latest fork-dash version while skipping unreleased", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"## [Unreleased]",
			"",
			"## [1.21.0-9] - 2026-01-12",
			"",
			"## [1.21.0-8] - 2025-12-29",
		}

		// when
		parsed, err := commands.FindLatestForkVersion(lines, entities.VersioningForkDash)

		// then
		require.NoError(t, err)
		assert.Equal(t, "1.21.0-9", parsed.String())
	})

	t.Run("should ignore headers that do not match the requested mode", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"## [Unreleased]",
			"",
			"## [1.0.0] - 2026-01-01",
		}

		// when
		_, err := commands.FindLatestForkVersion(lines, entities.VersioningForkDot)

		// then
		require.Error(t, err)
		assert.ErrorIs(t, err, commands.ErrNoForkVersionFound)
	})
}

func TestProcessForkChangelog(t *testing.T) {
	t.Parallel()

	t.Run("should rewrite changelog with next fork-dot version", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"",
			"### Fixed",
			"",
			"- fixed sidebar selected item background",
			"",
			"## [3.3.0.16] - 2026-04-20",
			"",
			"### Fixed",
			"",
			"- raised job timeout",
		}

		// when
		nextVersion, newContent, err := commands.ProcessForkChangelog(lines, entities.VersioningForkDot)

		// then
		require.NoError(t, err)
		assert.Equal(t, "3.3.0.17", nextVersion)
		joined := strings.Join(newContent, "\n")
		assert.Contains(t, joined, "## [Unreleased]")
		assert.Contains(t, joined, "## [3.3.0.17] - ")
		assert.Contains(t, joined, "- fixed sidebar selected item background")
		assert.Contains(t, joined, "## [3.3.0.16] - 2026-04-20")
		// The previous version must still appear after the new release header.
		newReleaseIdx := strings.Index(joined, "## [3.3.0.17]")
		previousIdx := strings.Index(joined, "## [3.3.0.16]")
		assert.Less(t, newReleaseIdx, previousIdx, "new release header must appear above previous release")
	})

	t.Run("should rewrite changelog with next fork-dash version", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"## [Unreleased]",
			"",
			"### Changed",
			"",
			"- changed loading spinner color",
			"",
			"## [1.21.0-9] - 2026-01-12",
			"",
			"### Changed",
			"",
			"- changed link color",
		}

		// when
		nextVersion, newContent, err := commands.ProcessForkChangelog(lines, entities.VersioningForkDash)

		// then
		require.NoError(t, err)
		assert.Equal(t, "1.21.0-10", nextVersion)
		joined := strings.Join(newContent, "\n")
		assert.Contains(t, joined, "## [1.21.0-10] - ")
		assert.Contains(t, joined, "- changed loading spinner color")
	})

	t.Run("should seed initial version when no prior fork version exists", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"## [Unreleased]",
			"",
			"### Added",
			"",
			"- added first feature",
		}

		// when
		nextVersion, newContent, err := commands.ProcessForkChangelog(lines, entities.VersioningForkDot)

		// then
		require.NoError(t, err)
		assert.Equal(t, entities.InitialReleaseVersion+".1", nextVersion)
		joined := strings.Join(newContent, "\n")
		assert.Contains(t, joined, "## ["+nextVersion+"] - ")
	})

	t.Run("should leave the links that end the changelog as they are in a first release", func(t *testing.T) {
		t.Parallel()

		// given -- no version header follows [Unreleased] yet, so only the links end the section,
		// and the blank line after them is theirs, not the release's to trim
		lines := []string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"",
			"### Added",
			"",
			"- added first feature",
			"",
			"[Unreleased]: https://example.com/compare/HEAD...HEAD",
			"",
		}

		// when
		nextVersion, newContent, err := commands.ProcessForkChangelog(lines, entities.VersioningForkDot)

		// then
		require.NoError(t, err)
		assert.Equal(t, []string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"",
			"## [" + nextVersion + "] - " + time.Now().Format("2006-01-02"),
			"",
			"### Added",
			"",
			"- added first feature",
			"",
			"[Unreleased]: https://example.com/compare/HEAD...HEAD",
			"",
		}, newContent)
	})

	t.Run("should release the entries under the last of two [Unreleased] headers", func(t *testing.T) {
		t.Parallel()

		// given -- what a merge that kept both sides leaves behind
		lines := []string{
			"## [Unreleased]",
			"",
			"## [Unreleased]",
			"",
			"### Fixed",
			"",
			"- fixed sidebar selected item background",
			"",
			"## [3.3.0.16] - 2026-04-20",
		}

		// when
		nextVersion, newContent, err := commands.ProcessForkChangelog(lines, entities.VersioningForkDot)

		// then
		require.NoError(t, err)
		assert.Equal(t, "3.3.0.17", nextVersion)
		joined := strings.Join(newContent, "\n")
		releaseIdx := strings.Index(joined, "## [3.3.0.17] - ")
		entryIdx := strings.Index(joined, "- fixed sidebar selected item background")
		require.NotEqual(t, -1, releaseIdx)
		assert.Less(t, releaseIdx, entryIdx, "the entry must be under the new release")
	})

	t.Run("should fail when mode is not a fork mode", func(t *testing.T) {
		t.Parallel()

		// given / when
		_, _, err := commands.ProcessForkChangelog([]string{"## [Unreleased]"}, entities.VersioningSemver)

		// then
		require.Error(t, err)
	})
}

// TestProcessForkChangelogWithoutEntries covers changelogs with nothing to release. A rule and
// the line that closes a comment open with a dash, as an entry does.
func TestProcessForkChangelogWithoutEntries(t *testing.T) {
	t.Parallel()

	const links = "[Unreleased]: https://example.com/compare/HEAD...HEAD"
	testCases := []struct {
		name  string
		lines []string
	}{
		{
			name:  "should fail when unreleased section is empty before a first release",
			lines: []string{"# Changelog", "", "## [Unreleased]"},
		},
		{
			name:  "should fail when only the links that end the changelog follow the unreleased header",
			lines: []string{"# Changelog", "", "## [Unreleased]", "", links},
		},
		{
			name:  "should fail when unreleased section is empty above an earlier release",
			lines: []string{"## [Unreleased]", "", "## [3.3.0.16] - 2026-04-20", "", "- raised job timeout"},
		},
		{
			name: "should fail when unreleased section holds only headings",
			lines: []string{
				"## [Unreleased]", "", "### Added", "", "### Fixed", "", "## [3.3.0.16] - 2026-04-20",
			},
		},
		{
			name:  "should fail when unreleased section holds only a rule",
			lines: []string{"## [Unreleased]", "", "---", "", "## [3.3.0.16] - 2026-04-20"},
		},
		{
			name:  "should fail when unreleased section holds only a rule written with spaces",
			lines: []string{"## [Unreleased]", "", "- - -", "", "## [3.3.0.16] - 2026-04-20"},
		},
		{
			name: "should fail when unreleased section holds only a comment",
			lines: []string{
				"## [Unreleased]", "", "<!--", "add your entries here", "-->", "", "## [3.3.0.16] - 2026-04-20",
			},
		},
		{
			name:  "should fail when there is no unreleased header",
			lines: []string{"# Changelog", "", "## [3.3.0.16] - 2026-04-20", "", "- raised job timeout"},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			// given / when
			nextVersion, newContent, err := commands.ProcessForkChangelog(testCase.lines, entities.VersioningForkDot)

			// then
			require.ErrorIs(t, err, entities.ErrNoChangesFoundInUnreleased)
			assert.Empty(t, nextVersion)
			assert.Empty(t, newContent)
		})
	}
}

// TestProcessForkChangelogEntryForms covers the ways an entry can be written that a fork
// releases, so refusing a section without entries never refuses one of them.
func TestProcessForkChangelogEntryForms(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		entry string
	}{
		{name: "should release an entry that no section heading introduces", entry: "- raised job timeout"},
		{name: "should release an indented entry", entry: "  - raised job timeout"},
		{name: "should release an entry without a space after its dash", entry: "-raised job timeout"},
		{name: "should release an entry that opens with a flag", entry: "- --timeout accepts minutes"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			// given
			lines := []string{"## [Unreleased]", "", testCase.entry, "", "## [1.21.0-9] - 2026-01-12"}

			// when
			nextVersion, newContent, err := commands.ProcessForkChangelog(lines, entities.VersioningForkDash)

			// then
			require.NoError(t, err)
			assert.Equal(t, "1.21.0-10", nextVersion)
			assert.Contains(t, newContent, testCase.entry)
		})
	}
}
