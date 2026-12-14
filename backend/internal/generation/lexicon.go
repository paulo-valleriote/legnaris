package generation

import (
	_ "embed"
	"encoding/json"
	"hash/fnv"
	"math/rand"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
	"legnaris/backend/internal/sheet/catalog"
	sharedjson "legnaris/backend/shared/json"
)

//go:embed data/lexicon.json
var selectionLexiconJSON []byte

type selectionLexiconFile struct {
	Classes         map[string][]string `json:"classes"`
	Species         map[string][]string `json:"species"`
	Backgrounds     map[string][]string `json:"backgrounds"`
	Subclasses      map[string][]string `json:"subclasses"`
	Hints           map[string][]string `json:"hints"`
	Themes          map[string][]string `json:"themes"`
	AccentSensitive []string            `json:"accent_sensitive"`
}

type Selection struct {
	Challenge        challengeChoice
	Class            string
	Classes          []string
	Subclass         string
	Species          string
	Background       string
	Level            int
	Themes           []string
	Seed             int64
	ClassSource      string
	SubclassSource   string
	SpeciesSource    string
	BackgroundSource string
	LevelSource      string
	Doubts           []string
	Gear             []string
}

type selectionAlias struct {
	Name            string
	Word            string
	AccentSensitive bool
	Primary         bool
}

type selectionText struct {
	plain    string
	accented string
}

type selectionLexicon struct {
	classes         []selectionAlias
	species         []selectionAlias
	backgrounds     []selectionAlias
	subclasses      []selectionAlias
	hints           []selectionAlias
	themes          []selectionAlias
	backgroundNames []string
	subclassClass   map[string]string
}

type selectionMention struct {
	Name    string
	Word    string
	At      int
	Negated bool
	Primary bool
}

const (
	selectionSourceConcept    = "concept"
	selectionSourceHint       = "hint"
	selectionSourceRandom     = "random"
	selectionSourceDefault    = "default"
	selectionSourceClamped    = "clamped"
	selectionSourceDerived    = "derived"
	selectionSourceBelowLevel = "level < 3"
	selectionSourceTransition = "transition"
)

var transitionCurrentWords = []string{"now", "hoje", "agora", "atualmente", "currently", "today", "became", "turned into", "virou", "depois", "tornou", "transformou"}

var selectionAccentSensitive = map[string]bool{}

var selectionLexiconOnce sync.Once

var selectionLexiconData selectionLexicon

var selectionNegators = map[string]bool{
	"not": true, "never": true, "without": true, selectionValueNone: true, "cannot": true,
	"cant": true, "doesnt": true, "dont": true, "isnt": true, "arent": true,
	"nao": true, "nunca": true, "nem": true, "sem": true, "odeia": true,
	"detesta": true, "recusa": true, "avesso": true, "contrario": true,
}

var selectionLevelPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?:level|lvl|nivel|nv)\s*(\d{1,2})`),
	regexp.MustCompile(`(\d{1,2})\s*(?:st|nd|rd|th)?\s*(?:level|nivel)`),
	regexp.MustCompile("(\\d{1,2})\\s*(?:\u00ba|o|\u00b0)\\s*(?:nivel)"),
}

func ReadSelection(concept string, seed int64) Selection {
	lexicon := getSelectionLexicon()
	text := newSelectionText(concept)
	if seed == 0 {
		seed = selectionHash(concept)
	}
	selection := Selection{Level: 1, Seed: seed, LevelSource: "default", ClassSource: fieldModel, SpeciesSource: fieldModel, BackgroundSource: selectionSourceRandom}
	classes, strong := selectionClassMentions(lexicon.classes, text)
	switch {
	case selectionHasTransition(text) && len(classes) >= 2:
		if class, ok := resolveClassTransition(lexicon.classes, text); ok {
			selection.Class = class
			selection.Classes = []string{class}
			selection.ClassSource = selectionSourceTransition
			selection.Doubts = append(selection.Doubts, "class transition: current "+class)
			break
		}
		selection.Classes = classes
		selection.ClassSource = fieldModel
		selection.Doubts = append(selection.Doubts, "class open: "+strings.Join(classes, ", "))
	case len(strong) >= 2:
		selection.Classes = classes
		selection.ClassSource = fieldModel
		selection.Doubts = append(selection.Doubts, "class open: "+strings.Join(classes, ", "))
	case len(strong) == 1:
		selection.Class = strong[0]
		selection.Classes = []string{strong[0]}
		selection.ClassSource = selectionSourceConcept
	case len(classes) >= 2:
		selection.Classes = classes
		selection.ClassSource = fieldModel
		selection.Doubts = append(selection.Doubts, "class open: "+strings.Join(classes, ", "))
	case len(classes) == 1:
		selection.Class = classes[0]
		selection.Classes = classes
		selection.ClassSource = selectionSourceConcept
	default:
		if hint, doubts := pickSelection(lexicon.hints, text); hint.Name != "" {
			selection.Class = hint.Name
			selection.Classes = []string{hint.Name}
			selection.ClassSource = selectionSourceHint
			selection.Doubts = append(selection.Doubts, doubts...)
		} else {
			selection.Classes = selectionClassNameList(lexicon.classes)
		}
	}
	if species, doubts := pickSelection(lexicon.species, text); species.Name != "" {
		selection.Species = species.Name
		selection.SpeciesSource = selectionSourceConcept
		selection.Doubts = append(selection.Doubts, doubts...)
	}
	if background, doubts := pickSelection(lexicon.backgrounds, text); background.Name != "" {
		selection.Background = background.Name
		selection.BackgroundSource = selectionSourceConcept
		selection.Doubts = append(selection.Doubts, doubts...)
	} else {
		selection.Background = lexicon.backgroundNames[rand.New(rand.NewSource(seed)).Intn(len(lexicon.backgroundNames))]
		selection.BackgroundSource = selectionSourceRandom
	}
	if level, ok := readSelectionLevel(text); ok {
		selection.Level = level
		selection.LevelSource = selectionSourceConcept
		if level < 1 || level > 20 {
			selection.LevelSource = selectionSourceClamped
			selection.Doubts = append(selection.Doubts, "level clamped to 1-20")
		}
	}
	subclass, source, doubts := selectSubclass(lexicon, text, selection, seed)
	selection.Subclass, selection.SubclassSource = subclass, source
	selection.Doubts = append(selection.Doubts, doubts...)
	selection.Themes = pickThemes(lexicon.themes, text)
	selection.Gear = pickConceptGear(text.plain)
	return selection
}

func getSelectionLexicon() selectionLexicon {
	selectionLexiconOnce.Do(func() {
		var file selectionLexiconFile
		if err := sharedjson.DecodeBytesStrict(selectionLexiconJSON, &file); err != nil {
			panic(err)
		}
		for _, word := range file.AccentSensitive {
			selectionAccentSensitive[normalizeSelectionText(word)] = true
		}
		classes := catalog.MustLoad().Classes
		species := catalog.MustLoadSpecies().Species
		backgrounds := catalog.MustLoadBackgrounds().Backgrounds
		subclasses := catalog.MustLoadSubclasses().Subclasses
		lexicon := selectionLexicon{subclassClass: map[string]string{}}
		for _, class := range classes {
			lexicon.classes = appendSelectionAliases(lexicon.classes, class.Name, file.Classes[class.Name])
		}
		for _, species := range species {
			lexicon.species = appendSelectionAliases(lexicon.species, species.Name, file.Species[species.Name])
		}
		for _, background := range backgrounds {
			lexicon.backgroundNames = append(lexicon.backgroundNames, background.Name)
			lexicon.backgrounds = appendSelectionAliases(lexicon.backgrounds, background.Name, file.Backgrounds[background.Name])
		}
		for _, subclass := range subclasses {
			lexicon.subclassClass[subclass.Name] = classByID(classes, subclass.ClassID)
			lexicon.subclasses = appendSelectionAliases(lexicon.subclasses, subclass.Name, file.Subclasses[subclass.Name])
		}
		for name, words := range file.Hints {
			lexicon.hints = appendSelectionAliases(lexicon.hints, name, words)
		}
		for _, tag := range catalog.TagVocabulary() {
			if tag.Axis != "theme" || tag.ID == "common" {
				continue
			}
			lexicon.themes = appendSelectionAliases(lexicon.themes, tag.ID, file.Themes[tag.ID])
		}
		selectionLexiconData = lexicon
	})
	return selectionLexiconData
}

func classByID(classes []catalog.Class, id string) string {
	for _, class := range classes {
		if class.ID == id {
			return class.Name
		}
	}
	return ""
}

func appendSelectionAliases(list []selectionAlias, name string, words []string) []selectionAlias {
	seen := make(map[string]bool, len(words)*2)
	position := 0
	add := func(word string, accentSensitive bool) {
		if word == "" {
			return
		}
		key := word
		if accentSensitive {
			key = "accent:" + key
		}
		if seen[key] {
			return
		}
		seen[key] = true
		list = append(list, selectionAlias{Name: name, Word: word, AccentSensitive: accentSensitive, Primary: position < 3})
		position++
	}
	for _, word := range words {
		word = normalizeSelectionText(word)
		if word == "" {
			continue
		}
		if selectionAccentSensitive[word] {
			add(word, true)
			if !strings.HasSuffix(word, "s") {
				add(word+"s", true)
			}
			continue
		}
		plain := unaccentSelectionText(word)
		add(plain, false)
		if !strings.HasSuffix(word, "s") {
			add(plain+"s", false)
		}
	}
	return list
}

func normalizeSelectionText(value string) string {
	return strings.ToLower(norm.NFC.String(value))
}

func newSelectionText(value string) selectionText {
	accented := normalizeSelectionText(value)
	return selectionText{plain: unaccentSelectionText(accented), accented: accented}
}

func (text selectionText) value(alias selectionAlias) string {
	if alias.AccentSensitive {
		return text.accented
	}
	return text.plain
}

func unaccentSelectionText(value string) string {
	var builder strings.Builder
	for _, char := range norm.NFD.String(value) {
		if unicode.Is(unicode.Mn, char) {
			continue
		}
		builder.WriteRune(char)
	}
	return builder.String()
}

func selectionClassMentions(aliases []selectionAlias, text selectionText) ([]string, []string) {
	mentions := findSelectionMentions(aliases, text)
	sort.SliceStable(mentions, func(i, j int) bool {
		if mentions[i].At == mentions[j].At {
			return len(mentions[i].Word) > len(mentions[j].Word)
		}
		return mentions[i].At < mentions[j].At
	})
	seen := map[string]bool{}
	seenStrong := map[string]bool{}
	all := make([]string, 0, len(mentions))
	strong := make([]string, 0, len(mentions))
	for _, mention := range mentions {
		if mention.Negated {
			continue
		}
		if !seen[mention.Name] {
			seen[mention.Name] = true
			all = append(all, mention.Name)
		}
		if mention.Primary && !seenStrong[mention.Name] {
			seenStrong[mention.Name] = true
			strong = append(strong, mention.Name)
		}
	}
	return all, strong
}

func selectionHasTransition(text selectionText) bool {
	for _, marker := range []string{
		"comecou", "virou", "depois", "former", "formerly", "used to", "later became",
		"turned into", "started as", "ex-",
	} {
		if strings.Contains(text.plain, marker) {
			return true
		}
	}
	return len(transitionMarkers(text.plain)) > 0
}

type transitionMention struct {
	name string
	at   int
	end  int
}

func resolveClassTransition(aliases []selectionAlias, text selectionText) (string, bool) {
	value := text.plain
	markers := transitionMarkers(value)
	var mentions []transitionMention
	for _, alias := range aliases {
		for _, at := range findSelectionWord(value, alias.Word) {
			if selectionNegated(value, at) {
				continue
			}
			mentions = append(mentions, transitionMention{name: alias.Name, at: at, end: at + len(alias.Word)})
		}
	}
	sort.SliceStable(mentions, func(i, j int) bool { return mentions[i].at < mentions[j].at })
	current := map[string]bool{}
	last := -1
	for index, mention := range mentions {
		chained := last >= 0 && mentions[last].end <= mention.at && transitionChainAllowed(value[mentions[last].end:mention.at])
		if chained || transitionMarkedBefore(value, markers, mention.at) {
			current[mention.name] = true
			last = index
		}
	}
	if len(current) != 1 {
		return "", false
	}
	for name := range current {
		return name, true
	}
	return "", false
}

func transitionChainAllowed(gap string) bool {
	if strings.ContainsAny(gap, ".;!?:") {
		return false
	}
	for _, token := range strings.FieldsFunc(gap, func(char rune) bool { return !unicode.IsLetter(char) }) {
		if !transitionArticles[token] && !transitionConjunctions[token] {
			return false
		}
	}
	return true
}

var transitionConjunctions = map[string]bool{"or": true, "ou": true, "and": true, "e": true}

type transitionMarker struct {
	end  int
	word string
}

var transitionArticles = map[string]bool{
	"a": true, "an": true, "the": true, "um": true, "uma": true, "uns": true, "umas": true,
	"o": true, "os": true, "as": true,
}

func transitionMarkers(value string) []transitionMarker {
	var markers []transitionMarker
	for _, word := range transitionCurrentWords {
		for _, at := range findSelectionWord(value, word) {
			markers = append(markers, transitionMarker{end: at + len(word), word: word})
		}
	}
	return markers
}

func transitionMarkedBefore(value string, markers []transitionMarker, at int) bool {
	for _, marker := range markers {
		if marker.end > at {
			continue
		}
		gap := value[marker.end:at]
		if strings.ContainsAny(gap, ".,;!?:") {
			continue
		}
		if transitionGapAllowed(marker.word, gap) {
			return true
		}
	}
	return false
}

func transitionGapAllowed(word, gap string) bool {
	for _, token := range strings.FieldsFunc(gap, func(char rune) bool { return !unicode.IsLetter(char) }) {
		if transitionArticles[token] {
			continue
		}
		if token == "e" && (word == "hoje" || word == "agora") {
			continue
		}
		return false
	}
	return true
}

func selectionClassNameList(aliases []selectionAlias) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(aliases))
	for _, alias := range aliases {
		if seen[alias.Name] {
			continue
		}
		seen[alias.Name] = true
		out = append(out, alias.Name)
	}
	return out
}

func pickSelection(aliases []selectionAlias, text selectionText) (selectionMention, []string) {
	mentions := findSelectionMentions(aliases, text)
	sort.SliceStable(mentions, func(i, j int) bool {
		if mentions[i].At == mentions[j].At {
			return len(mentions[i].Word) > len(mentions[j].Word)
		}
		return mentions[i].At < mentions[j].At
	})
	var chosen selectionMention
	found := false
	others := map[string]bool{}
	for _, mention := range mentions {
		if mention.Negated {
			continue
		}
		if !found {
			chosen = mention
			found = true
			continue
		}
		if mention.Name != chosen.Name {
			others[mention.Name] = true
		}
	}
	if !found {
		return selectionMention{}, nil
	}
	doubts := make([]string, 0, len(others))
	for name := range others {
		doubts = append(doubts, "also mentioned: "+name)
	}
	sort.Strings(doubts)
	return chosen, doubts
}

func findSelectionMentions(aliases []selectionAlias, text selectionText) []selectionMention {
	var mentions []selectionMention
	for _, alias := range aliases {
		value := text.value(alias)
		for _, at := range findSelectionWord(value, alias.Word) {
			mentions = append(mentions, selectionMention{
				Name:    alias.Name,
				Word:    alias.Word,
				At:      at,
				Negated: selectionNegated(value, at),
				Primary: alias.Primary,
			})
		}
	}
	return mentions
}

func findSelectionWord(text, word string) []int {
	var positions []int
	offset := 0
	for {
		index := strings.Index(text[offset:], word)
		if index < 0 {
			return positions
		}
		start := offset + index
		end := start + len(word)
		if selectionBoundary(text, start, end) {
			positions = append(positions, start)
		}
		offset = end
	}
}

func selectionBoundary(text string, start, end int) bool {
	if start > 0 {
		char, _ := utf8.DecodeLastRuneInString(text[:start])
		if unicode.IsLetter(char) || unicode.IsDigit(char) {
			return false
		}
	}
	if end < len(text) {
		char, _ := utf8.DecodeRuneInString(text[end:])
		if unicode.IsLetter(char) || unicode.IsDigit(char) {
			return false
		}
	}
	return true
}

func selectionNegated(text string, start int) bool {
	clauseStart := strings.LastIndexAny(text[:start], ".,;!?:")
	prefix := text[clauseStart+1 : start]
	words := strings.FieldsFunc(prefix, func(char rune) bool {
		return !unicode.IsLetter(char) && !unicode.IsDigit(char)
	})
	if len(words) > 4 {
		words = words[len(words)-4:]
	}
	for _, word := range words {
		if selectionNegators[unaccentSelectionText(word)] {
			return true
		}
	}
	return false
}

func readSelectionLevel(text selectionText) (int, bool) {
	best := -1
	value := 0
	for _, pattern := range selectionLevelPatterns {
		match := pattern.FindStringSubmatchIndex(text.plain)
		if match == nil || (best >= 0 && match[0] >= best) {
			continue
		}
		parsed, err := strconv.Atoi(text.plain[match[2]:match[3]])
		if err != nil {
			continue
		}
		best = match[0]
		value = parsed
	}
	if best < 0 {
		return 0, false
	}
	if value < 1 {
		value = 1
	}
	if value > 20 {
		value = 20
	}
	return value, true
}

func selectSubclass(lexicon selectionLexicon, text selectionText, selection Selection, seed int64) (string, string, []string) {
	explicit, doubts := pickSelection(lexicon.subclasses, text)
	if selection.Class == "" {
		if explicit.Name != "" {
			doubts = append(doubts, "subclass ignored without a class")
		}
		return "", fieldModel, doubts
	}
	if selection.Level < 3 {
		if explicit.Name != "" {
			doubts = append(doubts, "subclass ignored below level 3")
		}
		return "", selectionSourceBelowLevel, doubts
	}
	if explicit.Name != "" {
		if lexicon.subclassClass[explicit.Name] == selection.Class {
			return explicit.Name, selectionSourceConcept, doubts
		}
		doubts = append(doubts, "subclass does not belong to the selected class")
	}
	var candidates []string
	for name, class := range lexicon.subclassClass {
		if class == selection.Class {
			candidates = append(candidates, name)
		}
	}
	if len(candidates) == 0 {
		return "", fieldModel, doubts
	}
	sort.Strings(candidates)
	return candidates[rand.New(rand.NewSource(seed)).Intn(len(candidates))], selectionSourceDerived, doubts
}

func pickThemes(aliases []selectionAlias, text selectionText) []string {
	mentions := findSelectionMentions(aliases, text)
	sort.SliceStable(mentions, func(i, j int) bool { return mentions[i].At < mentions[j].At })
	seen := map[string]bool{}
	var themes []string
	for _, mention := range mentions {
		if mention.Negated || seen[mention.Name] {
			continue
		}
		seen[mention.Name] = true
		themes = append(themes, mention.Name)
	}
	return themes
}

func selectionHash(value string) int64 {
	hash := fnv.New64a()
	_, _ = hash.Write([]byte(value))
	return int64(hash.Sum64())
}

func applySelection(values map[string]any, selection Selection) {
	if selection.Class == "" && selection.Species == "" && selection.Background == "" && selection.Level == 0 {
		return
	}
	identity, ok := values["identity"].(map[string]any)
	if !ok {
		return
	}
	setSelectionText(identity, "class", selection.Class)
	setSelectionText(identity, "species", selection.Species)
	setSelectionText(identity, "background", selection.Background)
	if _, ok := identity["level"]; ok && selection.Level > 0 {
		identity["level"] = json.Number(strconv.Itoa(selection.Level))
	}
	applySelectionSubclass(identity, selection)
}

func setSelectionText(identity map[string]any, key, value string) {
	if value == "" {
		return
	}
	if _, ok := identity[key]; ok {
		identity[key] = value
	}
}

func applySelectionSubclass(identity map[string]any, selection Selection) {
	if selection.Class == "" {
		return
	}
	if _, ok := identity["subclass"]; !ok {
		return
	}
	if selection.Level < 3 {
		identity["subclass"] = ""
		return
	}
	if selection.Subclass != "" {
		identity["subclass"] = selection.Subclass
	}
}
