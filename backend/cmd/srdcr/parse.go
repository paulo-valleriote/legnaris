package main

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const minBandSamples = 4

type Document struct {
	SourceSHA256 string
	Pages        int
	XPByCR       []XPRow
	PBByCR       []PBRow
	Budgets      []BudgetRow
	Bands        []Band
}

type XPRow struct {
	CR string `json:"cr"`
	XP int    `json:"xp"`
}

type PBRow struct {
	From int `json:"from"`
	To   int `json:"to"`
	PB   int `json:"pb"`
}

type BudgetRow struct {
	Level    int `json:"level"`
	Low      int `json:"low"`
	Moderate int `json:"moderate"`
	High     int `json:"high"`
}

type Range struct {
	Lo  int `json:"lo"`
	Mid int `json:"mid"`
	Hi  int `json:"hi"`
}

type Band struct {
	CR         string   `json:"cr"`
	Samples    int      `json:"samples"`
	OwnSamples int      `json:"own_samples"`
	PooledFrom []string `json:"pooled_from,omitempty"`
	Method     string   `json:"method"`
	AC         Range    `json:"ac"`
	HP         Range    `json:"hp"`
	Attack     *Range   `json:"attack_bonus"`
	HitDamage  *Range   `json:"hit_damage"`
}

type block struct {
	name   string
	cr     string
	ac     int
	hp     int
	attack int
	hit    int
	hasAtk bool
	hasHit bool
}

var (
	crLine      = regexp.MustCompile(`^CR (\S+) \((?:XP ([\d,]+)|([\d,]+) XP)(?:, or [\d,]+ in lair)?; PB \+(\d+)\)`)
	acLine      = regexp.MustCompile(`^AC (\d+)\b`)
	hpLine      = regexp.MustCompile(`^HP (\d+)\b`)
	typeLine    = regexp.MustCompile(`^(Tiny|Small|Medium|Large|Huge|Gargantuan)\b`)
	attackLine  = regexp.MustCompile(`(?:Melee|Ranged)(?: Spell)? Attack Roll: ([+-]\d+)`)
	hitLine     = regexp.MustCompile(`Hit: (\d+)\b`)
	xpRow       = regexp.MustCompile(`^(\S+) ([\d,]+)(?: or [\d,]+)? (\S+) ([\d,]+)$`)
	budgetRow   = regexp.MustCompile(`^(\d+) ([\d,]+) ([\d,]+) ([\d,]+)$`)
	pbRow       = regexp.MustCompile(`^(\d+)–(\d+) \+(\d+) (\d+)–(\d+) \+(\d+)$`)
	validCRText = map[string]bool{"0": true, "1/8": true, "1/4": true, "1/2": true}
)

func init() {
	for n := 1; n <= 30; n++ {
		validCRText[strconv.Itoa(n)] = true
	}
}

func Parse(text string) (Document, error) {
	lines := strings.Split(strings.ReplaceAll(text, "−", "-"), "\n")
	doc := Document{}
	if err := doc.readHeader(lines); err != nil {
		return Document{}, err
	}
	if err := doc.readXP(lines); err != nil {
		return Document{}, err
	}
	if err := doc.readPB(lines); err != nil {
		return Document{}, err
	}
	if err := doc.readBudgets(lines); err != nil {
		return Document{}, err
	}
	doc.Bands = bandsFrom(readBlocks(lines))
	return doc, nil
}

var sourceHeader = regexp.MustCompile(`^=====SOURCE sha256 ([0-9a-f]{64}) pages (\d+)=====$`)

func (doc *Document) readHeader(lines []string) error {
	if len(lines) == 0 {
		return fmt.Errorf("empty SRD text")
	}
	match := sourceHeader.FindStringSubmatch(strings.TrimSpace(lines[0]))
	if match == nil {
		return fmt.Errorf("missing SRD source header on the first line")
	}
	doc.SourceSHA256 = match[1]
	pages, err := strconv.Atoi(match[2])
	if err != nil {
		return fmt.Errorf("bad page count: %w", err)
	}
	doc.Pages = pages
	return nil
}

func (doc *Document) readXP(lines []string) error {
	start := indexOf(lines, "Experience Points by Challenge Rating")
	if start < 0 {
		return fmt.Errorf("XP table heading not found")
	}
	rows := map[string]int{}
	for _, raw := range lines[start+1:] {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "Proficiency Bonus") {
			break
		}
		match := xpRow.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		for _, pair := range [][2]string{{match[1], match[2]}, {match[3], match[4]}} {
			xp, err := parseInt(pair[1])
			if err != nil {
				return err
			}
			rows[pair[0]] = xp
		}
	}
	if len(rows) != 34 {
		return fmt.Errorf("XP table has %d rows, want 34", len(rows))
	}
	for cr := range rows {
		if !validCRText[cr] && cr != "0" {
			return fmt.Errorf("XP table has invalid CR %q", cr)
		}
	}
	keys := make([]string, 0, len(rows))
	for cr := range rows {
		keys = append(keys, cr)
	}
	sort.Slice(keys, func(i, j int) bool { return crValue(keys[i]) < crValue(keys[j]) })
	for _, cr := range keys {
		doc.XPByCR = append(doc.XPByCR, XPRow{CR: cr, XP: rows[cr]})
	}
	return nil
}

func (doc *Document) readPB(lines []string) error {
	start := indexOf(lines, "Proficiency Bonus by Challenge Rating")
	if start < 0 {
		return fmt.Errorf("PB table heading not found")
	}
	for _, raw := range lines[start+1:] {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "Traits") {
			break
		}
		match := pbRow.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		for _, pair := range [][3]string{{match[1], match[2], match[3]}, {match[4], match[5], match[6]}} {
			from, err := parseInt(pair[0])
			if err != nil {
				return err
			}
			to, err := parseInt(pair[1])
			if err != nil {
				return err
			}
			pb, err := parseInt(pair[2])
			if err != nil {
				return err
			}
			doc.PBByCR = append(doc.PBByCR, PBRow{From: from, To: to, PB: pb})
		}
	}
	if len(doc.PBByCR) != 8 {
		return fmt.Errorf("PB table has %d ranges, want 8", len(doc.PBByCR))
	}
	return nil
}

func (doc *Document) readBudgets(lines []string) error {
	start := indexOf(lines, "XP Budget per Character")
	if start < 0 {
		return fmt.Errorf("XP budget heading not found")
	}
	for _, raw := range lines[start+1:] {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "Step 3") {
			break
		}
		match := budgetRow.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		var row BudgetRow
		var err error
		if row.Level, err = parseInt(match[1]); err != nil {
			return err
		}
		if row.Low, err = parseInt(match[2]); err != nil {
			return err
		}
		if row.Moderate, err = parseInt(match[3]); err != nil {
			return err
		}
		if row.High, err = parseInt(match[4]); err != nil {
			return err
		}
		doc.Budgets = append(doc.Budgets, row)
	}
	if len(doc.Budgets) != 20 {
		return fmt.Errorf("XP budget table has %d rows, want 20", len(doc.Budgets))
	}
	return nil
}

func readBlocks(lines []string) []block {
	var blocks []block
	for i, raw := range lines {
		match := crLine.FindStringSubmatch(strings.TrimSpace(raw))
		if match == nil || !validCRText[match[1]] {
			continue
		}
		b := block{cr: match[1], ac: -1, hp: -1}
		readHeader(lines, i, &b)
		readAttacks(lines, i, &b)
		if b.name == "" || b.ac < 0 || b.hp < 0 {
			continue
		}
		blocks = append(blocks, b)
	}
	return blocks
}

func readHeader(lines []string, crIndex int, b *block) {
	for j := crIndex - 1; j >= 0 && j > crIndex-25; j-- {
		s := strings.TrimSpace(lines[j])
		if b.ac < 0 {
			if m := acLine.FindStringSubmatch(s); m != nil {
				b.ac, _ = strconv.Atoi(m[1])
			}
		}
		if b.hp < 0 {
			if m := hpLine.FindStringSubmatch(s); m != nil {
				b.hp, _ = strconv.Atoi(m[1])
			}
		}
		if typeLine.MatchString(s) {
			b.name = nameAbove(lines, j)
			return
		}
	}
}

func nameAbove(lines []string, typeIndex int) string {
	k := typeIndex - 1
	for k >= 0 && (strings.TrimSpace(lines[k]) == "" || strings.HasPrefix(lines[k], "=====")) {
		k--
	}
	if k < 0 {
		return ""
	}
	return strings.TrimSpace(lines[k])
}

func readAttacks(lines []string, crIndex int, b *block) {
	for j := crIndex + 1; j < len(lines) && j < crIndex+200; j++ {
		s := lines[j]
		if crLine.MatchString(strings.TrimSpace(s)) {
			return
		}
		if strings.HasSuffix(strings.TrimSpace(s), ":") && j+1 < len(lines) {
			s = s + " " + lines[j+1]
		}
		if m := attackLine.FindStringSubmatch(s); m != nil {
			v, _ := strconv.Atoi(m[1])
			if !b.hasAtk || v > b.attack {
				b.attack = v
			}
			b.hasAtk = true
		}
		if m := hitLine.FindStringSubmatch(s); m != nil {
			v, _ := strconv.Atoi(m[1])
			if !b.hasHit || v > b.hit {
				b.hit = v
			}
			b.hasHit = true
		}
	}
}

func bandsFrom(blocks []block) []Band {
	byCR := map[string][]block{}
	for _, b := range blocks {
		byCR[b.cr] = append(byCR[b.cr], b)
	}
	crs := make([]string, 0, len(byCR))
	for cr := range byCR {
		crs = append(crs, cr)
	}
	sort.Slice(crs, func(i, j int) bool { return crValue(crs[i]) < crValue(crs[j]) })
	bands := make([]Band, 0, len(crs))
	for index, cr := range crs {
		own := byCR[cr]
		group, pooled := poolFor(own, index, crs, byCR)
		bands = append(bands, bandOf(cr, own, group, pooled))
	}
	return bands
}

func poolFor(own []block, index int, crs []string, byCR map[string][]block) ([]block, []string) {
	group := append([]block{}, own...)
	var from []string
	left, right := index-1, index+1
	for len(group) < minBandSamples && (left >= 0 || right < len(crs)) {
		if left >= 0 {
			group = append(group, byCR[crs[left]]...)
			from = append(from, crs[left])
			left--
		}
		if len(group) < minBandSamples && right < len(crs) {
			group = append(group, byCR[crs[right]]...)
			from = append(from, crs[right])
			right++
		}
	}
	return group, from
}

func bandOf(cr string, own, group []block, pooled []string) Band {
	var ac, hp, atk, hit []float64
	for _, b := range group {
		ac = append(ac, float64(b.ac))
		hp = append(hp, float64(b.hp))
		if b.hasAtk {
			atk = append(atk, float64(b.attack))
		}
		if b.hasHit {
			hit = append(hit, float64(b.hit))
		}
	}
	method := methodFor(len(group))
	band := Band{
		CR: cr, Samples: len(group), OwnSamples: len(own), PooledFrom: pooled, Method: method,
		AC: rangeOf(ac, method), HP: rangeOf(hp, method),
	}
	if len(atk) > 0 {
		r := rangeOf(atk, methodFor(len(atk)))
		band.Attack = &r
	}
	if len(hit) > 0 {
		r := rangeOf(hit, methodFor(len(hit)))
		band.HitDamage = &r
	}
	return band
}

func methodFor(n int) string {
	switch {
	case n == 1:
		return "single"
	case n < 4:
		return "range"
	default:
		return "quartiles"
	}
}

func rangeOf(values []float64, method string) Range {
	sort.Float64s(values)
	mid := quantile(values, 0.5)
	if method == "single" {
		return Range{Lo: int(values[0]), Mid: int(values[0]), Hi: int(values[0])}
	}
	if method == "range" {
		return Range{Lo: int(values[0]), Mid: int(math.Round(mid)), Hi: int(values[len(values)-1])}
	}
	return Range{Lo: int(math.Floor(quantile(values, 0.25))), Mid: int(math.Round(mid)), Hi: int(math.Ceil(quantile(values, 0.75)))}
}

func quantile(sorted []float64, p float64) float64 {
	if len(sorted) == 1 {
		return sorted[0]
	}
	pos := p * float64(len(sorted)-1)
	low := int(math.Floor(pos))
	high := int(math.Ceil(pos))
	frac := pos - float64(low)
	return sorted[low] + (sorted[high]-sorted[low])*frac
}

func crValue(cr string) float64 {
	if strings.Contains(cr, "/") {
		parts := strings.SplitN(cr, "/", 2)
		num, _ := strconv.ParseFloat(parts[0], 64)
		den, _ := strconv.ParseFloat(parts[1], 64)
		return num / den
	}
	value, _ := strconv.ParseFloat(cr, 64)
	return value
}

func parseInt(text string) (int, error) {
	value, err := strconv.Atoi(strings.ReplaceAll(text, ",", ""))
	if err != nil {
		return 0, fmt.Errorf("parse number %q: %w", text, err)
	}
	return value, nil
}

func indexOf(lines []string, want string) int {
	for i, line := range lines {
		if strings.TrimSpace(line) == want {
			return i
		}
	}
	return -1
}
