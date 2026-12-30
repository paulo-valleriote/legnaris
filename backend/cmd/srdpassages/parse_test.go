package main

import (
	"strings"
	"testing"

	"legnaris/backend/internal/rules"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const document = `=====SOURCE sha256 abc123 pages 3=====
Barbarian Class Features
Level 1: Rage
You can rage. A power-
B rEakinG your oatH
Not part of the feature.
and adopt another one.
ful rage.
Barbarian Features
1 +2 Rage 2
20 +6 Primal Champion 6
It lasts a while.
=====PAGE 1=====
2 System Reference Document 5.2.1
Barbarian Subclass:
Path of the Berserker
Level 3: Frenzy
You frenzy.
Bard
Core Bard Traits
Eldritch Invocation Options
Devil’s Sight
You see.
Warlock Spell List
Metamagic Options
Careful Spell
Cost: 1 Sorcery Point
Sorcerer Spell List
Feat Descriptions
Origin Feats
Alert
Origin Feat
You are alert.
General Feats
Not part of any feat.
Equipment
Spell Descriptions
Acid S plASh
Evocation Cantrip (Wizard)
A bubble.
Rules Glossary
`

func testEntries() []rules.Entry {
	return []rules.Entry{
		{Kind: rules.KindClassFeature, ID: "class_feature/barbarian/rage", Name: "Rage", ClassName: "Barbarian"},
		{Kind: rules.KindClassFeature, ID: "class_feature/barbarian/subclass_feature", Name: "Subclass feature", ClassName: "Barbarian"},
		{Kind: rules.KindSubclassFeature, ID: "subclass_feature/berserker/frenzy", Name: "Frenzy", ClassName: "Barbarian"},
		{Kind: rules.KindInvocation, ID: "invocation/devils_sight", Name: "Devil's Sight"},
		{Kind: rules.KindMetamagic, ID: "metamagic/careful_spell", Name: "Careful Spell"},
		{Kind: rules.KindFeat, ID: "feat/alert", Name: "Alert"},
		{Kind: rules.KindSpell, ID: "spell/acid_splash", Name: "Acid Splash"},
		{Kind: rules.KindSpell, ID: "spell/aid", Name: "Aid"},
	}
}

func TestParse(t *testing.T) {
	corpus, err := Parse(document, testEntries())
	require.NoError(t, err)
	texts := map[string]string{}
	pages := map[string]int{}
	for _, passage := range corpus.Passages {
		texts[passage.ID] = passage.Text
		pages[passage.ID] = passage.Page
	}

	t.Run("Happy path: each kind is cut at its own headings", func(t *testing.T) {
		assert.Equal(t, "abc123", corpus.SourceSHA)
		assert.Equal(t, "You can rage. A powerful rage. It lasts a while.", texts["class_feature/barbarian/rage"])
		assert.Equal(t, "You frenzy.", texts["subclass_feature/berserker/frenzy"])
		assert.Equal(t, "You see.", texts["invocation/devils_sight"])
		assert.Equal(t, "Cost: 1 Sorcery Point", texts["metamagic/careful_spell"])
		assert.Equal(t, "Origin Feat You are alert.", texts["feat/alert"])
		assert.Equal(t, "Evocation Cantrip (Wizard) A bubble.", texts["spell/acid_splash"])
		assert.Equal(t, 1, pages["class_feature/barbarian/rage"])
		assert.Equal(t, 2, pages["spell/acid_splash"])
	})

	t.Run("Edge: an entry without a heading is listed as missing with its reason", func(t *testing.T) {
		assert.ElementsMatch(t, []rules.Missing{
			{EntryID: "class_feature/barbarian/subclass_feature", Reason: missingTableEntry},
			{EntryID: "spell/aid", Reason: missingNoHeading},
		}, corpus.Missing)
	})

	for _, test := range []struct{ name, raw string }{
		{"Error: empty input", ""},
		{"Error: no source header", "Spell Descriptions\n"},
		{"Error: a section heading is gone", strings.Replace(document, "Rules Glossary", "", 1)},
		{"Error: a class is gone", strings.Replace(document, "Barbarian Class Features", "", 1)},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := Parse(test.raw, testEntries())
			assert.Error(t, err)
		})
	}
}

func TestParseNumbersTheParts(t *testing.T) {
	long := strings.Repeat("one two three four five six. ", 80)
	raw := strings.Replace(document, "It lasts a while.\n", long+"\nLevel 9: Rage\nIt grows.\n", 1)

	corpus, err := Parse(raw, testEntries())
	require.NoError(t, err)

	var ids []string
	for _, passage := range corpus.Passages {
		if passage.EntryID == "class_feature/barbarian/rage" {
			ids = append(ids, passage.ID)
		}
	}
	assert.Equal(t, []string{"class_feature/barbarian/rage", "class_feature/barbarian/rage#2", "class_feature/barbarian/rage#3"}, ids,
		"Edge: a long text and a second level heading are parts of one entry")
}

func TestParseFindsTheSubclassSection(t *testing.T) {
	for _, test := range []struct{ name, decoy string }{
		{"Edge: a contents line is not the section", "Barbarian Subclass: Berserker ........ 30\nLevel 3: Frenzy\nContents.\nCore Bard Traits\n"},
		{"Edge: a mention with no feature nearby is skipped", "Barbarian Subclass:\n" + strings.Repeat("Unrelated prose.\n", 45) + "Core Bard Traits\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			raw := strings.Replace(document, "Barbarian Class Features\n", test.decoy+"Barbarian Class Features\n", 1)

			corpus, err := Parse(raw, testEntries())
			require.NoError(t, err)

			var texts []string
			for _, passage := range corpus.Passages {
				if passage.Kind == rules.KindSubclassFeature {
					texts = append(texts, passage.Text)
				}
			}
			assert.Equal(t, []string{"You frenzy."}, texts)
		})
	}
}

func TestParsePage(t *testing.T) {
	raw := strings.Replace(document, "Alert\nOrigin Feat\n", "Alert\n=====PAGE 2=====\nOrigin Feat\n", 1)

	corpus, err := Parse(raw, testEntries())
	require.NoError(t, err)

	pages := map[string]int{}
	for _, passage := range corpus.Passages {
		pages[passage.ID] = passage.Page
	}
	assert.Equal(t, 2, pages["feat/alert"], "Edge: a heading at the foot of a page is cited on that page")
}

func TestSplit(t *testing.T) {
	sentence := strings.Repeat("— ", 350) + "end. "
	for _, test := range []struct {
		name      string
		text      string
		parts     int
		sentences bool
	}{
		{"Happy path: a short text is one part", "Short.", 1, false},
		{"Edge: empty text has no part", "", 0, false},
		{"Edge: exactly the limit is one part", strings.Repeat("a", maxPassageRunes), 1, false},
		{"Edge: a long text is cut at sentence ends", strings.TrimSpace(strings.Repeat(sentence, 3)), 2, true},
		{"Edge: a long text without sentences is cut at a space", strings.TrimSpace(strings.Repeat("word ", 500)), 2, false},
		{"Edge: a long word is cut at the limit", strings.Repeat("—", maxPassageRunes+1), 2, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			parts := split(test.text)
			assert.Len(t, parts, test.parts)
			if test.sentences {
				assert.True(t, strings.HasSuffix(parts[0], "."), "cut mid-sentence: %q", parts[0][len(parts[0])-20:])
			}
			for _, part := range parts {
				assert.LessOrEqual(t, len([]rune(part)), maxPassageRunes)
			}
			assert.Equal(t, strings.ReplaceAll(test.text, " ", ""), strings.ReplaceAll(strings.Join(parts, ""), " ", ""))
		})
	}
}

func TestSplitKeepsARunInHeadingWithItsText(t *testing.T) {
	first := strings.Repeat("word ", 300) + "end."
	text := first + " Interposing Hand. " + strings.Repeat("more ", 40)

	parts := split(text)

	require.Len(t, parts, 2, "Edge: a heading is not the last sentence of a part")
	assert.Equal(t, first, parts[0])
	assert.True(t, strings.HasPrefix(parts[1], "Interposing Hand. more"))
}

func TestSplitSkipsFalseSentenceEnds(t *testing.T) {
	first := strings.Repeat("word ", 300) + "end."
	for _, test := range []struct{ name, tail string }{
		{"Edge: the period of an abbreviation", " Melee Attack Roll: plus four to hit, reach 10 ft. "},
		{"Edge: a heading after an empty table cell", " 51 00 and 00 — — Familiarity. "},
		{"Edge: a title-case heading after a table with no period", " Beast Shapes 2 four 8 six Rules While Shape-Shifted. "},
	} {
		t.Run(test.name, func(t *testing.T) {
			parts := split(first + test.tail + strings.Repeat("more ", 40))

			require.Len(t, parts, 2)
			assert.Equal(t, first, parts[0])
		})
	}
}

func TestReflow(t *testing.T) {
	words := map[string]bool{"damage": true, "shape-shifts": true, "pathways": true, "path-ways": true}
	for _, test := range []struct {
		name string
		rows []string
		want string
	}{
		{"Happy path: rows are joined with a space", []string{"one", "two"}, "one two"},
		{"Edge: a word broken by a hyphen is joined", []string{"dam-", "age"}, "damage"},
		{"Edge: a compound word keeps its hyphen", []string{"shape-", "shifts"}, "shape-shifts"},
		{"Edge: a number keeps its hyphen", []string{"a 10-", "foot"}, "a 10-foot"},
		{"Edge: a listed compound keeps its hyphen", []string{"long-", "dead"}, "long-dead"},
		{"Edge: two known words that are one are joined", []string{"path-", "ways"}, "pathways"},
		{"Edge: a hyphen before a capital stays", []string{"Two-", "Weapon"}, "Two-Weapon"},
		{"Edge: a dash after a word joins the next row", []string{"word—", "more"}, "word—more"},
		{"Edge: an empty table cell stays apart", []string{"50 —", "Familiarity."}, "50 — Familiarity."},
		{"Edge: a bullet starts its own line", []string{"do:", "• this"}, "do:\n• this"},
		{"Edge: no rows", nil, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, reflow(test.rows, words))
		})
	}
}
