package generation_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/catalog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func buildCharacterFixture(t *testing.T, selection generation.Selection, name, class, species string, order []string) (map[string]any, map[string]any) {
	t.Helper()
	values, err := generation.BuildCharacter(selection, generation.CharacterOrder{
		Name: name, Class: class, Species: species, Order: order,
	})
	require.NoError(t, err)
	tmpl := fifthTemplateFixture(t, "fifth_character_v1")
	dag := fixtureDAG(t, tmpl)
	assembled, err := generation.AssembleCharacter(tmpl, dag, plan.KindCharacter, values)
	require.NoError(t, err)
	return values, assembled
}

func TestBuildCharacterFighter(t *testing.T) {
	selection := generation.Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Champion"}
	order := []string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"}
	values, assembled := buildCharacterFixture(t, selection, "Bran", "Fighter", "Human", order)

	identity := assembled["identity"].(map[string]any)
	assert.Equal(t, "Fighter", identity["class"])
	assert.Equal(t, "Champion", identity["subclass"])
	assert.Equal(t, "Human", identity["species"])
	assert.Equal(t, "Soldier", identity["background"])
	assert.InDelta(t, 5.0, identity["level"], 1e-9)

	abilities := assembled["abilities"].(map[string]any)
	strength := abilities["strength"].(map[string]any)
	assert.InDelta(t, 19.0, strength["score"], 1e-9)

	saves := assembled["saves"].(map[string]any)
	assert.InDelta(t, 1.0, saves["strength"].(map[string]any)["prof"], 1e-9)
	assert.InDelta(t, 1.0, saves["constitution"].(map[string]any)["prof"], 1e-9)
	assert.InDelta(t, 0.0, saves["dexterity"].(map[string]any)["prof"], 1e-9)

	hitDice := assembled["hitDice"].(map[string]any)["primary"].(map[string]any)
	assert.InDelta(t, 10.0, hitDice["size"], 1e-9)
	hp := assembled["combat"].(map[string]any)["hp"].(map[string]any)
	assert.InDelta(t, 10.0, hp["base"], 1e-9)
	assert.InDelta(t, 6.0, hp["perLevel"], 1e-9)

	features := assembled["features"].(map[string]any)["list"].(map[string]any)
	names := featureNames(features)
	assert.Contains(t, names, "Extra Attack")
	assert.Contains(t, names, "Improved Critical")

	attacks := assembled["attacks"].(map[string]any)["list"].(map[string]any)
	assert.Len(t, attacks, 5)
	assert.Contains(t, attackNames(attacks), "Javelin")
	assert.Contains(t, attackNames(attacks), "Spear")
	assert.Contains(t, attackNames(attacks), "Shortbow")
	assert.InDelta(t, 1.0, recordNumber(t, assembled, "attacks", "list", "Shortbow", "abilityDexterity"), 1e-9)
	assert.Contains(t, recordNotes(t, assembled, "attacks", "list", "Javelin"), "Thrown (30/120 ft)")
	inventory := assembled["inventory"].(map[string]any)["items"].(map[string]any)
	assert.NotEmpty(t, inventory)

	assert.NotNil(t, values)
}

func TestBuildCharacterWizard(t *testing.T) {
	selection := generation.Selection{Class: "Wizard", Species: "Elf", Background: "Sage", Level: 3, Subclass: "Evoker"}
	order := []string{"intelligence", "dexterity", "constitution", "wisdom", "charisma", "strength"}
	_, assembled := buildCharacterFixture(t, selection, "Iria", "Wizard", "Elf", order)

	identity := assembled["identity"].(map[string]any)
	assert.Equal(t, "Evoker", identity["subclass"])
	spellcasting := assembled["spellcasting"].(map[string]any)
	assert.InDelta(t, 1.0, spellcasting["abilityIntelligence"], 1e-9)
	assert.InDelta(t, 6.0, spellcasting["preparedLimit"], 1e-9)
	slot1 := spellcasting["slot1"].(map[string]any)
	assert.InDelta(t, 4.0, slot1["total"], 1e-9)
	slot2 := spellcasting["slot2"].(map[string]any)
	assert.InDelta(t, 2.0, slot2["total"], 1e-9)
}

func TestBuildCharacterClericHasSpellcastingAndFeatures(t *testing.T) {
	selection := generation.Selection{Class: "Cleric", Species: "Dwarf", Background: "Acolyte", Level: 3, Subclass: "Life Domain"}
	order := []string{"wisdom", "constitution", "strength", "dexterity", "charisma", "intelligence"}
	_, assembled := buildCharacterFixture(t, selection, "Dara", "Cleric", "Dwarf", order)

	spellcasting := assembled["spellcasting"].(map[string]any)
	assert.InDelta(t, 1.0, spellcasting["abilityWisdom"], 1e-9)
	assert.InDelta(t, 6.0, spellcasting["preparedLimit"], 1e-9)
	slot1 := spellcasting["slot1"].(map[string]any)
	assert.InDelta(t, 4.0, slot1["total"], 1e-9)
	features := assembled["features"].(map[string]any)["list"].(map[string]any)
	assert.NotEmpty(t, featureNames(features))
	hp := assembled["combat"].(map[string]any)["hp"].(map[string]any)
	assert.InDelta(t, 27.0, hp["max"], 1e-9)
	assert.InDelta(t, 2.0, recordNumber(t, assembled, "resources", "list", "Stonecunning", "max"), 1e-9)
	spells := assembled["spells"].(map[string]any)["list"].(map[string]any)
	levels := map[string]float64{}
	for _, raw := range spells {
		record := raw.(map[string]any)
		levels[record["name"].(string)] = numberAsFloat(record["level"])
	}
	assert.InDelta(t, 1.0, levels["Cure Wounds"], 1e-9)
	assert.InDelta(t, 2.0, levels["Aid"], 1e-9)
}

func TestCharacterOrderSchema(t *testing.T) {
	raw, err := generation.CharacterOrderSchema()
	require.NoError(t, err)
	var schema map[string]any
	require.NoError(t, json.Unmarshal(raw, &schema))
	properties := schema["properties"].(map[string]any)
	order := properties["order"].(map[string]any)
	assert.InDelta(t, 6.0, order["minItems"], 1e-9)
	assert.InDelta(t, 6.0, order["maxItems"], 1e-9)
}

func TestParseCharacterOrder(t *testing.T) {
	t.Run("Happy path: a full order", func(t *testing.T) {
		order, err := generation.ParseCharacterOrder([]byte(`{"name":"Bran","class":"Fighter","species":"Human","order":["strength","dexterity","constitution","intelligence","wisdom","charisma"]}`))
		require.NoError(t, err)
		assert.Equal(t, "Bran", order.Name)
	})
	t.Run("Error: a repeated ability", func(t *testing.T) {
		_, err := generation.ParseCharacterOrder([]byte(`{"name":"Bran","class":"Fighter","species":"Human","order":["strength","strength","constitution","intelligence","wisdom","charisma"]}`))
		require.Error(t, err)
	})
	t.Run("Error: a missing ability", func(t *testing.T) {
		_, err := generation.ParseCharacterOrder([]byte(`{"name":"Bran","class":"Fighter","species":"Human","order":["strength","dexterity","constitution","intelligence","wisdom"]}`))
		require.Error(t, err)
	})
}

func numberAsFloat(value any) float64 {
	switch number := value.(type) {
	case float64:
		return number
	case int:
		return float64(number)
	case json.Number:
		parsed, _ := number.Float64()
		return parsed
	default:
		return 0
	}
}

func featureNames(records map[string]any) []string {
	names := make([]string, 0, len(records))
	for _, raw := range records {
		if record, ok := raw.(map[string]any); ok {
			if name, ok := record["name"].(string); ok {
				names = append(names, name)
			}
		}
	}
	return names
}

func TestBuildCharacterLevel20KeepsFeatures(t *testing.T) {
	selection := generation.Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 20, Subclass: "Champion"}
	order := []string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"}
	_, assembled := buildCharacterFixture(t, selection, "Bran", "Fighter", "Human", order)
	features := assembled["features"].(map[string]any)["list"].(map[string]any)
	assert.Greater(t, len(features), 15)
	assert.LessOrEqual(t, len(features), 50)
}

func TestCharacterSheetsReviewSample(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("review", "character_sheets.txt"))
	require.NoError(t, err)
	text := string(raw)
	for _, name := range []string{"Bran", "Iria", "Dara", "Tor", "Kai", "Sora", "Nix"} {
		assert.Contains(t, text, name)
	}
	for _, line := range []string{
		"Choices to make:",
		"Skillful [Human]: Choose one skill proficiency.",
		"Divine Order [Cleric]: Choose Protector or Thaumaturge.",
		"Spellcasting [Wizard]: Choose 3 cantrips and 6 prepared spells.",
		"The spellbook must contain 13 spells at Wizard 3.",
		"Spellcasting [Sorcerer]: Choose 4 cantrips and 6 prepared spells from the class list.",
		"Spellcasting: none",
		"Saves: strength +7, constitution +5",
		"Skills: acrobatics +4, animalHandling +4, athletics +7, intimidation +3",
		"Saves: dexterity +7, intelligence +3",
		"Skills: acrobatics +7, athletics +2, deception +4, insight +4, sleightOfHand +7, stealth +7",
		"PB: +3  Initiative: 7",
		"Mastery:",
		"Barbarian Weapon Mastery requires melee weapons",
		"requires the Weapon Mastery feature",
		"shortest: short rest; long rest recovers all",
	} {
		assert.Contains(t, text, line)
	}
	for _, banned := range []string{"C5/C6", "Pending C5/C6", "catalog only", "not enabled", "first legal"} {
		assert.NotContains(t, text, banned)
	}
}

func TestBuildCharacterCircleOfTheLandLeavesTerrainSpellsToThePlayer(t *testing.T) {
	selection := generation.Selection{Class: "Druid", Species: "Elf", Background: "Sage", Level: 3, Subclass: "Circle of the Land"}
	order := []string{"wisdom", "constitution", "dexterity", "intelligence", "charisma", "strength"}
	_, assembled := buildCharacterFixture(t, selection, "Mira", "Druid", "Elf", order)
	spells := assembled["spells"].(map[string]any)["list"].(map[string]any)
	assert.Empty(t, spells)
}

func TestCharacterVariantWeightsAndRecharge(t *testing.T) {
	fighter := generation.Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Champion"}
	_, assembled := buildCharacterFixture(t, fighter, "Bran", "Fighter", "Human", []string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"})
	assert.InDelta(t, 1.0, recordNumber(t, assembled, "inventory", "items", "Arrows", "lineWeight"), 1e-9)
	assert.InDelta(t, 1.0, recordNumber(t, assembled, "resources", "list", "Second Wind", "rechargeShort"), 1e-9)
	assert.InDelta(t, 1.0, recordNumber(t, assembled, "resources", "list", "Action Surge", "rechargeShort"), 1e-9)

	wizard := generation.Selection{Class: "Wizard", Species: "Elf", Background: "Sage", Level: 3, Subclass: "Evoker"}
	_, assembled = buildCharacterFixture(t, wizard, "Iria", "Wizard", "Elf", []string{"intelligence", "dexterity", "constitution", "wisdom", "charisma", "strength"})
	assert.InDelta(t, 4.0, recordNumber(t, assembled, "inventory", "items", "Arcane Focus", "lineWeight"), 1e-9)
	assert.InDelta(t, 3.0, recordNumber(t, assembled, "inventory", "items", "Spellbook", "lineWeight"), 1e-9)

	cleric := generation.Selection{Class: "Cleric", Species: "Dwarf", Background: "Acolyte", Level: 3, Subclass: "Life Domain"}
	_, assembled = buildCharacterFixture(t, cleric, "Dara", "Cleric", "Dwarf", []string{"wisdom", "constitution", "strength", "dexterity", "charisma", "intelligence"})
	assert.InDelta(t, 1.0, recordNumber(t, assembled, "resources", "list", "Channel Divinity", "rechargeShort"), 1e-9)
}

func recordNumber(t *testing.T, values map[string]any, group, list, name, field string) float64 {
	t.Helper()
	records := values[group].(map[string]any)[list].(map[string]any)
	for _, raw := range records {
		record := raw.(map[string]any)
		if record["name"] == name {
			return numberAsFloat(record[field])
		}
	}
	t.Fatalf("record %q not found in %s.%s", name, group, list)
	return 0
}

func TestCharacterToolVariantsAndPlaceholder(t *testing.T) {
	bard := generation.Selection{Class: "Bard", Species: "Human", Background: "Acolyte", Level: 1}
	_, assembled := buildCharacterFixture(t, bard, "Lia", "Bard", "Human", []string{"charisma", "dexterity", "constitution", "wisdom", "intelligence", "strength"})
	assert.InDelta(t, 2.0, recordNumber(t, assembled, "inventory", "items", "Lute", "lineWeight"), 1e-9)

	monk := generation.Selection{Class: "Monk", Species: "Human", Background: "Acolyte", Level: 1}
	_, assembled = buildCharacterFixture(t, monk, "Kai", "Monk", "Human", []string{"dexterity", "wisdom", "constitution", "strength", "charisma", "intelligence"})
	inventory := assembled["inventory"].(map[string]any)["items"].(map[string]any)
	for _, raw := range inventory {
		name, _ := raw.(map[string]any)["name"].(string)
		assert.NotContains(t, name, "Artisan")
		assert.NotContains(t, name, "chosen")
	}
	assert.InDelta(t, 19.0, numberAsFloat(assembled["coins"].(map[string]any)["gp"]), 1e-9)
}

func TestCharacterStartingPackagesAllClasses(t *testing.T) {
	for _, class := range catalog.MustLoad().Classes {
		t.Run("Happy path: "+class.Name, func(t *testing.T) {
			selection := generation.Selection{Class: class.Name, Species: "Human", Background: "Acolyte", Level: 1}
			_, assembled := buildCharacterFixture(t, selection, "Probe", class.Name, "Human", []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"})
			inventory := assembled["inventory"].(map[string]any)["items"].(map[string]any)
			for _, raw := range inventory {
				name, _ := raw.(map[string]any)["name"].(string)
				assert.NotContains(t, name, "chosen")
				assert.NotContains(t, name, "Artisan")
			}
		})
	}
}

func attackNames(records map[string]any) []string {
	names := make([]string, 0, len(records))
	for _, raw := range records {
		names = append(names, raw.(map[string]any)["name"].(string))
	}
	return names
}

func recordNotes(t *testing.T, values map[string]any, group, list, name string) string {
	t.Helper()
	records := values[group].(map[string]any)[list].(map[string]any)
	for _, raw := range records {
		record := raw.(map[string]any)
		if record["name"] == name {
			notes, _ := record["notes"].(string)
			return notes
		}
	}
	t.Fatalf("record %q not found", name)
	return ""
}

func TestCharacterSpeciesResources(t *testing.T) {
	tests := []struct {
		species string
		want    map[string]float64
	}{
		{species: "Dwarf", want: map[string]float64{"Stonecunning": 3}},
		{species: "Dragonborn", want: map[string]float64{"Breath Weapon": 3, "Draconic Flight": 1}},
		{species: "Goliath", want: map[string]float64{"Giant Ancestry": 3, "Large Form": 1}},
		{species: "Orc", want: map[string]float64{"Adrenaline Rush": 3, "Relentless Endurance": 1}},
		{species: "Halfling", want: map[string]float64{}},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.species, func(t *testing.T) {
			selection := generation.Selection{Class: "Fighter", Species: test.species, Background: "Soldier", Level: 5, Subclass: "Champion"}
			_, assembled := buildCharacterFixture(t, selection, "Probe", "Fighter", test.species, []string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"})
			for name, max := range test.want {
				assert.InDelta(t, max, recordNumber(t, assembled, "resources", "list", name, "max"), 1e-9)
			}
			if test.species == "Dwarf" {
				hp := assembled["combat"].(map[string]any)["hp"].(map[string]any)
				assert.InDelta(t, 5.0, hp["misc"], 1e-9)
			}
		})
	}
}

func TestCharacterUnarmoredAndDraconic(t *testing.T) {
	barbarian := generation.Selection{Class: "Barbarian", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Path of the Berserker"}
	_, assembled := buildCharacterFixture(t, barbarian, "Tor", "Barbarian", "Human", []string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"})
	armor := assembled["armor"].(map[string]any)
	assert.InDelta(t, 1.0, armor["choiceBarbarian"], 1e-9)
	assert.InDelta(t, 10+abilityMod(assembled, "dexterity")+abilityMod(assembled, "constitution"), armor["armorClass"], 1e-9)
	assert.InDelta(t, 40.0, assembled["combat"].(map[string]any)["speed"].(map[string]any)["total"], 1e-9)

	monk := generation.Selection{Class: "Monk", Species: "Human", Background: "Acolyte", Level: 5, Subclass: "Warrior of the Open Hand"}
	_, assembled = buildCharacterFixture(t, monk, "Kai", "Monk", "Human", []string{"dexterity", "wisdom", "constitution", "strength", "charisma", "intelligence"})
	armor = assembled["armor"].(map[string]any)
	assert.InDelta(t, 1.0, armor["choiceMonk"], 1e-9)
	assert.InDelta(t, 10+abilityMod(assembled, "dexterity")+abilityMod(assembled, "wisdom"), armor["armorClass"], 1e-9)
	assert.InDelta(t, 40.0, assembled["combat"].(map[string]any)["speed"].(map[string]any)["total"], 1e-9)
	attacks := assembled["attacks"].(map[string]any)["list"].(map[string]any)
	assert.Equal(t, "1d8 piercing", recordString(t, assembled, "attacks", "list", "Dagger", "damage"))
	assert.Equal(t, "1d8 piercing", recordString(t, assembled, "attacks", "list", "Spear", "damage"))
	assert.InDelta(t, 1.0, recordNumber(t, assembled, "attacks", "list", "Spear", "abilityDexterity"), 1e-9)
	assert.Contains(t, attackNames(attacks), "Unarmed Strike")
	assert.Equal(t, "1d8 bludgeoning", recordString(t, assembled, "attacks", "list", "Unarmed Strike", "damage"))
	assert.InDelta(t, 1.0, recordNumber(t, assembled, "attacks", "list", "Unarmed Strike", "abilityDexterity"), 1e-9)
	sorcerer := generation.Selection{Class: "Sorcerer", Species: "Human", Background: "Sage", Level: 3, Subclass: "Draconic Sorcery"}
	_, assembled = buildCharacterFixture(t, sorcerer, "Sora", "Sorcerer", "Human", []string{"charisma", "dexterity", "constitution", "wisdom", "intelligence", "strength"})
	hp := assembled["combat"].(map[string]any)["hp"].(map[string]any)
	armor = assembled["armor"].(map[string]any)
	assert.InDelta(t, 3.0, hp["misc"], 1e-9)
	assert.InDelta(t, abilityMod(assembled, "charisma"), armor["misc"], 1e-9)
	assert.InDelta(t, 10+abilityMod(assembled, "dexterity")+abilityMod(assembled, "charisma"), armor["armorClass"], 1e-9)
	spells := assembled["spells"].(map[string]any)["list"].(map[string]any)
	names := featureNames(spells)
	assert.Contains(t, names, "Alter Self")
	assert.Contains(t, names, "Chromatic Orb")
	assert.Contains(t, names, "Command")
	assert.Contains(t, names, "Dragon's Breath")
}

func TestCharacterClassResources(t *testing.T) {
	wizard := generation.Selection{Class: "Wizard", Species: "Elf", Background: "Sage", Level: 3, Subclass: "Evoker"}
	_, assembled := buildCharacterFixture(t, wizard, "Iria", "Wizard", "Elf", []string{"intelligence", "dexterity", "constitution", "wisdom", "charisma", "strength"})
	assert.InDelta(t, 1.0, recordNumber(t, assembled, "resources", "list", "Arcane Recovery", "rechargeLong"), 1e-9)
	assert.InDelta(t, 1.0, recordNumber(t, assembled, "resources", "list", "Magic Initiate", "max"), 1e-9)

	warlock := generation.Selection{Class: "Warlock", Species: "Tiefling", Background: "Acolyte", Level: 2, Subclass: "Fiend Patron"}
	_, assembled = buildCharacterFixture(t, warlock, "Vex", "Warlock", "Tiefling", []string{"charisma", "constitution", "dexterity", "wisdom", "intelligence", "strength"})
	assert.InDelta(t, 1.0, recordNumber(t, assembled, "resources", "list", "Magical Cunning", "max"), 1e-9)

	rogue := generation.Selection{Class: "Rogue", Species: "Halfling", Background: "Criminal", Level: 20, Subclass: "Thief"}
	_, assembled = buildCharacterFixture(t, rogue, "Nix", "Rogue", "Halfling", []string{"dexterity", "constitution", "wisdom", "charisma", "intelligence", "strength"})
	assert.InDelta(t, 1.0, recordNumber(t, assembled, "resources", "list", "Stroke of Luck", "rechargeShort"), 1e-9)

	monk := generation.Selection{Class: "Monk", Species: "Human", Background: "Acolyte", Level: 5, Subclass: "Warrior of the Open Hand"}
	_, assembled = buildCharacterFixture(t, monk, "Kai", "Monk", "Human", []string{"dexterity", "wisdom", "constitution", "strength", "charisma", "intelligence"})
	assert.InDelta(t, 1.0, recordNumber(t, assembled, "resources", "list", "Uncanny Metabolism", "rechargeLong"), 1e-9)

	cleric := generation.Selection{Class: "Cleric", Species: "Human", Background: "Acolyte", Level: 10, Subclass: "Life Domain"}
	_, assembled = buildCharacterFixture(t, cleric, "Dara", "Cleric", "Human", []string{"wisdom", "constitution", "strength", "dexterity", "charisma", "intelligence"})
	assert.InDelta(t, 1.0, recordNumber(t, assembled, "resources", "list", "Divine Intervention", "rechargeLong"), 1e-9)

	barbarian := generation.Selection{Class: "Barbarian", Species: "Human", Background: "Soldier", Level: 11, Subclass: "Path of the Berserker"}
	_, assembled = buildCharacterFixture(t, barbarian, "Tor", "Barbarian", "Human", []string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"})
	assert.False(t, hasRecord(assembled, "resources", "list", "Relentless Rage"))
}

func abilityMod(values map[string]any, ability string) float64 {
	return numberAsFloat(values["abilities"].(map[string]any)[ability].(map[string]any)["mod"])
}

func TestCharacterAllSpecies(t *testing.T) {
	for _, species := range catalog.MustLoadSpecies().Species {
		t.Run("Happy path: "+species.Name, func(t *testing.T) {
			selection := generation.Selection{Class: "Fighter", Species: species.Name, Background: "Soldier", Level: 5, Subclass: "Champion"}
			_, assembled := buildCharacterFixture(t, selection, "Probe", "Fighter", species.Name, []string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"})
			speed := assembled["combat"].(map[string]any)["speed"].(map[string]any)
			assert.InDelta(t, float64(species.Speed), speed["total"], 1e-9)
		})
	}
}

func TestCharacterAllClassesAtKeyLevels(t *testing.T) {
	for _, class := range catalog.MustLoad().Classes {
		for _, level := range []int{1, 5, 20} {
			t.Run("Happy path: "+class.Name+"/"+strconv.Itoa(level), func(t *testing.T) {
				selection := generation.Selection{Class: class.Name, Species: "Human", Background: "Acolyte", Level: level}
				_, assembled := buildCharacterFixture(t, selection, "Probe", class.Name, "Human", []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"})
				hp := assembled["combat"].(map[string]any)["hp"].(map[string]any)
				assert.GreaterOrEqual(t, numberAsFloat(hp["max"]), 1.0)
			})
		}
	}
}

func TestCharacterAllSubclasses(t *testing.T) {
	classes := catalog.MustLoad().Classes
	for _, subclass := range catalog.MustLoadSubclasses().Subclasses {
		className := ""
		for _, class := range classes {
			if class.ID == subclass.ClassID {
				className = class.Name
				break
			}
		}
		require.NotEmpty(t, className, subclass.Name)
		t.Run("Happy path: "+subclass.Name, func(t *testing.T) {
			selection := generation.Selection{Class: className, Species: "Human", Background: "Sage", Level: 5, Subclass: subclass.Name}
			_, assembled := buildCharacterFixture(t, selection, "Probe", className, "Human", []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"})
			assert.Equal(t, subclass.Name, assembled["identity"].(map[string]any)["subclass"])
		})
	}
}

func recordString(t *testing.T, values map[string]any, group, list, name, field string) string {
	t.Helper()
	records := values[group].(map[string]any)[list].(map[string]any)
	for _, raw := range records {
		record := raw.(map[string]any)
		if record["name"] == name {
			value, _ := record[field].(string)
			return value
		}
	}
	t.Fatalf("record %q not found", name)
	return ""
}

func hasRecord(values map[string]any, group, list, name string) bool {
	records := values[group].(map[string]any)[list].(map[string]any)
	for _, raw := range records {
		if raw.(map[string]any)["name"] == name {
			return true
		}
	}
	return false
}

func TestCharacterClassResourceCoverage(t *testing.T) {
	for _, class := range catalog.MustLoad().Classes {
		t.Run("Happy path: "+class.Name, func(t *testing.T) {
			selection := generation.Selection{Class: class.Name, Species: "Human", Background: "Acolyte", Level: 20}
			_, assembled := buildCharacterFixture(t, selection, "Probe", class.Name, "Human", []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"})
			for _, resource := range class.Resources {
				max := 0
				if len(resource.MaxByLevel) == 20 {
					max = resource.MaxByLevel[19]
				}
				if max <= 0 {
					continue
				}
				assert.True(t, hasRecord(assembled, "resources", "list", resource.Name), "%s missing %s", class.Name, resource.Name)
			}
		})
	}
}

func TestCharacterAbilityScoreImprovements(t *testing.T) {
	selection := generation.Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 3, Subclass: "Champion"}
	_, before := buildCharacterFixture(t, selection, "Probe", "Fighter", "Human", []string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"})
	selection.Level = 4
	_, after := buildCharacterFixture(t, selection, "Probe", "Fighter", "Human", []string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"})
	beforeStrength := numberAsFloat(before["abilities"].(map[string]any)["strength"].(map[string]any)["score"])
	afterStrength := numberAsFloat(after["abilities"].(map[string]any)["strength"].(map[string]any)["score"])
	assert.InDelta(t, 2.0, afterStrength-beforeStrength, 1e-9)
}

func TestCharacterPactMagic(t *testing.T) {
	var warlock catalog.Class
	for _, class := range catalog.MustLoad().Classes {
		if class.Name == "Warlock" {
			warlock = class
			break
		}
	}
	require.NotEmpty(t, warlock.Name)
	level := 5
	var classLevel catalog.ClassLevel
	ok := false
	for _, candidate := range warlock.Levels {
		if candidate.Level == level {
			classLevel = candidate
			ok = true
			break
		}
	}
	require.True(t, ok)
	selection := generation.Selection{Class: "Warlock", Species: "Human", Background: "Acolyte", Level: level}
	_, assembled := buildCharacterFixture(t, selection, "Vex", "Warlock", "Human", []string{"charisma", "constitution", "dexterity", "wisdom", "intelligence", "strength"})
	pact := assembled["spellcasting"].(map[string]any)["pact"].(map[string]any)
	assert.InDelta(t, float64(classLevel.PactSlots), pact["count"], 1e-9)
	assert.InDelta(t, float64(classLevel.SlotLevel), pact["level"], 1e-9)
}

func TestCharacterAlertFeat(t *testing.T) {
	selection := generation.Selection{Class: "Rogue", Species: "Halfling", Background: "Criminal", Level: 5, Subclass: "Thief"}
	_, assembled := buildCharacterFixture(t, selection, "Nix", "Rogue", "Halfling", []string{"dexterity", "constitution", "wisdom", "charisma", "intelligence", "strength"})
	initiative := assembled["combat"].(map[string]any)["initiative"].(map[string]any)
	assert.InDelta(t, 1.0, initiative["alert"], 1e-9)
	expected := abilityMod(assembled, "dexterity") + 3
	assert.InDelta(t, expected, initiative["total"], 1e-9)
	assert.InDelta(t, 2.0, recordNumber(t, assembled, "inventory", "items", "Pouch", "lineWeight"), 1e-9)
}

func TestCharacterPendingChoices(t *testing.T) {
	tests := []struct {
		name       string
		class      string
		species    string
		background string
		level      int
		subclass   string
		order      []string
		want       map[string]string
	}{
		{
			name: "Bran", class: "Fighter", species: "Human", background: "Soldier", level: 5, subclass: "Champion",
			order: []string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"},
			want: map[string]string{
				"Fighting Style": "Archery", "Weapon Mastery": "Choose 4", "Skillful": "skill proficiency",
				"Versatile": "Origin feat", "Size": "Medium or Small",
			},
		},
		{
			name: "Iria", class: "Wizard", species: "Elf", background: "Sage", level: 3, subclass: "Evoker",
			order: []string{"intelligence", "dexterity", "constitution", "wisdom", "charisma", "strength"},
			want: map[string]string{
				"Spellcasting": "13 spells", "Scholar": "Expertise", "Evocation Savant": "two Evocation",
				"Magic Initiate": "two cantrips", "Keen Senses": "skill proficiency",
			},
		},
		{
			name: "Dara", class: "Cleric", species: "Dwarf", background: "Acolyte", level: 3, subclass: "Life Domain",
			order: []string{"wisdom", "constitution", "strength", "dexterity", "charisma", "intelligence"},
			want: map[string]string{
				"Divine Order": "Protector", "Spellcasting": "6 prepared", "Magic Initiate": "Cleric list",
			},
		},
		{
			name: "Tor", class: "Barbarian", species: "Human", background: "Soldier", level: 5, subclass: "Path of the Berserker",
			order: []string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"},
			want: map[string]string{
				"Weapon Mastery": "Choose 3", "Primal Knowledge": "skill", "Skillful": "skill proficiency",
			},
		},
		{
			name: "Kai", class: "Monk", species: "Human", background: "Acolyte", level: 5, subclass: "Warrior of the Open Hand",
			order: []string{"dexterity", "wisdom", "constitution", "strength", "charisma", "intelligence"},
			want: map[string]string{
				"Magic Initiate": "Cleric list", "Tools": "Artisan", "Skillful": "skill proficiency",
			},
		},
		{
			name: "Sora", class: "Sorcerer", species: "Human", background: "Sage", level: 3, subclass: "Draconic Sorcery",
			order: []string{"charisma", "dexterity", "constitution", "wisdom", "intelligence", "strength"},
			want: map[string]string{
				"Spellcasting": "4 cantrips", "Metamagic": "two Metamagic", "Magic Initiate": "Wizard list",
			},
		},
		{
			name: "Nix", class: "Rogue", species: "Halfling", background: "Criminal", level: 5, subclass: "Thief",
			order: []string{"dexterity", "constitution", "wisdom", "charisma", "intelligence", "strength"},
			want: map[string]string{
				"Expertise": "two proficient", "Weapon Mastery": "Choose 2", "Thieves' Cant": "language",
			},
		},
	}
	for _, tc := range tests {
		t.Run("Happy path: "+tc.name, func(t *testing.T) {
			selection := generation.Selection{Class: tc.class, Species: tc.species, Background: tc.background, Level: tc.level, Subclass: tc.subclass}
			values, assembled := buildCharacterFixture(t, selection, tc.name, tc.class, tc.species, tc.order)
			pending := values["identity"].(map[string]any)["pendingChoices"].(string)
			assembledPending := assembled["identity"].(map[string]any)["pendingChoices"].(string)
			for name, want := range tc.want {
				assert.Contains(t, pending, want, name)
				assert.Contains(t, assembledPending, want, name)
			}
			for name := range tc.want {
				if text, ok := featureTextFor(t, assembled, name); ok {
					assert.NotEmpty(t, text, name)
					assert.NotContains(t, text, "C5/C6", name)
					assert.NotContains(t, text, "Pending", name)
				}
			}
		})
	}
}

func TestCharacterNonCasterSpellcasting(t *testing.T) {
	for _, class := range catalog.MustLoad().Classes {
		t.Run("Happy path: "+class.Name, func(t *testing.T) {
			selection := generation.Selection{Class: class.Name, Species: "Human", Background: "Acolyte", Level: 5}
			values, assembled := buildCharacterFixture(t, selection, "Probe", class.Name, "Human", []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"})
			state := values["spellcasting"].(map[string]any)
			sheet := assembled["spellcasting"].(map[string]any)
			if class.SpellcastingAbility == "" {
				assert.InDelta(t, 1.0, numberAsFloat(state["none"]), 1e-9)
				assert.InDelta(t, 0.0, numberAsFloat(sheet["abilityMod"]), 1e-9)
				assert.InDelta(t, 0.0, numberAsFloat(sheet["attack"]), 1e-9)
				assert.InDelta(t, 0.0, numberAsFloat(sheet["saveDC"]), 1e-9)
				return
			}
			assert.InDelta(t, 0.0, numberAsFloat(state["none"]), 1e-9)
			assert.Greater(t, numberAsFloat(sheet["attack"]), 0.0)
			assert.Greater(t, numberAsFloat(sheet["saveDC"]), 0.0)
		})
	}
}

func TestCharacterIdentityDetails(t *testing.T) {
	bran := generation.Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Champion"}
	_, assembled := buildCharacterFixture(t, bran, "Bran", "Fighter", "Human", []string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"})
	identity := assembled["identity"].(map[string]any)
	assert.Equal(t, "Medium or Small", identity["size"])
	assert.Equal(t, "Humanoid", identity["creatureType"])
	assert.Contains(t, identity["languages"], "Common")
	assert.Contains(t, identity["tools"], "Gaming Set")
	assert.Contains(t, identity["training"], "Armor")

	nix := generation.Selection{Class: "Rogue", Species: "Halfling", Background: "Criminal", Level: 5, Subclass: "Thief"}
	_, assembled = buildCharacterFixture(t, nix, "Nix", "Rogue", "Halfling", []string{"dexterity", "constitution", "wisdom", "charisma", "intelligence", "strength"})
	identity = assembled["identity"].(map[string]any)
	assert.Equal(t, "Small", identity["size"])
	assert.Contains(t, identity["languages"], "Thieves' Cant")
	assert.Contains(t, identity["tools"], "Thieves' Tools")
	assert.Contains(t, identity["training"], "Armor light")

	kai := generation.Selection{Class: "Monk", Species: "Human", Background: "Acolyte", Level: 5, Subclass: "Warrior of the Open Hand"}
	_, assembled = buildCharacterFixture(t, kai, "Kai", "Monk", "Human", []string{"dexterity", "wisdom", "constitution", "strength", "charisma", "intelligence"})
	identity = assembled["identity"].(map[string]any)
	assert.Contains(t, identity["tools"], "Artisan")
	assert.Contains(t, identity["training"], "Armor none")
}

func featureTextFor(t *testing.T, assembled map[string]any, name string) (string, bool) {
	t.Helper()
	features, ok := assembled["features"].(map[string]any)["list"].(map[string]any)
	require.True(t, ok)
	for _, raw := range features {
		feature, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if feature["name"] == name {
			return feature["text"].(string), true
		}
	}
	return "", false
}

func TestCharacterPendingChoicesFitTemplate(t *testing.T) {
	for _, class := range catalog.MustLoad().Classes {
		t.Run("Happy path: "+class.Name, func(t *testing.T) {
			selection := generation.Selection{Class: class.Name, Species: "Human", Background: "Acolyte", Level: 20}
			_, assembled := buildCharacterFixture(t, selection, "Probe", class.Name, "Human", []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"})
			identity := assembled["identity"].(map[string]any)
			text, ok := identity["pendingChoices"].(string)
			require.True(t, ok)
			assert.NotEmpty(t, text)
			assert.LessOrEqual(t, len([]rune(text)), 4000)
		})
	}
}

func TestCharacterGeneratedTextIsUserFacing(t *testing.T) {
	banned := []string{
		"C5/C6", "C5", "C6", "Pending", "catalog only", "not enabled",
		"first legal", "the sheet", "the code", "player picks", "player chooses",
	}
	check := func(t *testing.T, assembled map[string]any) {
		t.Helper()
		walkStrings(assembled, func(value string) {
			lower := strings.ToLower(value)
			for _, term := range banned {
				assert.NotContains(t, lower, strings.ToLower(term), value)
			}
		})
	}
	samples := []struct {
		name, class, species, background string
		level                            int
		subclass                         string
		order                            []string
	}{
		{"Bran", "Fighter", "Human", "Soldier", 5, "Champion", []string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"}},
		{"Iria", "Wizard", "Elf", "Sage", 3, "Evoker", []string{"intelligence", "dexterity", "constitution", "wisdom", "charisma", "strength"}},
		{"Dara", "Cleric", "Dwarf", "Acolyte", 3, "Life Domain", []string{"wisdom", "constitution", "strength", "dexterity", "charisma", "intelligence"}},
		{"Tor", "Barbarian", "Human", "Soldier", 5, "Path of the Berserker", []string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"}},
		{"Kai", "Monk", "Human", "Acolyte", 5, "Warrior of the Open Hand", []string{"dexterity", "wisdom", "constitution", "strength", "charisma", "intelligence"}},
		{"Sora", "Sorcerer", "Human", "Sage", 3, "Draconic Sorcery", []string{"charisma", "dexterity", "constitution", "wisdom", "intelligence", "strength"}},
		{"Nix", "Rogue", "Halfling", "Criminal", 5, "Thief", []string{"dexterity", "constitution", "wisdom", "charisma", "intelligence", "strength"}},
	}
	for _, tc := range samples {
		t.Run("Happy path: "+tc.name, func(t *testing.T) {
			selection := generation.Selection{Class: tc.class, Species: tc.species, Background: tc.background, Level: tc.level, Subclass: tc.subclass}
			_, assembled := buildCharacterFixture(t, selection, tc.name, tc.class, tc.species, tc.order)
			check(t, assembled)
		})
	}
	for _, class := range catalog.MustLoad().Classes {
		t.Run("Happy path: "+class.Name+" at 20", func(t *testing.T) {
			selection := generation.Selection{Class: class.Name, Species: "Human", Background: "Acolyte", Level: 20}
			_, assembled := buildCharacterFixture(t, selection, "Probe", class.Name, "Human", []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"})
			check(t, assembled)
		})
	}
}

func walkStrings(value any, fn func(string)) {
	switch typed := value.(type) {
	case string:
		fn(typed)
	case map[string]any:
		for _, child := range typed {
			walkStrings(child, fn)
		}
	case []any:
		for _, child := range typed {
			walkStrings(child, fn)
		}
	}
}

func TestCharacterOrderSchemaExcludesSheetDetails(t *testing.T) {
	raw, err := generation.CharacterOrderSchema()
	require.NoError(t, err)
	schema := string(raw)
	prompt := generation.CharacterOrderPrompt()
	for _, field := range []string{"size", "creatureType", "languages", "tools", "training", "pendingChoices"} {
		assert.NotContains(t, schema, field)
		assert.NotContains(t, prompt, field)
	}
}
