package main

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"legnaris/backend/internal/license"
	"legnaris/backend/internal/rules"
	"legnaris/backend/internal/sheet/catalog"
)

const (
	maxPassageRunes   = 1600
	maxRunInWords     = 4
	missingNoHeading  = "no heading in the SRD text"
	missingTableEntry = "class table placeholder, not a rule"
	tablePlaceholder  = "Subclass feature"
)

type line struct {
	text string
	page int
}

type block struct {
	page  int
	lines []string
}

var (
	sourcePattern  = regexp.MustCompile(`^=====SOURCE sha256 ([0-9a-f]+) pages [0-9]+=====$`)
	pagePattern    = regexp.MustCompile(`^=====PAGE ([0-9]+)=====$`)
	footerPattern  = regexp.MustCompile(`^[0-9]* ?System Reference Document 5\.2\.1[0-9]*$`)
	spellMeta      = regexp.MustCompile(`^(Level [1-9] [A-Z][a-z]+|[A-Z][a-z]+ Cantrip)\b`)
	featMeta       = regexp.MustCompile(`^(Origin|General|Fighting Style|Epic Boon) Feat\b`)
	levelHeading   = regexp.MustCompile(`^Level [0-9]+: (.+)$`)
	tableLastRow   = regexp.MustCompile(`^20 \+6 `)
	coreTraits     = regexp.MustCompile(`^Core [A-Za-z]+ Traits$`)
	featCategories = regexp.MustCompile(`^(Origin|General|Fighting Style|Epic Boon) Feats$`)
	sentenceEnd    = regexp.MustCompile(`[.!?]["”)]? `)
	wordPattern    = regexp.MustCompile(`[\p{L}]+(-[\p{L}]+)*`)
	numberHyphen   = regexp.MustCompile(`[0-9]-$`)
	attachedDash   = regexp.MustCompile(`\S—$`)
	titleCaseTail  = regexp.MustCompile(`(\p{Lu}[\p{L}’-]*|—) \p{Lu}[\p{L}’-]*\. $`)
)

func normalize(text string) string {
	return strings.ReplaceAll(rules.Slug(text), "_", "")
}

func readLines(raw string) (string, []line, error) {
	rows := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	source := sourcePattern.FindStringSubmatch(rows[0])
	if source == nil {
		return "", nil, fmt.Errorf("missing source header")
	}
	var lines []line
	page := 1
	for _, row := range rows[1:] {
		row = strings.TrimSpace(row)
		if marker := pagePattern.FindStringSubmatch(row); marker != nil {
			number, err := strconv.Atoi(marker[1])
			if err != nil {
				return "", nil, fmt.Errorf("page marker %q: %w", row, err)
			}
			page = number + 1
			continue
		}
		if row == "" || footerPattern.MatchString(row) {
			continue
		}
		lines = append(lines, line{text: row, page: page})
	}
	return source[1], lines, nil
}

func Parse(raw string, entries []rules.Entry) (*rules.Corpus, error) {
	sha, lines, err := readLines(raw)
	if err != nil {
		return nil, err
	}
	lines = withoutSidebars(lines)
	blocks := map[string][]block{}
	for _, find := range []func([]line, []rules.Entry, map[string][]block) error{
		findSpells, findFeats, findOptions, findClassFeatures, findSubclassFeatures,
	} {
		if err := find(lines, entries, blocks); err != nil {
			return nil, err
		}
	}
	words := vocabulary(lines)
	corpus := &rules.Corpus{Version: catalog.Version, License: string(license.CCBY4), SourceSHA: sha, Missing: []rules.Missing{}}
	for _, entry := range entries {
		found := blocks[entry.ID]
		if len(found) == 0 {
			reason := missingNoHeading
			if entry.Name == tablePlaceholder {
				reason = missingTableEntry
			}
			corpus.Missing = append(corpus.Missing, rules.Missing{EntryID: entry.ID, Reason: reason})
			continue
		}
		part := 0
		for _, one := range found {
			for _, text := range split(reflow(one.lines, words)) {
				part++
				id := entry.ID
				if part > 1 {
					id += "#" + strconv.Itoa(part)
				}
				corpus.Passages = append(corpus.Passages, rules.Passage{ID: id, EntryID: entry.ID, Kind: entry.Kind, Name: entry.Name, Page: one.page, Text: text})
			}
		}
	}
	return corpus, nil
}

func indexFrom(lines []line, start int, match func(int) bool) int {
	for i := start; i < len(lines); i++ {
		if match(i) {
			return i
		}
	}
	return -1
}

func exact(lines []line, text string) func(int) bool {
	return func(i int) bool { return lines[i].text == text }
}

func region(lines []line, start, end string) (int, int, error) {
	from := indexFrom(lines, 0, exact(lines, start))
	if from < 0 {
		return 0, 0, fmt.Errorf("heading %q not found", start)
	}
	to := indexFrom(lines, from+1, exact(lines, end))
	if to < 0 {
		return 0, 0, fmt.Errorf("heading %q not found after %q", end, start)
	}
	return from + 1, to, nil
}

func take(lines []line, from, to int) block {
	one := block{page: lines[from-1].page}
	for _, row := range lines[from:to] {
		one.lines = append(one.lines, row.text)
	}
	return one
}

func byName(entries []rules.Entry, kind rules.Kind) map[string]rules.Entry {
	named := map[string]rules.Entry{}
	for _, entry := range entries {
		if entry.Kind == kind {
			named[normalize(entry.Name)] = entry
		}
	}
	return named
}

var brokenCompounds = []string{"long-dead", "nine-course"}

var unrelatedSidebars = []struct{ heading, lastLine string }{
	{"expandingandreplacingaspellbook", "backup spellbook."},
	{"breakingyouroath", "and adopt another one."},
	{"sellingequipment", "“Magic Items” has prices for magic items."},
}

func withoutSidebars(lines []line) []line {
	for _, sidebar := range unrelatedSidebars {
		from := indexFrom(lines, 0, func(i int) bool { return normalize(lines[i].text) == sidebar.heading })
		if from < 0 {
			continue
		}
		last := indexFrom(lines, from, exact(lines, sidebar.lastLine))
		if last >= 0 {
			lines = slices.Concat(lines[:from], lines[last+1:])
		}
	}
	return lines
}

func collect(lines []line, from, to int, heading func(int) (string, bool), stop func(int) bool, blocks map[string][]block) {
	id, start := "", 0
	flush := func(end int) {
		if id != "" && end > start {
			blocks[id] = append(blocks[id], take(lines, start, end))
		}
		id = ""
	}
	for i := from; i < to; i++ {
		if next, ok := heading(i); ok {
			flush(i)
			id, start = next, i+1
			continue
		}
		if stop != nil && stop(i) {
			flush(i)
		}
	}
	flush(to)
}

func headingBefore(lines []line, named map[string]rules.Entry, meta *regexp.Regexp) func(int) (string, bool) {
	return func(i int) (string, bool) {
		if i+1 >= len(lines) || !meta.MatchString(lines[i+1].text) {
			return "", false
		}
		entry, ok := named[normalize(lines[i].text)]
		return entry.ID, ok
	}
}

func findSpells(lines []line, entries []rules.Entry, blocks map[string][]block) error {
	from, to, err := region(lines, "Spell Descriptions", "Rules Glossary")
	if err != nil {
		return err
	}
	collect(lines, from, to, headingBefore(lines, byName(entries, rules.KindSpell), spellMeta), nil, blocks)
	return nil
}

func findFeats(lines []line, entries []rules.Entry, blocks map[string][]block) error {
	from, to, err := region(lines, "Feat Descriptions", "Equipment")
	if err != nil {
		return err
	}
	stop := func(i int) bool { return featCategories.MatchString(lines[i].text) }
	collect(lines, from, to, headingBefore(lines, byName(entries, rules.KindFeat), featMeta), stop, blocks)
	return nil
}

func findOptions(lines []line, entries []rules.Entry, blocks map[string][]block) error {
	sections := []struct {
		kind       rules.Kind
		start, end string
	}{
		{rules.KindInvocation, "Eldritch Invocation Options", "Warlock Spell List"},
		{rules.KindMetamagic, "Metamagic Options", "Sorcerer Spell List"},
	}
	for _, section := range sections {
		from, to, err := region(lines, section.start, section.end)
		if err != nil {
			return err
		}
		named := byName(entries, section.kind)
		names := make([]string, 0, len(named))
		for name := range named {
			names = append(names, name)
		}
		slices.Sort(names)
		starts := map[int]string{}
		cursor := from
		for _, name := range names {
			at := indexFrom(lines[:to], cursor, func(i int) bool { return normalize(lines[i].text) == name })
			if at < 0 {
				continue
			}
			starts[at] = named[name].ID
			cursor = at + 1
		}
		heading := func(i int) (string, bool) {
			id, ok := starts[i]
			return id, ok
		}
		collect(lines, from, to, heading, nil, blocks)
	}
	return nil
}

func withoutTable(lines []line, title string) []line {
	from := indexFrom(lines, 0, exact(lines, title))
	if from < 0 {
		return lines
	}
	last := indexFrom(lines, from, func(i int) bool { return tableLastRow.MatchString(lines[i].text) })
	if last < 0 {
		return lines
	}
	return slices.Concat(lines[:from], lines[last+1:])
}

func levelHeadings(lines []line, named map[string]rules.Entry) func(int) (string, bool) {
	return func(i int) (string, bool) {
		match := levelHeading.FindStringSubmatch(lines[i].text)
		if match == nil {
			return "", false
		}
		entry, ok := named[normalize(match[1])]
		return entry.ID, ok
	}
}

func classNames(entries []rules.Entry) []string {
	var names []string
	for _, entry := range entries {
		if entry.ClassName != "" {
			names = append(names, entry.ClassName)
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

func findClassFeatures(lines []line, entries []rules.Entry, blocks map[string][]block) error {
	for _, class := range classNames(entries) {
		named := map[string]rules.Entry{}
		for _, entry := range entries {
			if entry.Kind == rules.KindClassFeature && entry.ClassName == class {
				named[normalize(entry.Name)] = entry
			}
		}
		if len(named) == 0 {
			continue
		}
		from := indexFrom(lines, 0, exact(lines, class+" Class Features"))
		if from < 0 {
			return fmt.Errorf("class features of %q not found", class)
		}
		to := indexFrom(lines, from+1, func(i int) bool {
			text := lines[i].text
			return text == class+" Spell List" || strings.HasPrefix(text, class+" Subclass:") ||
				text == "Metamagic Options" || text == "Eldritch Invocation Options"
		})
		if to < 0 {
			return fmt.Errorf("end of the class features of %q not found", class)
		}
		body := withoutTable(lines[from+1:to], class+" Features")
		collect(body, 0, len(body), levelHeadings(body, named), nil, blocks)
	}
	return nil
}

func findSubclassFeatures(lines []line, entries []rules.Entry, blocks map[string][]block) error {
	for _, class := range classNames(entries) {
		named := map[string]rules.Entry{}
		for _, entry := range entries {
			if entry.Kind == rules.KindSubclassFeature && entry.ClassName == class {
				named[normalize(entry.Name)] = entry
			}
		}
		if len(named) == 0 {
			continue
		}
		from := indexFrom(lines, 0, func(i int) bool {
			return strings.HasPrefix(lines[i].text, class+" Subclass:") && !strings.Contains(lines[i].text, "..")
		})
		for from >= 0 && indexFrom(lines[:min(from+40, len(lines))], from, func(i int) bool { return levelHeading.MatchString(lines[i].text) }) < 0 {
			from = indexFrom(lines, from+1, func(i int) bool { return strings.HasPrefix(lines[i].text, class+" Subclass:") })
		}
		if from < 0 {
			return fmt.Errorf("subclass of %q not found", class)
		}
		to := indexFrom(lines, from+1, func(i int) bool {
			return coreTraits.MatchString(lines[i].text) || lines[i].text == "Character Origins"
		})
		if to < 0 {
			return fmt.Errorf("end of the subclass of %q not found", class)
		}
		if coreTraits.MatchString(lines[to].text) {
			to--
		}
		collect(lines, from+1, to, levelHeadings(lines, named), nil, blocks)
	}
	return nil
}

func vocabulary(lines []line) map[string]bool {
	words := map[string]bool{}
	broken := false
	for _, row := range lines {
		found := wordPattern.FindAllString(strings.ToLower(row.text), -1)
		if broken && len(found) > 0 {
			found = found[1:]
		}
		broken = strings.HasSuffix(row.text, "-")
		if broken && len(found) > 0 {
			found = found[:len(found)-1]
		}
		for _, word := range found {
			words[word] = true
		}
	}
	return words
}

func reflow(rows []string, words map[string]bool) string {
	var out strings.Builder
	previous := ""
	for _, row := range rows {
		switch {
		case previous == "":
		case strings.HasPrefix(row, "•"):
			out.WriteString("\n")
		case attachedDash.MatchString(previous):
		case strings.HasSuffix(previous, "-"):
			first, _ := utf8.DecodeRuneInString(row)
			if unicode.IsLower(first) && !keepsHyphen(previous, row, words) {
				kept := strings.TrimSuffix(out.String(), "-")
				out.Reset()
				out.WriteString(kept)
			}
		default:
			out.WriteString(" ")
		}
		out.WriteString(row)
		previous = row
	}
	return out.String()
}

func keepsHyphen(previous, next string, words map[string]bool) bool {
	if numberHyphen.MatchString(previous) {
		return true
	}
	heads := wordPattern.FindAllString(strings.ToLower(previous), -1)
	tail := wordPattern.FindString(strings.ToLower(next))
	if len(heads) == 0 || tail == "" {
		return false
	}
	head := heads[len(heads)-1]
	return !words[head+tail] && (words[head+"-"+tail] || slices.Contains(brokenCompounds, head+"-"+tail))
}

func split(text string) []string {
	var parts []string
	for utf8.RuneCountInString(text) > maxPassageRunes {
		limit := len(string([]rune(text)[:maxPassageRunes+1]))
		cut := 0
		if end := lastSentenceEnd(text[:limit]); end > 0 {
			cut = end
		} else if space := strings.LastIndex(text[:limit], " "); space > 0 {
			cut = space + 1
		} else {
			cut = len(string([]rune(text)[:maxPassageRunes]))
		}
		parts = append(parts, strings.TrimSpace(text[:cut]))
		text = strings.TrimSpace(text[cut:])
	}
	if text != "" {
		parts = append(parts, text)
	}
	return parts
}

func lastSentenceEnd(text string) int {
	last, previous := 0, 0
	for _, found := range sentenceEnd.FindAllStringIndex(text, -1) {
		if endsASentence(text[previous:found[1]]) {
			last = found[1]
		}
		previous = found[1]
	}
	return last
}

func endsASentence(sentence string) bool {
	return len(strings.Fields(sentence)) > maxRunInWords && !strings.HasSuffix(sentence, "ft. ") && !titleCaseTail.MatchString(sentence)
}
