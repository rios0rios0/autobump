package entities_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/rios0rios0/autobump/internal/domain/entities"
)

// unreleasedOf returns the [Unreleased] body of a normalised changelog, which is what every
// rule below is asserted on. The released sections are asserted separately, once.
func unreleasedOf(t *testing.T, lines []string) []string {
	t.Helper()

	body := make([]string, 0, len(lines))
	inside := false
	for _, line := range lines {
		name, isHeader := entities.MatchChangelogVersionHeader(line)
		if isHeader {
			inside = name == entities.UnreleasedHeaderName
			continue
		}
		if inside {
			body = append(body, line)
		}
	}

	return body
}

// changelogWith wraps an [Unreleased] body in a released changelog.
func changelogWith(body ...string) []string {
	lines := []string{"# Changelog", "", "## [Unreleased]", ""}
	lines = append(lines, body...)
	lines = append(lines,
		"", "## [1.2.0] - 2026-01-01", "", "### Added", "", "- added the first release")

	return lines
}

func TestNormalizeUnreleasedSection(t *testing.T) {
	t.Parallel()

	// The rules differ only in the [Unreleased] body they are given and the one they have to
	// produce, so they are a table rather than a dozen copies of the same body.
	rewriteCases := []struct {
		name     string
		body     []string
		expected []string
	}{
		{
			// The release renderer buckets by the exact string "### Added", so a heading
			// written at the wrong depth or casing takes every entry under it out of the
			// release.
			name:     "should repair the heading when it is written at the wrong depth or casing",
			body:     []string{"#### added", "", "- added OAuth2 login"},
			expected: []string{"### Added", "", "- added OAuth2 login"},
		},
		{
			// What a changelog looks like once fragments are spliced next to hand-written
			// entries that use the same headings.
			name: "should merge the headings when the same section is opened twice",
			body: []string{
				"### Added", "", "- added OAuth2 login", "",
				"### Added", "", "- added SSO support",
			},
			expected: []string{"### Added", "", "- added OAuth2 login", "- added SSO support"},
		},
		{
			name:     "should drop the repeat when two entries are identical",
			body:     []string{"### Added", "", "- added OAuth2 login", "- added OAuth2 login"},
			expected: []string{"### Added", "", "- added OAuth2 login"},
		},
		{
			name: "should keep the fuller entry when two entries nearly overlap",
			body: []string{
				"### Added", "",
				"- added support for the new provider",
				"- added support for the new provider adapter",
			},
			expected: []string{"### Added", "", "- added support for the new provider adapter"},
		},
		{
			// Every word of the second entry appears in the first, but they name different
			// libraries; merging them would take `beta` out of the release notes.
			name: "should keep two dependency entries that name different libraries",
			body: []string{
				"### Changed", "",
				"- changed the Go modules `alpha` from `v1.0.0` to `v1.1.0` and `beta` from `v2.0.0` to `v2.1.0`",
				"- changed the Go modules `alpha` from `v1.1.0` to `v1.2.0`",
			},
			expected: []string{
				"### Changed", "",
				"- changed the Go modules `alpha` from `v1.0.0` to `v1.1.0` and `beta` from `v2.0.0` to `v2.1.0`",
				"- changed the Go modules `alpha` from `v1.1.0` to `v1.2.0`",
			},
		},
		{
			name: "should file the entry under the section its verb names",
			body: []string{
				"### Changed", "", "- removed the deprecated helper", "- changed the retry backoff",
			},
			expected: []string{
				"### Changed", "", "- changed the retry backoff",
				"",
				"### Removed", "", "- removed the deprecated helper",
			},
		},
		{
			name: "should order the sections and the entries inside them",
			body: []string{
				"### Security", "", "- rotated the signing key", "",
				"### Added", "", "- added SSO support", "- added OAuth2 login",
			},
			expected: []string{
				"### Added", "", "- added OAuth2 login", "- added SSO support",
				"",
				"### Security", "", "- rotated the signing key",
			},
		},
		{
			// A continuation line that opens with a verb; judged on its own it would be
			// filed under "### Removed", orphaned from the bullet it explains. Joined, it
			// moves with the entry as part of its one line.
			name: "should move an entry as a whole when it spans several lines",
			body: []string{
				"### Fixed", "",
				"- fixed the retry backoff",
				"  removed the exponential cap while doing so",
				"- added a nothing entry that sorts first",
			},
			expected: []string{
				"### Added", "", "- added a nothing entry that sorts first",
				"",
				"### Fixed", "",
				"- fixed the retry backoff removed the exponential cap while doing so",
			},
		},
		{
			// gitforge files and counts every line on its own, so a nested item opening
			// with a verb was published under that verb's section, and raised the version
			// for it: "added" under "### Changed" made a patch release a minor one.
			name: "should judge a nested item with its parent rather than on its own",
			body: []string{
				"### Changed", "",
				"- changed the provider registry:",
				"  - added a GitLab client",
			},
			expected: []string{"### Changed", "", "- changed the provider registry: added a GitLab client"},
		},
		{
			name: "should join an entry's nested list, paragraph and code block onto its line",
			body: []string{
				"### Added", "",
				"- added multi-provider support:",
				"  - GitHub",
				"  - GitLab",
				"",
				"  Each provider needs a token",
				"",
				"  ```yaml",
				"  refresh: true",
				"  ```",
			},
			expected: []string{
				"### Added", "",
				"- added multi-provider support: GitHub; GitLab. Each provider needs a token; `refresh: true`",
			},
		},
		{
			// CommonMark ends the list at a paragraph or a code block left at column 0, but in
			// a changelog section it can only belong to the entry above it. Filed under the
			// bullet without its blank line, it came out as a second line of the entry, which
			// only the next read would join, and fork versioning releases the first read.
			name: "should fold what a writer left at column 0 under an entry onto its line",
			body: []string{
				"### Fixed", "",
				"- fixed the retry backoff",
				"",
				"The cap is now 30 seconds.",
				"",
				"```yaml",
				"retry: 3",
				"```",
				"",
				"- fixed the token refresh",
			},
			expected: []string{
				"### Fixed", "",
				"- fixed the retry backoff. The cap is now 30 seconds. `retry: 3`",
				"- fixed the token refresh",
			},
		},
		{
			// Both spell the same change, so canonicalising them collapses the pair.
			name: "should write one canonical marker when entries spell it differently",
			body: []string{
				"### Changed", "",
				"- BREAKING CHANGE: dropped the v1 endpoint",
				"- **BREAKING CHANGE:** BREAKING CHANGE: dropped the v1 endpoint",
			},
			expected: []string{"### Changed", "", "- **BREAKING CHANGE:** dropped the v1 endpoint"},
		},
		{
			// Rewriting a section must not silently drop what is not a bullet.
			name: "should keep the prose a writer put under a heading",
			body: []string{
				"### Added", "",
				"Everything below needs the new runtime.", "",
				"- added OAuth2 login",
			},
			expected: []string{
				"### Added", "",
				"Everything below needs the new runtime.", "",
				"- added OAuth2 login",
			},
		},
		{
			name: "should keep the lines a writer put above the first heading",
			body: []string{
				"This release needs a manual migration step.", "",
				"### Added", "", "- added OAuth2 login",
			},
			expected: []string{
				"This release needs a manual migration step.",
				"",
				"### Added", "", "- added OAuth2 login",
			},
		},
	}

	for _, testCase := range rewriteCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			// given
			lines := changelogWith(testCase.body...)

			// when
			normalized := entities.NormalizeUnreleasedSection(lines)

			// then the body is bracketed by the blank lines that separate it from the headers
			expected := append([]string{""}, testCase.expected...)
			assert.Equal(t, append(expected, ""), unreleasedOf(t, normalized))
		})
	}

	// A section the rules find nothing to act on is preserved rather than rewritten into
	// something else, so these cases assert on the whole document instead.
	untouchedCases := []struct {
		name  string
		lines []string
	}{
		{
			name:  "should leave the document alone when it has no unreleased section",
			lines: []string{"# Changelog", "", "## [1.2.0] - 2026-01-01", "", "- added the first release"},
		},
		{
			name:  "should leave the section alone when it holds nothing the rules recognise",
			lines: changelogWith("see the release notes instead"),
		},
		{
			// The state a chlog repository is permanently in.
			name: "should leave the section alone when it is empty",
			lines: []string{
				"# Changelog", "", "## [Unreleased]", "", "## [1.2.0] - 2026-01-01", "",
				"### Added", "", "- added the first release",
			},
		},
	}

	for _, testCase := range untouchedCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			// given / when
			normalized := entities.NormalizeUnreleasedSection(testCase.lines)

			// then
			assert.Equal(t, testCase.lines, normalized)
		})
	}

	t.Run("should leave the released sections untouched", func(t *testing.T) {
		t.Parallel()

		// given released history written before the one-line rule -- out of order,
		// wrapped, nested and fenced -- all of which the rules would otherwise change
		released := []string{
			"## [1.2.0] - 2026-01-01", "",
			"### Added", "",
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
		lines := append(
			[]string{"# Changelog", "", "## [Unreleased]", "", "#### added", "", "- added OAuth2 login", ""},
			released...)

		// when
		normalized := entities.NormalizeUnreleasedSection(lines)

		// then
		assert.Equal(t, []string{"# Changelog", "", "## [Unreleased]"}, normalized[:3])
		assert.Equal(t, released, normalized[len(normalized)-len(released):])
	})

	t.Run("should not end the section at a version header inside an entry's code block", func(t *testing.T) {
		t.Parallel()

		// given an entry documenting the header format, the way a changelog tool's own
		// changelog might
		lines := changelogWith(
			"### Added", "",
			"- added the release template:", "",
			"  ```markdown",
			"  ## [9.9.9] - 2026-01-01",
			"  ```")

		// when
		normalized := entities.NormalizeUnreleasedSection(lines)

		// then
		assert.Equal(t,
			[]string{"", "### Added", "", "- added the release template: `## [9.9.9] - 2026-01-01`", ""},
			unreleasedOf(t, normalized))
		assert.Equal(t, []string{
			"## [1.2.0] - 2026-01-01", "", "### Added", "", "- added the first release",
		}, normalized[len(normalized)-5:])
	})

	t.Run("should keep the block of links that ends the document out of the section", func(t *testing.T) {
		t.Parallel()

		// given a changelog that has never been released, so no version header sets its
		// links apart from [Unreleased]
		lines := []string{
			"# Changelog", "",
			"## [Unreleased]", "",
			"### Added", "",
			"- added multi-provider support:",
			"  - GitHub",
			"",
			"[Unreleased]: https://github.com/user/repo/commits/main",
		}

		// when
		normalized := entities.NormalizeUnreleasedSection(lines)

		// then
		assert.Equal(t, []string{
			"# Changelog", "",
			"## [Unreleased]", "",
			"### Added", "",
			"- added multi-provider support: GitHub",
			"",
			"[Unreleased]: https://github.com/user/repo/commits/main",
		}, normalized)
	})

	t.Run("should join the entries of a section the other rules leave alone", func(t *testing.T) {
		t.Parallel()

		// given entries under no section heading, which the rules do not rewrite
		lines := changelogWith("- added multi-provider support:", "  - GitHub")

		// when
		normalized := entities.NormalizeUnreleasedSection(lines)

		// then
		assert.Equal(t, changelogWith("- added multi-provider support: GitHub"), normalized)
	})

	t.Run("should change nothing when the section is normalised twice", func(t *testing.T) {
		t.Parallel()

		// given the changelog is read several times per run, and fork versioning releases
		// what the first read returns
		lines := changelogWith(
			"#### added", "", "- added OAuth2 login:", "  - GitHub", "",
			"The tokens are read once per run", "",
			"### Changed", "", "- removed the deprecated helper", "",
			"```go", "helper()", "```")

		// when
		once := entities.NormalizeUnreleasedSection(lines)
		twice := entities.NormalizeUnreleasedSection(once)

		// then the first read already holds one line per entry
		assert.Equal(t, once, twice)
		for _, line := range unreleasedOf(t, once) {
			assert.True(t, line == "" || strings.HasPrefix(line, "### ") || strings.HasPrefix(line, "- "),
				"%q is neither a heading nor an entry", line)
		}
	})
}

func TestUnreleasedBounds(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		lines  []string
		header int
		end    int
	}{
		{
			name: "should end the section at the version header that follows it",
			lines: []string{
				"# Changelog", "", "## [Unreleased]", "", "- added X", "",
				"## [1.0.0] - 2026-01-01", "", "- added Y",
			},
			header: 2,
			end:    6,
		},
		{
			// The release reads the entry as one line, with the header inside it as code.
			name: "should not end the section at a version header inside an entry's code block",
			lines: []string{
				"## [Unreleased]", "",
				"- added the release template:", "",
				"  ```markdown", "  ## [9.9.9] - 2026-01-01", "  ```", "",
				"## [1.0.0] - 2026-01-01",
			},
			header: 0,
			end:    8,
		},
		{
			// gitforge takes such a header as the end of the section wherever it sits, so it
			// must not be folded into the entry above it as a paragraph.
			name: "should end the section at an indented version header that no code block holds",
			lines: []string{
				"## [Unreleased]", "", "- added X", "", "  ## [1.0.0] - 2026-01-01", "", "- added Y",
			},
			header: 0,
			end:    4,
		},
		{
			name: "should end the section at the block of links when no version follows it",
			lines: []string{
				"## [Unreleased]", "", "- added X", "",
				"[Unreleased]: https://github.com/user/repo/commits/main",
			},
			header: 0,
			end:    4,
		},
		{
			name:   "should report no section when the document has none",
			lines:  []string{"# Changelog", "", "## [1.0.0] - 2026-01-01"},
			header: -1,
			end:    3,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			// given / when
			header, end := entities.UnreleasedBounds(testCase.lines)

			// then
			assert.Equal(t, testCase.header, header)
			assert.Equal(t, testCase.end, end)
		})
	}
}

func TestChangelogFooterStart(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		lines    []string
		expected int
	}{
		{
			name: "should find the block of links that ends the document",
			lines: []string{
				"## [1.0.0] - 2026-01-01", "", "- added X", "",
				"[1.0.0]: https://github.com/user/repo/releases/tag/v1.0.0", "",
			},
			expected: 4,
		},
		{
			name: "should take the blank lines between the links into the block",
			lines: []string{
				"- added X", "",
				"[Unreleased]: https://github.com/user/repo/compare/v1.0.0...HEAD", "",
				"[1.0.0]: https://github.com/user/repo/releases/tag/v1.0.0",
			},
			expected: 2,
		},
		{
			// CommonMark reads a definition written straight under an entry as more of that
			// entry, so only the links past the last blank line make up the block.
			name: "should leave a link written straight under an entry with the entry",
			lines: []string{
				"- added X",
				"[x]: https://github.com/user/repo/issues/1", "",
				"[1.0.0]: https://github.com/user/repo/releases/tag/v1.0.0",
			},
			expected: 3,
		},
		{
			name: "should report no block when text follows the links",
			lines: []string{
				"- added X", "",
				"[1.0.0]: https://github.com/user/repo/releases/tag/v1.0.0", "",
				"Thanks to everyone who contributed.",
			},
			expected: 5,
		},
		{
			name:     "should report no block when the document ends in an entry",
			lines:    []string{"## [Unreleased]", "", "- added X", ""},
			expected: 4,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			// given / when
			start := entities.ChangelogFooterStart(testCase.lines)

			// then
			assert.Equal(t, testCase.expected, start)
		})
	}
}

func TestUnwrapChangelogEntries(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		lines    []string
		expected []string
	}{
		{
			name: "should join a two-line entry onto one line",
			lines: []string{
				"### Fixed", "",
				"- fixed the retry backoff",
				"  removed the exponential cap while doing so",
			},
			expected: []string{
				"### Fixed", "",
				"- fixed the retry backoff removed the exponential cap while doing so",
			},
		},
		{
			name: "should join every continuation line when an entry spans more than two lines",
			lines: []string{
				"### Added", "",
				"- added detection for projects using chlog,",
				"  which keeps pending changes as one YAML file per change under",
				"  `.changes/unreleased/` instead of in `CHANGELOG.md`",
			},
			expected: []string{
				"### Added", "",
				"- added detection for projects using chlog, which keeps pending changes as " +
					"one YAML file per change under `.changes/unreleased/` instead of in `CHANGELOG.md`",
			},
		},
		{
			name:  "should leave an already single-line entry unchanged",
			lines: []string{"### Added", "", "- added OAuth2 login"},
			expected: []string{
				"### Added", "", "- added OAuth2 login",
			},
		},
		{
			// The release reads both as the changelog's structure wherever they sit, so an
			// entry never takes one in as text, however it is indented.
			name: "should close the entry at a section heading or version header at any indentation",
			lines: []string{
				"### Fixed", "",
				"- fixed the retry backoff",
				"  ### Added",
				"- added OAuth2 login",
				"",
				"  ## [1.2.0] - 2026-01-01",
			},
			expected: []string{
				"### Fixed", "",
				"- fixed the retry backoff",
				"  ### Added",
				"- added OAuth2 login",
				"",
				"  ## [1.2.0] - 2026-01-01",
			},
		},
		{
			// A wrapped entry immediately followed by the next section must not swallow that
			// section's own heading.
			name: "should stop joining at the next heading",
			lines: []string{
				"### Fixed", "",
				"- fixed the retry backoff",
				"  and its logging",
				"### Added", "",
				"- added OAuth2 login",
			},
			expected: []string{
				"### Fixed", "",
				"- fixed the retry backoff and its logging",
				"### Added", "",
				"- added OAuth2 login",
			},
		},
		{
			// A blank line closes the entry rather than being folded into it: a
			// reference-style link block at the end of the file is blank-separated from the
			// last release section, and reading it as one more continuation line would
			// splice it into the entry above and break the link definition.
			name: "should not join a comparison link separated from the last entry by a blank line",
			lines: []string{
				"### Added", "",
				"- added zulu",
				"",
				"[Unreleased]: https://github.com/user/repo/compare/v1.0.0...HEAD",
			},
			expected: []string{
				"### Added", "",
				"- added zulu",
				"",
				"[Unreleased]: https://github.com/user/repo/compare/v1.0.0...HEAD",
			},
		},
		{
			// A sub-list cannot survive a release: gitforge reads each of its lines as an
			// entry and the sort tears it from its parent. Items that carry no punctuation
			// of their own are kept apart with "; ".
			name: "should join a nested list into its parent",
			lines: []string{
				"### Added", "",
				"- added multi-provider support:",
				"  - GitHub",
				"  - GitLab",
				"  - Azure DevOps",
			},
			expected: []string{
				"### Added", "",
				"- added multi-provider support: GitHub; GitLab; Azure DevOps",
			},
		},
		{
			// A nested item's own wrapped line joins too, and the next unindented bullet
			// still opens an entry of its own rather than being folded into the parent.
			name: "should join a wrapped nested item and stop at the next entry",
			lines: []string{
				"### Added", "",
				"- added multi-provider support:",
				"  - GitHub, which needs a token",
				"    carrying the repo scope",
				"- added a second entry",
			},
			expected: []string{
				"### Added", "",
				"- added multi-provider support: GitHub, which needs a token carrying the repo scope",
				"- added a second entry",
			},
		},
		{
			// An ordered item keeps its number, which still says something mid-sentence.
			name: "should keep the number of an ordered nested item when joining it",
			lines: []string{
				"### Added", "",
				"- added a migration guide:",
				"  1. stop the service",
				"  2. run the migration",
			},
			expected: []string{
				"### Added", "",
				"- added a migration guide: 1. stop the service; 2. run the migration",
			},
		},
		{
			// Indented past a blank line, a paragraph is still inside the list item, so it
			// joins the entry itself and not the last item of the sub-list above it.
			name: "should join an indented paragraph after a blank line onto its own entry",
			lines: []string{
				"### Added", "",
				"- added the deploy pipeline:",
				"  - a dry run on every approved pull request;",
				"  - a deploy on every merge.",
				"",
				"  Every job runs on a hosted agent.",
				"- added a second entry",
			},
			expected: []string{
				"### Added", "",
				"- added the deploy pipeline: a dry run on every approved pull request; " +
					"a deploy on every merge. Every job runs on a hosted agent.",
				"- added a second entry",
			},
		},
		{
			name: "should close the entry with a period before a paragraph when it has no punctuation",
			lines: []string{
				"### Changed", "",
				"- changed the cache to a shared volume",
				"",
				"  The old one is removed on the next run.",
			},
			expected: []string{
				"### Changed", "",
				"- changed the cache to a shared volume. The old one is removed on the next run.",
			},
		},
		{
			// A blank line before an unindented line ends the entry, and is kept.
			name: "should keep the blank line between two entries",
			lines: []string{
				"### Added", "",
				"- added alpha",
				"",
				"- added beta",
				"",
				"### Fixed",
			},
			expected: []string{
				"### Added", "",
				"- added alpha",
				"",
				"- added beta",
				"",
				"### Fixed",
			},
		},
		{
			name: "should count a tab as indentation up to the next tab stop",
			lines: []string{
				"### Added", "",
				"- added multi-provider support:",
				"\t- GitHub",
			},
			expected: []string{
				"### Added", "",
				"- added multi-provider support: GitHub",
			},
		},
		{
			// A changelog that indents its bullets still has one entry per bullet: a sibling
			// is indented no further than the entry's own marker.
			name: "should open an entry at an indented bullet as deep as the one before it",
			lines: []string{
				"### Added", "",
				"  - added alpha,",
				"    which wraps",
				"  - added beta",
			},
			expected: []string{
				"### Added", "",
				"  - added alpha, which wraps",
				"  - added beta",
			},
		},
		{
			// A version opening a wrapped line is not an ordered list item: the marker only
			// matches when whitespace follows it, and "1.26" has none after its first dot.
			name: "should join a wrapped line that opens with a version",
			lines: []string{
				"### Changed", "",
				"- changed the toolchain to Go",
				"  1.26 for the new vet checks",
			},
			expected: []string{
				"### Changed", "",
				"- changed the toolchain to Go 1.26 for the new vet checks",
			},
		},
		{
			// gitforge deduplicates identical lines, so two blocks under one section lose
			// their fences and leave a block that never closes. As inline code, the "#" of a
			// comment inside it is code, not a heading.
			name: "should join a fenced code block under an entry as inline code",
			lines: []string{
				"### Added", "",
				"- added the `refresh` key:",
				"  ```yaml",
				"  # enable it per project",
				"",
				"  refresh: true",
				"  ```",
				"- added a second entry",
			},
			expected: []string{
				"### Added", "",
				"- added the `refresh` key: `# enable it per project`; `refresh: true`",
				"- added a second entry",
			},
		},
		{
			// The block under alpha ends with alpha's own item, where CommonMark ends it, so
			// it never pairs with gamma's fence and takes a heading into alpha's line. It is
			// copied as it stands, as a block that never closes always was.
			name: "should not pair a fence left open under one entry with a fence under a later one",
			lines: []string{
				"### Fixed", "",
				"- fixed alpha:", "  ```", "  make alpha",
				"- fixed beta", "",
				"## [1.0.0] - 2026-01-01", "",
				"### Added", "",
				"- added gamma:", "  ```", "  make gamma", "  ```",
			},
			expected: []string{
				"### Fixed", "",
				"- fixed alpha:", "  ```", "  make alpha",
				"- fixed beta", "",
				"## [1.0.0] - 2026-01-01", "",
				"### Added", "",
				"- added gamma:", "  ```", "  make gamma", "  ```",
			},
		},
		{
			name: "should drop an empty fenced code block without leaving a separator behind",
			lines: []string{
				"### Added", "",
				"- added the deploy target",
				"  ```", "", "  ```",
				"  for every environment",
			},
			expected: []string{
				"### Added", "",
				"- added the deploy target for every environment",
			},
		},
		{
			name: "should widen the code span when the code carries a backtick of its own",
			lines: []string{
				"### Added", "",
				"- added the date to the banner",
				"  ~~~~",
				"  echo `date`",
				"  ~~~~",
			},
			expected: []string{
				"### Added", "",
				"- added the date to the banner; `` echo `date` ``",
			},
		},
		{
			// Neither block is inside the entry: one sits left of the content column, and
			// the other never closes, so nothing says where it would end.
			name: "should copy a fenced block verbatim when it is at column 0 or never closes",
			lines: []string{
				"### Added", "",
				"- added alpha:",
				"```",
				"- not an entry",
				"```",
				"- added beta:",
				"  ```",
				"  make beta",
				"- added gamma",
			},
			expected: []string{
				"### Added", "",
				"- added alpha:",
				"```",
				"- not an entry",
				"```",
				"- added beta:",
				"  ```",
				"  make beta",
				"- added gamma",
			},
		},
		{
			// Only a "#" at column 0 is a heading. An indented one is an issue reference
			// inside the entry, and closing the entry on it left the wrap this removes.
			name: "should treat an indented issue reference as a continuation",
			lines: []string{
				"### Fixed", "",
				"- fixed the retry backoff",
				"  #123 tracked the exponential cap",
			},
			expected: []string{
				"### Fixed", "",
				"- fixed the retry backoff #123 tracked the exponential cap",
			},
		},
		{
			name:     "should leave a document with no entries unchanged",
			lines:    []string{"# Changelog", "", "## [Unreleased]", ""},
			expected: []string{"# Changelog", "", "## [Unreleased]", ""},
		},
		{
			name:     "should return an empty slice for empty input",
			lines:    []string{},
			expected: []string{},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			// given / when
			unwrapped := entities.UnwrapChangelogEntries(testCase.lines)

			// then
			assert.Equal(t, testCase.expected, unwrapped)
		})
	}

	t.Run("should change nothing when the document is unwrapped twice", func(t *testing.T) {
		t.Parallel()

		// given the changelog is read several times per run
		lines := []string{
			"### Fixed", "",
			"- fixed the retry backoff",
			"  removed the exponential cap while doing so",
			"- fixed the provider list:",
			"  - GitHub",
			"  ```yaml",
			"  refresh: true",
			"  ```",
			"",
			"  The list is read once per run",
			"",
			"## [1.0.0] - 2026-01-01",
			"",
			"[1.0.0]: https://github.com/user/repo/releases/tag/1.0.0",
		}

		// when
		once := entities.UnwrapChangelogEntries(lines)
		twice := entities.UnwrapChangelogEntries(once)

		// then
		assert.Equal(t, once, twice)
	})
}

func TestMatchChangelogVersionHeader(t *testing.T) {
	t.Parallel()

	t.Run("should return the name when the line is a version header", func(t *testing.T) {
		t.Parallel()

		// given / when
		name, isHeader := entities.MatchChangelogVersionHeader("## [1.2.0] - 2026-01-01")

		// then
		assert.True(t, isHeader)
		assert.Equal(t, "1.2.0", name)
	})

	t.Run("should return the unreleased name when the line opens the pending section", func(t *testing.T) {
		t.Parallel()

		// given / when
		name, isHeader := entities.MatchChangelogVersionHeader("## [Unreleased]")

		// then
		assert.True(t, isHeader)
		assert.Equal(t, entities.UnreleasedHeaderName, name)
	})

	t.Run("should report no match when the line is a section heading", func(t *testing.T) {
		t.Parallel()

		// given / when
		name, isHeader := entities.MatchChangelogVersionHeader("### Added")

		// then
		assert.False(t, isHeader)
		assert.Empty(t, name)
	})
}
