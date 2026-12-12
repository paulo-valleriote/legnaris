package main

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func fixtureText(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("testdata/fixture.txt")
	require.NoError(t, err)
	return string(raw)
}

func TestParseReadsSRDTablesAndStatBlocks(t *testing.T) {
	t.Run("Happy path: the fixture yields the XP, PB and budget tables", func(t *testing.T) {
		doc, err := Parse(fixtureText(t))
		require.NoError(t, err)
		assert.Len(t, doc.XPByCR, 34)
		assert.Len(t, doc.PBByCR, 8)
		assert.Len(t, doc.Budgets, 20)
		assert.Equal(t, XPRow{CR: "30", XP: 155000}, doc.XPByCR[len(doc.XPByCR)-1])
		assert.Equal(t, BudgetRow{Level: 4, Low: 250, Moderate: 375, High: 500}, doc.Budgets[3])
	})

	t.Run("Happy path: the Bearded Devil block gives one CR 3 band with its AC, HP, attack and hit", func(t *testing.T) {
		doc, err := Parse(fixtureText(t))
		require.NoError(t, err)
		require.Len(t, doc.Bands, 1)
		band := doc.Bands[0]
		assert.Equal(t, "3", band.CR)
		assert.Equal(t, 1, band.Samples)
		assert.Equal(t, "single", band.Method)
		assert.Equal(t, Range{Lo: 13, Mid: 13, Hi: 13}, band.AC)
		assert.Equal(t, Range{Lo: 58, Mid: 58, Hi: 58}, band.HP)
		require.NotNil(t, band.Attack)
		assert.Equal(t, Range{Lo: 5, Mid: 5, Hi: 5}, *band.Attack)
		require.NotNil(t, band.HitDamage)
		assert.Equal(t, Range{Lo: 8, Mid: 8, Hi: 8}, *band.HitDamage)
	})

	t.Run("Happy path: the source fingerprint is read from the header", func(t *testing.T) {
		doc, err := Parse(fixtureText(t))
		require.NoError(t, err)
		assert.Equal(t, "8974902d109d6e63672d7c490bde9ccf052410503d9cfa768237154fbc5e3d87", doc.SourceSHA256)
		assert.Equal(t, 364, doc.Pages)
	})
}

func TestParseRejectsIncompleteSRDText(t *testing.T) {
	t.Run("Error: text without the source header is rejected", func(t *testing.T) {
		_, err := Parse("Experience Points by Challenge Rating\n")
		assert.Error(t, err)
	})

	t.Run("Error: text without the XP table is rejected", func(t *testing.T) {
		text := strings.Replace(fixtureText(t), "Experience Points by Challenge Rating", "Experience table", 1)
		_, err := Parse(text)
		assert.Error(t, err)
	})
}

func TestBandRangesUseQuartilesAndRanges(t *testing.T) {
	t.Run("Happy path: five samples use linear quartiles rounded outward", func(t *testing.T) {
		got := rangeOf([]float64{1, 2, 3, 4, 5}, "quartiles")
		assert.Equal(t, Range{Lo: 2, Mid: 3, Hi: 4}, got)
	})

	t.Run("Edge: two or three samples use the observed minimum and maximum", func(t *testing.T) {
		got := rangeOf([]float64{170, 178}, methodFor(2))
		assert.Equal(t, Range{Lo: 170, Mid: 174, Hi: 178}, got)
	})

	t.Run("Edge: a single sample is a point band", func(t *testing.T) {
		got := rangeOf([]float64{697}, methodFor(1))
		assert.Equal(t, Range{Lo: 697, Mid: 697, Hi: 697}, got)
	})
}

func TestReadBlocksAcceptsDragonCRAndFlatAndSplitHits(t *testing.T) {
	text := strings.Join([]string{
		"Gold Dragon Wyrmling",
		"Large Dragon, Lawful Good",
		"AC 17 (Natural Armor)",
		"HP 60 (8d10 + 16)",
		"CR 3 (700 XP; PB +2)",
		"Actions",
		"Bite. Melee Attack Roll: +6, reach 5 ft. Hit: 11",
		"(2d10 + 4) Piercing damage.",
		"Rat",
		"Tiny Beast, Unaligned",
		"AC 10",
		"HP 1 (1d4 - 1)",
		"CR 0 (XP 10; PB +2)",
		"Actions",
		"Bite. Melee Attack Roll: +0, reach 5 ft. Hit: 1 Piercing damage.",
	}, "\n")

	blocks := readBlocks(strings.Split(text, "\n"))
	require.Len(t, blocks, 2)

	t.Run("Happy path: a dragon CR written as 700 XP reads the block", func(t *testing.T) {
		dragon := blocks[0]
		assert.Equal(t, "3", dragon.cr)
		assert.Equal(t, 17, dragon.ac)
		assert.Equal(t, 60, dragon.hp)
		assert.Equal(t, 6, dragon.attack)
		assert.Equal(t, 11, dragon.hit)
	})

	t.Run("Edge: a flat damage hit with no dice reads the damage", func(t *testing.T) {
		rat := blocks[1]
		assert.Equal(t, "0", rat.cr)
		assert.Equal(t, 1, rat.hit)
	})
}
