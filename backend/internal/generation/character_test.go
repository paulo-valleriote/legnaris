package generation_test

import (
	"encoding/json"
	"os"
	"path/filepath"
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
	assert.NotEmpty(t, attacks)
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
	for _, name := range []string{"Bran", "Iria", "Dara"} {
		assert.Contains(t, text, name)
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
		t.Run(class.Name, func(t *testing.T) {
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
