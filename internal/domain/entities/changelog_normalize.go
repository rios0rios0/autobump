package entities

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	changelogEntities "github.com/rios0rios0/gitforge/v4/pkg/changelog/domain/entities"
)

// The six Keep a Changelog sections. They are the only headings the release pipeline
// renders, so an entry that ends up anywhere else never reaches a release.
const (
	SectionAdded      = "Added"
	SectionChanged    = "Changed"
	SectionDeprecated = "Deprecated"
	SectionFixed      = "Fixed"
	SectionRemoved    = "Removed"
	SectionSecurity   = "Security"
)

// UnreleasedHeaderName is the name carried by the "## [Unreleased]" heading, as captured
// by a Keep a Changelog version header.
const UnreleasedHeaderName = "Unreleased"

// changelogSectionOrder is the order sections are rendered in. It mirrors the order the
// release renderer uses, so a normalised [Unreleased] section and the release section
// built from it come out in the same order and normalising twice changes nothing.
//
//nolint:gochecknoglobals // constant-like ordered list
var changelogSectionOrder = []string{
	SectionAdded,
	SectionChanged,
	SectionDeprecated,
	SectionFixed,
	SectionRemoved,
	SectionSecurity,
}

// canonicalChangelogSections maps a lower-cased heading word to its canonical section.
//
//nolint:gochecknoglobals // read-only lookup table
var canonicalChangelogSections = map[string]string{
	"added":      SectionAdded,
	"changed":    SectionChanged,
	"deprecated": SectionDeprecated,
	"fixed":      SectionFixed,
	"removed":    SectionRemoved,
	"security":   SectionSecurity,
}

// changelogSectionHeadingRegex matches a section heading whatever depth and casing it was
// written with. Repairing those is not cosmetic: the release renderer buckets entries by
// the exact string "### Added", so "#### added" silently drops every entry underneath it.
var changelogSectionHeadingRegex = regexp.MustCompile(
	`(?i)^\s*#{1,6}\s*(added|changed|deprecated|fixed|removed|security)\b`,
)

// changelogVersionHeaderRegex matches a Keep a Changelog version header line.
var changelogVersionHeaderRegex = regexp.MustCompile(`^\s*##\s*\[([^\]]+)\]`)

// changelogEntry is one logical entry: the bullet that opens it plus the lines parsing files
// under it, which foldContinuation joins onto the bullet before any rule runs.
//
// Grouping them is what makes the rules correct. Every rule below moves an entry --
// deduplication drops it, verb reclassification files it elsewhere, ordering re-places it
// -- and a line judged on its own gets torn away from the bullet it explains. A paragraph
// left under an entry, whose first word happens to be "removed", would otherwise be
// published as an orphaned line under "### Removed".
type changelogEntry struct {
	bullet       string
	continuation []string
}

// changelogSection is one "### <Section>" block: any prose a writer put between the
// heading and the first bullet, then the entries themselves.
type changelogSection struct {
	prose   []string
	entries []changelogEntry
}

// MatchChangelogVersionHeader returns the name a Keep a Changelog "## [x]" header carries
// and whether the line is such a header.
func MatchChangelogVersionHeader(line string) (string, bool) {
	match := changelogVersionHeaderRegex.FindStringSubmatch(line)
	if match == nil {
		return "", false
	}

	return match[1], true
}

// NormalizeUnreleasedSection applies the changelog business rules to the [Unreleased]
// section and returns the document with that section rewritten. Released sections are
// history and are returned verbatim, and so is the block of links that ends the document.
//
// The first rule makes every entry one physical line, because every rule after it, and
// gitforge's release after them, reads one line as one entry: UnwrapChangelogEntries joins
// what CommonMark keeps inside an entry, and foldContinuation what a writer left at column 0
// under one. The others are the ones a release has always applied to a hand-written
// changelog: headings are repaired, breaking-change markers are written in the one spelling
// the bump counter understands, identical and near-identical entries collapse, an entry
// filed under the wrong section is moved to the one its verb names, and entries are ordered.
// Running them here rather than only inside the SemVer pipeline is what extends them to
// every release path -- fork versioning, which rewrites the section without consulting that
// pipeline at all, and chlog fragments, which arrive as many independent files that no human
// ever saw side by side.
//
// It is idempotent, and one pass is enough: normalising an already normalised section
// changes nothing, which matters because the changelog is read several times per run and
// fork versioning releases what the first read returns.
func NormalizeUnreleasedSection(lines []string) []string {
	headerIdx, nextIdx := UnreleasedBounds(lines)
	if headerIdx == -1 {
		return lines
	}

	unwrapped := UnwrapChangelogEntries(lines[headerIdx+1 : nextIdx])
	body := normalizeUnreleasedBody(unwrapped)
	if body == nil {
		return slices.Concat(lines[:headerIdx+1], unwrapped, lines[nextIdx:])
	}

	normalized := make([]string, 0, len(lines)+len(body))
	normalized = append(normalized, lines[:headerIdx+1]...)
	normalized = append(normalized, "")
	normalized = append(normalized, body...)
	if nextIdx < len(lines) {
		normalized = append(normalized, "")
		normalized = append(normalized, lines[nextIdx:]...)
	}

	return normalized
}

// UnreleasedBounds locates the [Unreleased] section: the index of its header, -1 when the
// document has none, and the index of the line that ends it.
//
// The section ends at the first version header that is a line of its own once the entries
// are joined, which is the line gitforge's release takes as the end of the section when it
// reads the normalised document: a "## [x]" line inside an entry's code block is part of
// that entry and ends nothing. When no header follows, the section ends at the block of
// links that ends the document (see ChangelogFooterStart), or at the end of the document.
func UnreleasedBounds(lines []string) (int, int) {
	headerIdx := slices.IndexFunc(lines, func(line string) bool {
		name, isHeader := MatchChangelogVersionHeader(line)
		return isHeader && name == UnreleasedHeaderName
	})
	if headerIdx == -1 {
		return -1, len(lines)
	}

	rest := lines[headerIdx+1 : ChangelogFooterStart(lines)]
	unwrapper := newChangelogUnwrapper(rest)
	unwrapper.run()
	for i, line := range rest {
		if _, isHeader := MatchChangelogVersionHeader(line); isHeader && !unwrapper.folded[i] {
			return headerIdx, headerIdx + 1 + i
		}
	}

	return headerIdx, headerIdx + 1 + len(rest)
}

// changelogLinkDefinitionRegex matches a CommonMark link reference definition, the
// "[1.0.0]: https://..." line the block of links at the end of a changelog is made of.
var changelogLinkDefinitionRegex = regexp.MustCompile(`^ {0,3}\[[^\]]+\]:(?:\s|$)`)

// ChangelogFooterStart returns the index of the block of link reference definitions that
// ends the document -- the "[1.0.0]: https://..." links Keep a Changelog closes the file
// with -- or len(lines) when the document does not end in one. The block may hold blank
// lines, and it starts after one: a definition written straight under an entry continues
// that entry, as CommonMark reads it.
//
// The block belongs to no section. Behind released sections it is never in the way, since a
// section ends at the next version header, but until a first release no header follows
// [Unreleased], and a reader that bounds the section by headers alone takes the links into
// it: the normaliser would hang them off the last entry, chlog would splice its fragments in
// below them, and gitforge's first release would publish each of them as an entry.
func ChangelogFooterStart(lines []string) int {
	start := len(lines)

	for i, line := range slices.Backward(lines) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !changelogLinkDefinitionRegex.MatchString(line) {
			break
		}
		if i > 0 && strings.TrimSpace(lines[i-1]) == "" {
			start = i
		}
	}

	return start
}

// normalizeUnreleasedBody applies the rules to the body of the [Unreleased] section and
// renders it back. It returns nil when the body holds nothing the rules recognise, which
// leaves an unusual section untouched rather than rewriting it into something else.
func normalizeUnreleasedBody(body []string) []string {
	preamble, sections := parseUnreleasedBody(body)
	if len(sections) == 0 {
		return nil
	}

	applyChangelogRules(sections)

	return renderUnreleasedBody(preamble, sections)
}

// parseUnreleasedBody splits the body into the lines that precede any section heading and
// the sections themselves. Repeated headings for the same section are merged, which is what
// a changelog looks like once chlog fragments have been spliced next to hand-written
// entries that use the same headings.
func parseUnreleasedBody(body []string) ([]string, map[string]*changelogSection) {
	var preamble []string
	sections := make(map[string]*changelogSection, len(changelogSectionOrder))
	var current *changelogSection

	for _, line := range body {
		if name, isHeading := matchChangelogSectionHeading(line); isHeading {
			if sections[name] == nil {
				sections[name] = &changelogSection{}
			}
			current = sections[name]
			continue
		}

		if strings.TrimSpace(line) == "" {
			continue
		}

		switch {
		case current == nil:
			preamble = append(preamble, line)
		case isChangelogBullet(line):
			current.entries = append(current.entries, changelogEntry{bullet: line})
		case len(current.entries) == 0:
			current.prose = append(current.prose, line)
		default:
			last := &current.entries[len(current.entries)-1]
			last.continuation = append(last.continuation, line)
		}
	}

	return preamble, sections
}

// applyChangelogRules runs the rules over the parsed sections, in the order that lets each
// one see the repairs made by the previous. Every entry is folded onto one line first, so
// deduplication and reclassification judge the line a release publishes, and judge it the
// same way the next time the changelog is read. Markers are canonicalised next so two entries
// that differ only in how they spell "breaking change" collapse and so reclassification
// recognises a breaking entry and leaves it alone; deduplication runs again after
// reclassification because moving entries can bring duplicates together for the first time.
func applyChangelogRules(sections map[string]*changelogSection) {
	for _, section := range sections {
		for i, entry := range section.entries {
			section.entries[i] = changelogEntry{bullet: foldContinuation(entry)}
		}
		normalizeSectionMarkers(section)
		section.entries = deduplicateChangelogEntries(section.entries)
	}

	reclassifyChangelogEntries(sections)

	for _, section := range sections {
		section.entries = deduplicateChangelogEntries(section.entries)
		slices.SortStableFunc(section.entries, func(a, b changelogEntry) int {
			return strings.Compare(strings.ToLower(a.bullet), strings.ToLower(b.bullet))
		})
	}
}

// normalizeSectionMarkers rewrites every breaking-change marker in a section into the one
// spelling the bump counter recognises.
func normalizeSectionMarkers(section *changelogSection) {
	for i := range section.entries {
		text := strings.TrimPrefix(strings.TrimSpace(section.entries[i].bullet), "-")
		normalized := NormalizeBreakingChangeMarker(strings.TrimSpace(text), false)
		section.entries[i].bullet = "- " + normalized
	}
}

// deduplicateChangelogEntries removes entries the deduplication rules judge redundant --
// exact repeats and entries whose significant words overlap almost entirely.
//
// The decision is delegated by comparing the bullets alone: the rule is shared with the
// hand-written path and must not fork. Survivors come back in their original order, so
// walking both lists together maps each one back to its entry. Bullets are unique within a
// section once the exact repeats are gone, so that pairing is unambiguous.
func deduplicateChangelogEntries(entries []changelogEntry) []changelogEntry {
	if len(entries) <= 1 {
		return entries
	}

	bullets := make([]string, len(entries))
	for i, entry := range entries {
		bullets[i] = entry.bullet
	}

	kept := changelogEntities.DeduplicateEntries(bullets)

	result := make([]changelogEntry, 0, len(kept))
	next := 0
	for i, entry := range entries {
		if next < len(kept) && bullets[i] == kept[next] {
			result = append(result, entry)
			next++
		}
	}

	return result
}

// reclassifyChangelogEntries moves each entry to the section its leading verb names, so an
// entry opening "removed ..." filed under "### Changed" is published under "### Removed".
//
// The rule itself is delegated, one entry at a time: asking where a single entry belongs
// makes the answer unambiguous, where handing over a whole section would return a list of
// strings to pair back with the entries they came from.
func reclassifyChangelogEntries(sections map[string]*changelogSection) {
	for _, name := range changelogSectionOrder {
		section := sections[name]
		if section == nil {
			continue
		}

		kept := make([]changelogEntry, 0, len(section.entries))
		for _, entry := range section.entries {
			target := sectionForEntry(entry.bullet, name)
			if target == name {
				kept = append(kept, entry)
				continue
			}
			if sections[target] == nil {
				sections[target] = &changelogSection{}
			}
			sections[target].entries = append(sections[target].entries, entry)
		}
		section.entries = kept
	}
}

// sectionForEntry reports which section an entry's leading verb calls for, given where it
// is filed today.
func sectionForEntry(bullet, current string) string {
	probe := make(map[string]*[]string, len(changelogSectionOrder))
	for _, name := range changelogSectionOrder {
		probe[name] = &[]string{}
	}
	*probe[current] = []string{bullet}

	changelogEntities.ReclassifyEntriesByVerb(probe)

	for _, name := range changelogSectionOrder {
		if len(*probe[name]) > 0 {
			return name
		}
	}

	return current
}

// renderUnreleasedBody writes the sections back as Keep a Changelog lines. It returns nil
// when no section holds anything, so a body of empty headings is left as it was found.
func renderUnreleasedBody(preamble []string, sections map[string]*changelogSection) []string {
	rendered := make([]string, 0, len(preamble))
	rendered = append(rendered, preamble...)

	written := false
	for _, name := range changelogSectionOrder {
		section := sections[name]
		if section == nil || (len(section.entries) == 0 && len(section.prose) == 0) {
			continue
		}

		if len(rendered) > 0 {
			rendered = append(rendered, "")
		}
		rendered = append(rendered, "### "+name, "")
		if len(section.prose) > 0 {
			rendered = append(rendered, section.prose...)
			if len(section.entries) > 0 {
				rendered = append(rendered, "")
			}
		}
		for _, entry := range section.entries {
			rendered = append(rendered, entry.bullet)
		}
		written = true
	}

	if !written {
		return nil
	}

	return rendered
}

// matchChangelogSectionHeading returns the canonical section a heading line names.
func matchChangelogSectionHeading(line string) (string, bool) {
	match := changelogSectionHeadingRegex.FindStringSubmatch(line)
	if match == nil {
		return "", false
	}

	return canonicalChangelogSections[strings.ToLower(match[1])], true
}

// isChangelogBullet reports whether a line opens a new entry. Only an unindented bullet
// does: an indented one is a nested list item, part of the entry above it, which
// UnwrapChangelogEntries joins onto that entry's line, or foldContinuation when the unwrap
// leaves it, before any rule reads the entry.
func isChangelogBullet(line string) bool {
	return strings.HasPrefix(line, "- ")
}

// changelogListMarkerRegex matches the list markers CommonMark recognises -- "-", "*" and
// "+", and an ordered "1." or "1)" -- each followed by whitespace.
var changelogListMarkerRegex = regexp.MustCompile(`^(?:[-*+]|\d+[.)])\s`)

// isChangelogListItem reports whether a trimmed line opens a list item at any depth. It is
// deliberately wider than isChangelogBullet: that one answers "does this open an entry",
// which only an unindented bullet does, while this one answers "is this a list item", which
// a nested item is as well. The whitespace the marker requires is what keeps the ordered
// form off a wrapped line that merely opens with a version -- "1.26 for the new toolchain"
// has no space after its first dot.
func isChangelogListItem(trimmed string) bool {
	return changelogListMarkerRegex.MatchString(trimmed)
}

// changelogTabStop is the multiple of columns a tab advances indentation to, as CommonMark
// counts it.
const changelogTabStop = 4

// changelogIndent returns the width of a line's leading whitespace.
func changelogIndent(line string) int {
	width := 0
	for _, char := range line {
		switch char {
		case ' ':
			width++
		case '\t':
			width += changelogTabStop - width%changelogTabStop
		default:
			return width
		}
	}

	return width
}

// changelogFenceLength is the shortest run of backticks or tildes that opens a fenced code
// block.
const changelogFenceLength = 3

// changelogFenceOpening returns the run of backticks or tildes a trimmed line opens a fenced
// code block with, or "" when it opens none.
func changelogFenceOpening(trimmed string) string {
	if !strings.HasPrefix(trimmed, "`") && !strings.HasPrefix(trimmed, "~") {
		return ""
	}

	run := len(trimmed) - len(strings.TrimLeft(trimmed, trimmed[:1]))
	if run < changelogFenceLength {
		return ""
	}

	return trimmed[:run]
}

// changelogFenceClose returns the index of the line that closes the fenced code block
// opened at lines[start] -- a run of the opening's character at least as long, with nothing
// after it -- or -1 when nothing closes it before a non-blank line indented less than column.
// That is where CommonMark ends a block held by a list item, with the item itself, so a block
// left open under one entry never pairs with a fence further down the document and takes
// every line in between, headings included, into the entry. A block outside any list passes
// a column of 0, which no line is indented less than.
func changelogFenceClose(lines []string, start int, opening string, column int) int {
	for i := start + 1; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed != "" && changelogIndent(lines[i]) < column {
			return -1
		}

		run := len(trimmed) - len(strings.TrimLeft(trimmed, opening[:1]))
		if run >= len(opening) && run == len(trimmed) {
			return i
		}
	}

	return -1
}

// changelogCodeSpans renders the body of a fenced code block as inline code, one span per
// non-blank line, joined by "; ", which is how a sequence of commands reads on one line.
func changelogCodeSpans(code []string) string {
	spans := make([]string, 0, len(code))
	for _, line := range code {
		if text := strings.TrimSpace(line); text != "" {
			spans = append(spans, changelogCodeSpan(text))
		}
	}

	return strings.Join(spans, "; ")
}

// changelogCodeSpan wraps text in a code span. Its backtick delimiter is one longer than the
// longest run of backticks inside, and padded with a space when the text starts or ends with
// a backtick, which is how CommonMark lets a code span carry backticks of its own.
func changelogCodeSpan(text string) string {
	longest, run := 0, 0
	for _, char := range text {
		if char != '`' {
			run = 0
			continue
		}
		run++
		longest = max(longest, run)
	}

	delimiter := strings.Repeat("`", longest+1)
	if strings.HasPrefix(text, "`") || strings.HasSuffix(text, "`") {
		text = " " + text + " "
	}

	return delimiter + text + delimiter
}

// changelogItemText returns what a nested list item adds to its entry: the text after a
// "-", "*" or "+" marker, which would read as a stray dash in the middle of a sentence, or the
// whole item when it is ordered, because its number still says something.
func changelogItemText(trimmed string) string {
	marker := changelogListMarkerRegex.FindString(trimmed)
	if strings.ContainsAny(marker[:1], "-*+") {
		return strings.TrimSpace(trimmed[len(marker):])
	}

	return trimmed
}

// changelogJoin is how a line joins the entry it belongs to, which decides the punctuation
// written between the two when the entry does not already end in its own.
type changelogJoin int

const (
	// joinWrapped continues the sentence the entry is in the middle of.
	joinWrapped changelogJoin = iota
	// joinItem adds a nested list item or a code block, after "; ".
	joinItem
	// joinParagraph adds a paragraph that followed a blank line, after ". ".
	joinParagraph
)

// changelogClosingPunctuation is what an entry can already end in -- ignoring a closing
// bracket, quote or emphasis after it -- for a join to add no punctuation of its own.
const changelogClosingPunctuation = ".,;:!?"

// changelogSeparator returns what goes between an entry and the text joining it.
func changelogSeparator(entry string, join changelogJoin) string {
	if join == joinWrapped {
		return " "
	}

	last, _ := utf8.DecodeLastRuneInString(strings.TrimRight(entry, `)]}"'*_`))
	switch {
	case strings.ContainsRune(changelogClosingPunctuation, last):
		return " "
	case join == joinItem:
		return "; "
	default:
		return ". "
	}
}

// joinChangelogText returns entry with text joined onto its end, after the separator join
// calls for. Empty text leaves the entry as it is.
func joinChangelogText(entry, text string, join changelogJoin) string {
	if text == "" {
		return entry
	}

	entry = strings.TrimRight(entry, " \t")

	return entry + changelogSeparator(entry, join) + text
}

// isChangelogStructure reports whether a line is a version header or a section heading, at
// any indentation: the lines a release reads as the changelog's structure wherever they sit,
// so an entry never takes one in as text.
func isChangelogStructure(line string) bool {
	if _, isHeader := MatchChangelogVersionHeader(line); isHeader {
		return true
	}
	_, isHeading := matchChangelogSectionHeading(line)

	return isHeading
}

// foldContinuation returns an entry as the one physical line a release reads it as.
//
// UnwrapChangelogEntries has already joined everything CommonMark keeps inside the entry.
// What parsing still files under it is what a writer left at column 0 past a blank line -- a
// paragraph, a list item, a fenced code block -- which CommonMark sets apart from the list
// but which, in a changelog section, can only belong to the entry above it. Written back
// under the bullet with the blank line gone, it would read as more of the entry on lines of
// its own: gitforge would publish and count each of them as an entry, and the next read
// would join them differently, while fork versioning releases what the first read returns.
// So it joins here the way the unwrap joins it from inside an entry: a code block as inline
// code, a list item without its marker, and the rest as a paragraph. A code block that never
// closes runs to the end of the entry, as it does in CommonMark.
func foldContinuation(entry changelogEntry) string {
	line := entry.bullet

	for i := 0; i < len(entry.continuation); i++ {
		trimmed := strings.TrimSpace(entry.continuation[i])

		switch opening := changelogFenceOpening(trimmed); {
		case opening != "":
			end := changelogFenceClose(entry.continuation, i, opening, 0)
			if end == -1 {
				end = len(entry.continuation)
			}
			line = joinChangelogText(line, changelogCodeSpans(entry.continuation[i+1:end]), joinItem)
			i = end
		case isChangelogListItem(trimmed):
			line = joinChangelogText(line, changelogItemText(trimmed), joinItem)
		default:
			line = joinChangelogText(line, trimmed, joinParagraph)
		}
	}

	return line
}

// UnwrapChangelogEntries rewrites every entry in the lines it is given onto a single
// physical line: everything CommonMark keeps under a bullet joins the bullet's own line.
// NormalizeUnreleasedSection gives it the [Unreleased] section and nothing else, so a
// released section, which is history, never passes through it. AutoBump never writes a
// multi-line entry itself; this is what makes that true for the entries a release reads
// when they reach disk some other way, such as a hand-written entry wrapped at a column
// width or carrying a nested list.
//
// A multi-line entry is not a cosmetic issue, because everything downstream reads one line
// as one entry. gitforge's release pipeline counts, deduplicates and reclassifies every
// [Unreleased] line on its own, so a nested item opening with a verb is published under
// that verb's section, away from its parent, and bumps the version for it, and the
// identical fence lines of two code blocks collapse into one, leaving a block that never
// closes. SortChangelogEntries then reorders the contiguous runs of "- " lines in the
// release, which any other line breaks, so it can move a bullet away from the lines under
// it. Structure under a bullet cannot survive a release, so it is flattened into the entry
// before any of that runs:
//
//   - a wrapped line, or one continuing lazily at column 0, joins with a space;
//   - a nested list item joins without its "-", "*" or "+" marker, and an ordered one keeps
//     its number;
//   - a fenced code block joins as inline code, one span per line;
//   - past a blank line, a line belongs to the entry only when it is indented to the entry's
//     content column, as CommonMark has it; anything less ends the entry and the blank line
//     stays, which keeps the next section's heading and a reference-style link block at the
//     end of the file out of the entry above them.
//
// A list item and a code block join after "; ", and a paragraph after ". ", unless the entry
// already ends in punctuation of its own -- so "GitHub" and "GitLab" become "GitHub; GitLab".
//
// A heading closes the entry only when its "#" sits at column 0, which is where a Markdown
// heading in a changelog sits: an indented "#" is an issue reference such as "#123". A
// version header or a section heading closes it at any indentation, since the release reads
// those as the changelog's structure wherever they sit. A fenced code block outside an
// entry, or one that never closes, is copied verbatim, since
// nothing inside it is a bullet, a heading or a wrapped sentence, however much it may look
// like one. It is idempotent, because the changelog is read several times per run, and it
// leaves alone anything that is not part of an entry: version headers, section headings,
// blank lines between entries, and prose a writer put outside a list.
func UnwrapChangelogEntries(lines []string) []string {
	return newChangelogUnwrapper(lines).run()
}

// changelogUnwrapper is the state UnwrapChangelogEntries carries through a document.
type changelogUnwrapper struct {
	lines []string
	out   []string
	// folded marks the lines joined onto an entry. A version header among them sits in an
	// entry's code block, so it ends no section; see UnreleasedBounds.
	folded []bool
	// entry is the index in out of the open entry's line, or -1 when no entry is open.
	entry int
	// column is the open entry's content column: how far a line past a blank line has to be
	// indented to still belong to the entry.
	column int
	// blanks are blank lines held back while an entry is open, until the next line shows
	// whether they end the entry, and are written out, or sit inside it, and are dropped.
	blanks []string
}

// newChangelogUnwrapper starts an unwrapper over lines, with no entry open.
func newChangelogUnwrapper(lines []string) *changelogUnwrapper {
	return &changelogUnwrapper{
		lines:  lines,
		out:    make([]string, 0, len(lines)),
		folded: make([]bool, len(lines)),
		entry:  -1,
	}
}

// run unwraps every line and returns the result.
func (u *changelogUnwrapper) run() []string {
	for i := 0; i < len(u.lines); i++ {
		i = u.consume(i)
	}
	u.closeEntry()

	return u.out
}

// consume handles the line at i and returns the index of the last line it used, which is
// past i when the line opens a fenced code block.
func (u *changelogUnwrapper) consume(i int) int {
	line := u.lines[i]
	trimmed := strings.TrimSpace(line)

	if trimmed == "" {
		if u.entry >= 0 {
			u.blanks = append(u.blanks, line)
		} else {
			u.out = append(u.out, line)
		}

		return i
	}

	if u.entry >= 0 {
		if last, joined := u.join(i, line, trimmed); joined {
			for k := i; k <= last; k++ {
				u.folded[k] = true
			}

			return last
		}
		u.closeEntry()
	}

	return u.emit(i, line, trimmed)
}

// join folds the line at i into the open entry when it belongs there and returns the index
// of the last line it used. Four things end an entry instead: a heading at column 0, a
// version header or section heading at any indentation, a list item indented less than the
// entry's content column, which is a sibling rather than a nested item, and, past a blank
// line, any line indented less than that column. So do a code block whose fence sits left
// of that column and one that never closes there, which emit copies as they stand.
func (u *changelogUnwrapper) join(i int, line, trimmed string) (int, bool) {
	if strings.HasPrefix(line, "#") || isChangelogStructure(line) {
		return i, false
	}

	inside := changelogIndent(line) >= u.column
	afterBlank := len(u.blanks) > 0
	if afterBlank && !inside {
		return i, false
	}

	if opening := changelogFenceOpening(trimmed); opening != "" {
		end := changelogFenceClose(u.lines, i, opening, u.column)
		if !inside || end == -1 {
			return i, false
		}
		u.appendToEntry(changelogCodeSpans(u.lines[i+1:end]), joinItem)

		return end, true
	}

	switch {
	case isChangelogListItem(trimmed):
		if !inside {
			return i, false
		}
		u.appendToEntry(changelogItemText(trimmed), joinItem)
	case afterBlank:
		u.appendToEntry(trimmed, joinParagraph)
	default:
		u.appendToEntry(trimmed, joinWrapped)
	}

	return i, true
}

// appendToEntry joins text onto the open entry's line, dropping the blank lines held back
// before it, which turned out to sit inside the entry.
func (u *changelogUnwrapper) appendToEntry(text string, join changelogJoin) {
	u.blanks = nil
	u.out[u.entry] = joinChangelogText(u.out[u.entry], text, join)
}

// emit writes out a line no open entry takes and returns the index of the last line it
// used. A list item opens an entry, at any indentation, so a changelog that indents its
// bullets is unwrapped too; a fenced code block is copied as it stands, to its closing fence
// or, when nothing closes it, to the end of the document.
func (u *changelogUnwrapper) emit(i int, line, trimmed string) int {
	if opening := changelogFenceOpening(trimmed); opening != "" {
		end := changelogFenceClose(u.lines, i, opening, 0)
		if end == -1 {
			end = len(u.lines) - 1
		}
		u.out = append(u.out, u.lines[i:end+1]...)

		return end
	}

	u.out = append(u.out, line)
	if isChangelogListItem(trimmed) {
		u.entry = len(u.out) - 1
		u.column = changelogIndent(line) + len(changelogListMarkerRegex.FindString(trimmed))
	}

	return i
}

// closeEntry ends the open entry and writes out the blank lines held back after it, which
// turned out to end it.
func (u *changelogUnwrapper) closeEntry() {
	u.out = append(u.out, u.blanks...)
	u.blanks = nil
	u.entry = -1
}
