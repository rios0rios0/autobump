package entities

import (
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"
	changelogEntities "github.com/rios0rios0/gitforge/v4/pkg/changelog/domain/entities"
)

// DefaultChangelogURL is the URL of the default CHANGELOG template.
const DefaultChangelogURL = "https://raw.githubusercontent.com/rios0rios0/" +
	"autobump/main/configs/CHANGELOG.template.md"

// Re-export gitforge errors and constants for backward compatibility.
var (
	ErrNoVersionFoundInChangelog  = changelogEntities.ErrNoVersionFoundInChangelog
	ErrNoChangesFoundInUnreleased = changelogEntities.ErrNoChangesFoundInUnreleased
)

// InitialReleaseVersion is re-exported from gitforge.
const InitialReleaseVersion = changelogEntities.InitialReleaseVersion

// IsChangelogUnreleasedEmpty delegates to gitforge's Changelog.IsUnreleasedEmpty.
func IsChangelogUnreleasedEmpty(lines []string) (bool, error) {
	return changelogEntities.NewChangelog(lines).IsUnreleasedEmpty()
}

// FindLatestVersion delegates to gitforge's Changelog.FindLatestVersion.
func FindLatestVersion(lines []string) (*semver.Version, error) {
	return changelogEntities.NewChangelog(lines).FindLatestVersion()
}

// ProcessChangelog delegates to gitforge's Changelog.Process and sorts the new release's
// entries alphabetically. See releaseChangelog.
func ProcessChangelog(lines []string) (*semver.Version, []string, error) {
	return releaseChangelog(lines, (*changelogEntities.Changelog).Process)
}

// ProcessNewChangelog delegates to gitforge's Changelog.ProcessNew and sorts the new
// release's entries alphabetically. See releaseChangelog.
func ProcessNewChangelog(lines []string) (*semver.Version, []string, error) {
	return releaseChangelog(lines, (*changelogEntities.Changelog).ProcessNew)
}

// releaseChangelog runs one of gitforge's release pipelines and returns the next version and
// the released document, in which only the [Unreleased] section and the section it became
// differ from the lines it was given.
//
// The [Unreleased] section is normalised first (see NormalizeUnreleasedSection), which
// repairs what the pipeline cannot see past: an entry that spans several lines, a mis-cased
// heading whose entries it would drop, or a breaking-change marker spelled in a way it does
// not count. The block of links that ends the document is held back from the pipeline and put
// back after it. On a first release gitforge reads everything below the [Unreleased] header
// as that section, so it would publish each link as an entry (see ChangelogFooterStart); on
// every other release it copies the lines after the latest version verbatim, so holding them
// back changes nothing. Only the section the release has just written is sorted
// (sortReleaseEntries), so released sections come back exactly as they were.
func releaseChangelog(
	lines []string,
	release func(*changelogEntities.Changelog) (*semver.Version, []string, error),
) (*semver.Version, []string, error) {
	prepared := NormalizeUnreleasedSection(lines)
	footer := ChangelogFooterStart(prepared)

	version, content, err := release(changelogEntities.NewChangelog(prepared[:footer]))
	if err != nil {
		return nil, nil, err
	}

	return version, slices.Concat(sortReleaseEntries(content, version), prepared[footer:]), nil
}

// sortReleaseEntries sorts the entries of the section a release has just written -- the one
// headed by version -- and returns every other line as it stands. A released section is
// history: it may hold entries written before the one-line rule, and sorting one of those
// moves its bullet away from the lines under it.
func sortReleaseEntries(content []string, version *semver.Version) []string {
	isHeader := func(line string) bool {
		_, header := MatchChangelogVersionHeader(line)
		return header
	}

	start := slices.IndexFunc(content, func(line string) bool {
		name, header := MatchChangelogVersionHeader(line)
		return header && name == version.String()
	})
	if start == -1 {
		return content
	}

	end := len(content)
	if next := slices.IndexFunc(content[start+1:], isHeader); next != -1 {
		end = start + 1 + next
	}

	return slices.Concat(content[:start+1], SortChangelogEntries(content[start+1:end]), content[end:])
}

// SortChangelogEntries sorts bullet entries (lines starting with "- ")
// alphabetically (case-insensitive) within each contiguous run. A release hands it only the
// section it has just written; see sortReleaseEntries.
func SortChangelogEntries(lines []string) []string {
	result := make([]string, 0, len(lines))
	i := 0
	for i < len(lines) {
		if !strings.HasPrefix(lines[i], "- ") {
			result = append(result, lines[i])
			i++
			continue
		}

		var bullets []string
		for i < len(lines) && strings.HasPrefix(lines[i], "- ") {
			bullets = append(bullets, lines[i])
			i++
		}

		slices.SortStableFunc(bullets, func(a, b string) int {
			return strings.Compare(strings.ToLower(a), strings.ToLower(b))
		})

		result = append(result, bullets...)
	}
	return result
}
