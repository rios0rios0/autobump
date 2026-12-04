package entities_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rios0rios0/autobump/internal/domain/entities"
)

func TestSortChangelogEntries(t *testing.T) {
	t.Parallel()

	t.Run("should sort entries alphabetically within a single section", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"### Added",
			"",
			"- added feature Z",
			"- added feature A",
			"- added feature M",
			"",
		}

		// when
		result := entities.SortChangelogEntries(lines)

		// then
		assert.Equal(t, []string{
			"### Added",
			"",
			"- added feature A",
			"- added feature M",
			"- added feature Z",
			"",
		}, result)
	})

	t.Run("should return entries unchanged when already sorted", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"### Added",
			"",
			"- added alpha",
			"- added beta",
			"- added gamma",
			"",
		}

		// when
		result := entities.SortChangelogEntries(lines)

		// then
		assert.Equal(t, lines, result)
	})

	t.Run("should return a single entry unchanged", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"### Fixed",
			"",
			"- fixed a bug",
			"",
		}

		// when
		result := entities.SortChangelogEntries(lines)

		// then
		assert.Equal(t, lines, result)
	})

	t.Run("should handle sections with no entries", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"### Added",
			"",
			"### Changed",
			"",
			"- changed something",
			"",
		}

		// when
		result := entities.SortChangelogEntries(lines)

		// then
		assert.Equal(t, lines, result)
	})

	t.Run("should sort entries independently within each section", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"### Added",
			"",
			"- added zebra feature",
			"- added alpha feature",
			"",
			"### Changed",
			"",
			"- changed zulu behavior",
			"- changed bravo behavior",
			"",
			"### Fixed",
			"",
			"- fixed yankee bug",
			"- fixed charlie bug",
			"",
		}

		// when
		result := entities.SortChangelogEntries(lines)

		// then
		assert.Equal(t, []string{
			"### Added",
			"",
			"- added alpha feature",
			"- added zebra feature",
			"",
			"### Changed",
			"",
			"- changed bravo behavior",
			"- changed zulu behavior",
			"",
			"### Fixed",
			"",
			"- fixed charlie bug",
			"- fixed yankee bug",
			"",
		}, result)
	})

	t.Run("should sort entries with backticks and special characters correctly", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"### Added",
			"",
			"- added `foo()` method",
			"- added `bar()` method",
			"- added `baz()` method",
			"",
		}

		// when
		result := entities.SortChangelogEntries(lines)

		// then
		assert.Equal(t, []string{
			"### Added",
			"",
			"- added `bar()` method",
			"- added `baz()` method",
			"- added `foo()` method",
			"",
		}, result)
	})

	t.Run("should sort BREAKING CHANGE entries among other entries", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"### Changed",
			"",
			"- changed zulu config format",
			"- **BREAKING CHANGE:** removed legacy API endpoints",
			"- **BREAKING CHANGE:** altered authentication flow",
			"- changed alpha behavior",
			"",
		}

		// when
		result := entities.SortChangelogEntries(lines)

		// then
		assert.Equal(t, []string{
			"### Changed",
			"",
			"- **BREAKING CHANGE:** altered authentication flow",
			"- **BREAKING CHANGE:** removed legacy API endpoints",
			"- changed alpha behavior",
			"- changed zulu config format",
			"",
		}, result)
	})

	t.Run("should sort entries case-insensitively", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"### Added",
			"",
			"- Added Zulu feature",
			"- added alpha feature",
			"",
		}

		// when
		result := entities.SortChangelogEntries(lines)

		// then
		assert.Equal(t, []string{
			"### Added",
			"",
			"- added alpha feature",
			"- Added Zulu feature",
			"",
		}, result)
	})

	t.Run("should sort entries in all version sections", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"",
			"## [2.0.0] - 2026-03-25",
			"",
			"### Added",
			"",
			"- added zulu feature",
			"- added alpha feature",
			"",
			"## [1.0.0] - 2026-01-01",
			"",
			"### Fixed",
			"",
			"- fixed zulu bug",
			"- fixed alpha bug",
			"",
		}

		// when
		result := entities.SortChangelogEntries(lines)

		// then
		assert.Equal(t, []string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"",
			"## [2.0.0] - 2026-03-25",
			"",
			"### Added",
			"",
			"- added alpha feature",
			"- added zulu feature",
			"",
			"## [1.0.0] - 2026-01-01",
			"",
			"### Fixed",
			"",
			"- fixed alpha bug",
			"- fixed zulu bug",
			"",
		}, result)
	})

	t.Run("should preserve comparison links at end of file", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"### Added",
			"",
			"- added zulu",
			"- added alpha",
			"",
			"[Unreleased]: https://github.com/user/repo/compare/v1.0.0...HEAD",
			"[1.0.0]: https://github.com/user/repo/releases/tag/v1.0.0",
		}

		// when
		result := entities.SortChangelogEntries(lines)

		// then
		assert.Equal(t, []string{
			"### Added",
			"",
			"- added alpha",
			"- added zulu",
			"",
			"[Unreleased]: https://github.com/user/repo/compare/v1.0.0...HEAD",
			"[1.0.0]: https://github.com/user/repo/releases/tag/v1.0.0",
		}, result)
	})

	t.Run("should return empty slice for empty input", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{}

		// when
		result := entities.SortChangelogEntries(lines)

		// then
		assert.Empty(t, result)
	})
}

func TestProcessChangelog(t *testing.T) {
	t.Parallel()

	t.Run("should preserve all older versions when a changelog entry mentions [Unreleased]", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"",
			"### Added",
			"",
			"- added new dashboard widget",
			"",
			"## [3.2.0] - 2026-03-14",
			"",
			"### Added",
			"",
			"- added NVD database caching",
			"",
			"## [3.1.0] - 2026-03-12",
			"",
			"### Added",
			"",
			"- added changelog validation verifying entries are under the `[Unreleased]` section",
			"- added new container to support Golang version `1.26.0`",
			"",
			"### Changed",
			"",
			"- changed the delivery script for Go projects",
			"",
			"### Fixed",
			"",
			"- fixed changelog validation crashing when the changelog has no versioned sections (only `[Unreleased]`)",
			"",
			"## [3.0.0] - 2026-02-10",
			"",
			"### Changed",
			"",
			"- **BREAKING CHANGE:** removed legacy API endpoints",
			"",
			"## [2.0.0] - 2024-08-07",
			"",
			"### Added",
			"",
			"- added initial release",
		}

		// when
		version, content, err := entities.ProcessChangelog(lines)

		// then
		require.NoError(t, err)
		assert.Equal(t, "3.3.0", version.String())
		joined := strings.Join(content, "\n")
		assert.Contains(t, joined, "## [3.2.0]", "version 3.2.0 should be preserved")
		assert.Contains(t, joined, "## [3.1.0]", "version 3.1.0 should be preserved")
		assert.Contains(t, joined, "## [3.0.0]", "version 3.0.0 should be preserved")
		assert.Contains(t, joined, "## [2.0.0]", "version 2.0.0 should be preserved")
		assert.Contains(t, joined, "verifying entries are under the `[Unreleased]` section",
			"entry mentioning [Unreleased] should be preserved verbatim")
		assert.Contains(t, joined, "only `[Unreleased]`",
			"entry mentioning [Unreleased] in parentheses should be preserved")
	})

	t.Run("should preserve comparison links containing [Unreleased] at end of file", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"",
			"### Fixed",
			"",
			"- fixed a typo in the README",
			"",
			"## [1.2.0] - 2025-01-15",
			"",
			"### Added",
			"",
			"- added export functionality",
			"",
			"## [1.1.0] - 2025-01-01",
			"",
			"### Added",
			"",
			"- added import functionality",
			"",
			"[Unreleased]: https://github.com/user/repo/compare/v1.2.0...HEAD",
			"[1.2.0]: https://github.com/user/repo/compare/v1.1.0...v1.2.0",
			"[1.1.0]: https://github.com/user/repo/releases/tag/v1.1.0",
		}

		// when
		version, content, err := entities.ProcessChangelog(lines)

		// then
		require.NoError(t, err)
		assert.Equal(t, "1.2.1", version.String())
		joined := strings.Join(content, "\n")
		assert.Contains(t, joined, "## [1.2.0]", "version 1.2.0 should be preserved")
		assert.Contains(t, joined, "## [1.1.0]", "version 1.1.0 should be preserved")
		assert.Contains(t, joined,
			"[Unreleased]: https://github.com/user/repo/compare/v1.2.0...HEAD",
			"comparison link with [Unreleased] should be preserved")
		assert.Contains(t, joined,
			"[1.1.0]: https://github.com/user/repo/releases/tag/v1.1.0",
			"comparison link for oldest version should be preserved")
	})

	t.Run("should return sorted entries after processing new changelog", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"",
			"### Added",
			"",
			"- added zulu feature",
			"- added alpha feature",
			"- added mike feature",
			"",
		}

		// when
		version, content, err := entities.ProcessNewChangelog(lines)

		// then
		require.NoError(t, err)
		assert.Equal(t, "0.1.0", version.String())

		joined := strings.Join(content, "\n")
		addedAlphaIdx := strings.Index(joined, "- added alpha feature")
		addedMikeIdx := strings.Index(joined, "- added mike feature")
		addedZuluIdx := strings.Index(joined, "- added zulu feature")
		require.NotEqual(t, -1, addedAlphaIdx, "alpha entry should exist")
		require.NotEqual(t, -1, addedMikeIdx, "mike entry should exist")
		require.NotEqual(t, -1, addedZuluIdx, "zulu entry should exist")
		assert.Less(t, addedAlphaIdx, addedMikeIdx,
			"alpha should appear before mike (sorted)")
		assert.Less(t, addedMikeIdx, addedZuluIdx,
			"mike should appear before zulu (sorted)")
	})

	t.Run("should return sorted entries after processing changelog", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"",
			"### Added",
			"",
			"- added zulu feature",
			"- added alpha feature",
			"- added mike feature",
			"",
			"### Fixed",
			"",
			"- fixed zulu bug",
			"- fixed alpha bug",
			"",
			"## [1.0.0] - 2026-01-01",
			"",
			"### Added",
			"",
			"- added initial release",
			"",
		}

		// when
		version, content, err := entities.ProcessChangelog(lines)

		// then
		require.NoError(t, err)
		assert.Equal(t, "1.1.0", version.String())

		joined := strings.Join(content, "\n")
		addedAlphaIdx := strings.Index(joined, "- added alpha feature")
		addedMikeIdx := strings.Index(joined, "- added mike feature")
		addedZuluIdx := strings.Index(joined, "- added zulu feature")
		require.NotEqual(t, -1, addedAlphaIdx, "alpha entry should exist")
		require.NotEqual(t, -1, addedMikeIdx, "mike entry should exist")
		require.NotEqual(t, -1, addedZuluIdx, "zulu entry should exist")
		assert.Less(t, addedAlphaIdx, addedMikeIdx,
			"alpha should appear before mike (sorted)")
		assert.Less(t, addedMikeIdx, addedZuluIdx,
			"mike should appear before zulu (sorted)")

		fixedAlphaIdx := strings.Index(joined, "- fixed alpha bug")
		fixedZuluIdx := strings.Index(joined, "- fixed zulu bug")
		require.NotEqual(t, -1, fixedAlphaIdx, "fixed alpha entry should exist")
		require.NotEqual(t, -1, fixedZuluIdx, "fixed zulu entry should exist")
		assert.Less(t, fixedAlphaIdx, fixedZuluIdx,
			"fixed alpha should appear before fixed zulu (sorted)")
	})

	t.Run("should leave released sections exactly as they were", func(t *testing.T) {
		t.Parallel()

		// given released history written before the one-line rule -- out of order,
		// wrapped, nested and fenced -- all of which a sort or an unwrap would change
		released := []string{
			"## [1.0.0] - 2026-01-01",
			"",
			"### Added",
			"",
			"- added zulu support",
			"- added alpha support:",
			"  - GitHub",
			"  - GitLab",
			"- added the retry backoff,",
			"  capped at 30 seconds",
			"",
			"  ```yaml",
			"  retry: 3",
			"  ```",
		}
		lines := append([]string{
			"# Changelog", "",
			"## [Unreleased]", "",
			"### Fixed", "",
			"- fixed zulu",
			"- fixed alpha:",
			"  - in the GitHub provider",
			"",
		}, released...)

		// when
		version, content, err := entities.ProcessChangelog(lines)

		// then only the new release is joined and sorted
		require.NoError(t, err)
		assert.Equal(t, "1.0.1", version.String())
		assert.Contains(t, strings.Join(content, "\n"),
			"### Fixed\n\n- fixed alpha: in the GitHub provider\n- fixed zulu\n")
		assert.Equal(t, released, content[len(content)-len(released):])
	})

	t.Run("should keep the block of links out of the entries of a first release", func(t *testing.T) {
		t.Parallel()

		// given a changelog that has never been released, so gitforge reads everything
		// under [Unreleased] as that section, its links included
		lines := []string{
			"# Changelog", "",
			"## [Unreleased]", "",
			"### Added", "",
			"- added zulu support",
			"- added alpha support:",
			"  - GitHub",
			"",
			"[Unreleased]: https://github.com/user/repo/commits/main",
		}

		// when
		version, content, err := entities.ProcessChangelog(lines)

		// then the links follow the release, a blank line apart, and none became an entry
		require.NoError(t, err)
		assert.Equal(t, entities.InitialReleaseVersion, version.String())
		assert.Contains(t, strings.Join(content, "\n"),
			"### Added\n\n- added alpha support: GitHub\n- added zulu support\n\n"+
				"[Unreleased]: https://github.com/user/repo/commits/main")
		assert.Equal(t, "[Unreleased]: https://github.com/user/repo/commits/main", content[len(content)-1])
	})
}

func TestProcessChangelogAppliesTheRules(t *testing.T) {
	t.Parallel()

	// baseline is a released changelog whose [Unreleased] body each case replaces.
	baseline := func(body ...string) []string {
		lines := []string{"# Changelog", "", "## [Unreleased]", ""}
		lines = append(lines, body...)
		lines = append(lines,
			"", "## [1.2.0] - 2026-01-01", "", "### Added", "", "- added the first release")

		return lines
	}

	// The cases differ only in the [Unreleased] body and what has to come out of it, so they
	// are a table rather than four copies of the same body. An empty `version` is not
	// asserted; every `contains` must appear in the result and every `absent` must not.
	cases := []struct {
		name     string
		body     []string
		version  string
		contains []string
		absent   []string
	}{
		{
			// The release renderer buckets by the exact string "### Added", so entries under
			// a mis-written heading are dropped from the release without a word.
			name:     "should release the entries when the heading is written at the wrong depth",
			body:     []string{"#### added", "", "- added OAuth2 login"},
			version:  "1.3.0",
			contains: []string{"### Added\n\n- added OAuth2 login"},
		},
		{
			// A continuation line read as an entry of its own is counted as a change,
			// compared for duplication, and -- opening with a verb -- moved to a section of
			// its own, orphaned from the bullet it explains.
			name: "should join an entry onto one line when it spans several lines",
			body: []string{
				"### Fixed", "",
				"- fixed the retry backoff",
				"  removed the exponential cap while doing so",
			},
			contains: []string{
				"- fixed the retry backoff removed the exponential cap while doing so",
			},
			absent: []string{
				"### Removed",
				"- fixed the retry backoff\n  removed the exponential cap while doing so",
			},
		},
		{
			// The bump counter matches one spelling only.
			name:     "should release a major version when an entry spells the marker plainly",
			body:     []string{"### Changed", "", "- BREAKING CHANGE: dropped the v1 endpoint"},
			version:  "2.0.0",
			contains: []string{"- **BREAKING CHANGE:** dropped the v1 endpoint"},
		},
		{
			// AutoBump never writes a wrapped line itself, so a changelog wrapped by hand is
			// repaired rather than carried through to the release, and no trace of how the
			// join was done leaks into it either.
			name:     "should never write a wrapped line to the release",
			body:     []string{"### Fixed", "", "- fixed the retry backoff", "  and its logging"},
			contains: []string{"- fixed the retry backoff and its logging"},
			absent:   []string{"\x00", "backoff\n  and"},
		},
		{
			// gitforge reads every line as an entry: a nested item opening with a verb used
			// to be published under that verb's section, away from its parent, and the
			// "added" one turned a patch release into a minor one.
			name: "should release a nested list inside its parent's entry and version",
			body: []string{
				"### Changed", "",
				"- changed the deploy flow:",
				"  - removed the manual approval step",
				"  - added a dry run on every pull request",
			},
			version: "1.2.1",
			contains: []string{
				"### Changed\n\n- changed the deploy flow: removed the manual approval step; " +
					"added a dry run on every pull request",
			},
			absent: []string{"### Removed", "\n "},
		},
		{
			// The paragraph used to lose its blank line to the [Unreleased] normaliser, and
			// the unwrap after the release then joined it onto the last sub-list item.
			name: "should keep a paragraph under a nested list with its own entry",
			body: []string{
				"### Added", "",
				"- added the deploy pipeline:",
				"  - a dry run on every approved pull request;",
				"  - a deploy on every merge.",
				"",
				"  Every job runs on a hosted agent.",
				"- added the smoke test",
			},
			contains: []string{
				"- added the deploy pipeline: a dry run on every approved pull request; " +
					"a deploy on every merge. Every job runs on a hosted agent.\n" +
					"- added the smoke test",
			},
			absent: []string{"\n "},
		},
		{
			// Bare fences are identical lines, and gitforge keeps only the first of each,
			// which used to leave one block unclosed and swallow the rest of the section.
			name: "should keep both code blocks when two entries carry identical fences",
			body: []string{
				"### Added", "",
				"- added the `deploy` target:", "  ```", "  make deploy", "  ```",
				"- added the `check` target:", "  ```", "  make check", "  ```",
			},
			contains: []string{
				"- added the `check` target: `make check`\n- added the `deploy` target: `make deploy`",
			},
			absent: []string{"```"},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			// given
			lines := baseline(testCase.body...)

			// when
			version, content, err := entities.ProcessChangelog(lines)

			// then
			require.NoError(t, err)
			joined := strings.Join(content, "\n")
			if testCase.version != "" {
				assert.Equal(t, testCase.version, version.String())
			}
			for _, expected := range testCase.contains {
				assert.Contains(t, joined, expected)
			}
			for _, unexpected := range testCase.absent {
				assert.NotContains(t, joined, unexpected)
			}
		})
	}
}

func TestFindLatestVersion(t *testing.T) {
	t.Parallel()

	t.Run("should return latest version when changelog has multiple versions", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"",
			"## [2.5.0] - 2026-03-20",
			"",
			"### Added",
			"",
			"- added feature X",
			"",
			"## [2.4.0] - 2026-03-10",
			"",
			"### Fixed",
			"",
			"- fixed bug Y",
			"",
		}

		// when
		version, err := entities.FindLatestVersion(lines)

		// then
		require.NoError(t, err)
		assert.Equal(t, "2.5.0", version.String())
	})

	t.Run("should return error when changelog has no versions", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"",
			"### Added",
			"",
			"- added something",
			"",
		}

		// when
		version, err := entities.FindLatestVersion(lines)

		// then
		require.Error(t, err)
		assert.Nil(t, version)
	})

	t.Run("should return single version when changelog has only one release", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"",
			"## [1.0.0] - 2026-01-01",
			"",
			"### Added",
			"",
			"- added initial release",
			"",
		}

		// when
		version, err := entities.FindLatestVersion(lines)

		// then
		require.NoError(t, err)
		assert.Equal(t, "1.0.0", version.String())
	})
}

func TestIsChangelogUnreleasedEmpty(t *testing.T) {
	t.Parallel()

	t.Run("should return true when unreleased section is empty", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"",
			"## [1.0.0] - 2026-01-01",
			"",
			"### Added",
			"",
			"- added initial release",
		}

		// when
		empty, err := entities.IsChangelogUnreleasedEmpty(lines)

		// then
		require.NoError(t, err)
		assert.True(t, empty)
	})

	t.Run("should return true when only a block of links follows the empty section", func(t *testing.T) {
		t.Parallel()

		// given a changelog never released, so no version header sets the links apart from
		// [Unreleased]; a check that counted them as entries would release an empty version
		lines := []string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"",
			"[Unreleased]: https://github.com/user/repo/commits/main",
		}

		// when
		empty, err := entities.IsChangelogUnreleasedEmpty(lines)

		// then
		require.NoError(t, err)
		assert.True(t, empty)
	})

	t.Run("should return false when unreleased section has entries", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"",
			"### Added",
			"",
			"- added new feature",
			"",
			"## [1.0.0] - 2026-01-01",
			"",
			"### Added",
			"",
			"- added initial release",
		}

		// when
		empty, err := entities.IsChangelogUnreleasedEmpty(lines)

		// then
		require.NoError(t, err)
		assert.False(t, empty)
	})
}
