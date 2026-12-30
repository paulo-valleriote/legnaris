package levelup

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"legnaris/backend/internal/sheet/catalog"
	"legnaris/backend/shared/maputils"
)

const (
	listFeatures  = "features"
	listSpells    = "spells"
	listResources = "resources"
)

type record struct {
	id     string
	fields map[string]any
}

type state struct {
	data      map[string]any
	scores    map[string]int
	records   map[string]map[string]record
	positions map[string]float64
}

func readState(data map[string]any) state {
	s := state{data: data, scores: map[string]int{}, records: map[string]map[string]record{}, positions: map[string]float64{}}
	for _, ability := range abilityIDs {
		s.scores[ability] = s.integer("abilities", ability, "score")
	}
	for _, list := range []string{listFeatures, listSpells, listResources} {
		s.records[list] = map[string]record{}
		rows, _ := s.value(list, "list").(map[string]any)
		for _, id := range sortedKeys(rows) {
			fields, ok := rows[id].(map[string]any)
			if !ok {
				continue
			}
			position, _ := maputils.ToFloat64(fields["position"])
			s.positions[list] = math.Max(s.positions[list], position)
			name, _ := fields["name"].(string)
			s.records[list][normalize(name)] = record{id: id, fields: maps.Clone(fields)}
		}
	}
	return s
}

func (s state) value(path ...string) any {
	var node any = s.data
	for _, key := range path {
		group, ok := node.(map[string]any)
		if !ok {
			return nil
		}
		node = group[key]
	}
	return node
}

func (s state) text(path ...string) string {
	text, _ := s.value(path...).(string)
	return strings.TrimSpace(text)
}

func (s state) number(path ...string) float64 {
	number, _ := maputils.ToFloat64(s.value(path...))
	return number
}

func (s state) integer(path ...string) int {
	return int(s.number(path...))
}

func (s state) level() (int, bool) {
	level, ok := maputils.ToFloat64(s.value("identity", "level"))
	return int(level), ok && level == math.Trunc(level)
}

func (s state) copyScores() map[string]int {
	return maps.Clone(s.scores)
}

func (s state) has(list, name string) bool {
	_, ok := s.records[list][normalize(name)]
	return ok
}

func (s state) multiclass() bool {
	for _, size := range []string{"d6", "d8", "d10", "d12"} {
		if s.number("hitDice", size, "extra") > 0 {
			return true
		}
	}
	text := strings.ReplaceAll(strings.ToLower(s.text("identity", "class")), " and ", "/")
	parts := strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune("/,+&|", r) })
	return len(parts) > 1
}

func (b *builder) addRecord(list, name string, fields map[string]any) {
	key := normalize(name)
	if existing, ok := b.sheet.records[list][key]; ok {
		if prepared, set := fields["prepared"]; set && prepared == 1 {
			b.update(list, existing, "prepared", 1)
		}
		return
	}
	added := record{id: b.recordID(list, key), fields: fields}
	b.sheet.positions[list]++
	fields["name"] = name
	fields["position"] = b.sheet.positions[list]
	b.sheet.records[list][key] = added
	b.set(maps.Clone(fields), list, "list", added.id)
}

func (b *builder) recordID(list, key string) string {
	for salt := 0; ; salt++ {
		sum := sha256.Sum256([]byte(strings.Join([]string{list, key, strconv.Itoa(b.plan.To), strconv.Itoa(salt)}, "\x00")))
		id := "r" + hex.EncodeToString(sum[:16])
		if b.sheet.value(list, "list", id) == nil {
			return id
		}
	}
}

func (b *builder) update(list string, target record, field string, value any) {
	target.fields[field] = value
	b.set(value, list, "list", target.id, field)
}

func (b *builder) feature(name, source string) {
	b.gain("feature", name, 0, 0)
	b.addRecord(listFeatures, name, map[string]any{"source": source, "text": ""})
}

func (b *builder) featureAgain(name, source string) {
	unused := name
	for copyNumber := 2; b.sheet.has(listFeatures, unused); copyNumber++ {
		unused = name + " (" + strconv.Itoa(copyNumber) + ")"
	}
	b.feature(unused, source)
}

func (b *builder) spell(spell catalog.Spell, prepared int) {
	b.addRecord(listSpells, spell.Name, map[string]any{
		"level": spell.Level, "prepared": prepared, "concentration": flag(spell.Concentration),
		"ritual": flag(spell.Ritual), "notes": "",
	})
}

func flag(value bool) int {
	if value {
		return 1
	}
	return 0
}

func normalize(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func sortedKeys[V any](values map[string]V) []string {
	return slices.Sorted(maps.Keys(values))
}
