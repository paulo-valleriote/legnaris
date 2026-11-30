package template

import (
	"legnaris/backend/internal/license"
	"legnaris/backend/internal/plan"
)

const horrorID = "horror_v1"

const (
	horrorIdentitySection   = "identity"
	horrorAttributesSection = "attributes"
	horrorDerivedSection    = "derived"
	horrorSkillsSection     = "skills"
	horrorWeaponsSection    = "weapons"
	horrorGearSection       = "gear"
	horrorSanitySection     = "sanity"

	horrorCharacterNameKey = "characterName"
	horrorPlayerNameKey    = "playerName"
	horrorOriginKey        = "origin"
	horrorConKey           = "con"
	horrorSizKey           = "siz"
	horrorPowKey           = "pow"
	horrorHitPointsKey     = "hitPoints"
	horrorMagicPointsKey   = "magicPoints"
	horrorSanityKey        = "sanity"
	horrorNotesKey         = "notes"

	labelInsight = "Insight"
	labelStealth = "Stealth"

	skillInsightKey = "insight"
	skillStealthKey = "stealth"
)

var horrorSkills = []struct {
	key   string
	label string
	base  float64
}{
	{"brawl", "Brawl", 25},
	{"dodge", "Dodge (base DEX x2)", 0},
	{"firearmHandgun", "Firearm (Handgun)", 0},
	{"firearmRifle", "Firearm (Rifle)", 0},
	{skillStealthKey, labelStealth, 10},
	{"spot", "Spot", 25},
	{"listen", "Listen", 25},
	{"persuade", "Persuade", 15},
	{skillInsightKey, labelInsight, 5},
	{"firstAid", "First Aid", 30},
	{"drive", "Drive", 20},
	{"knowledgeOccult", "Knowledge (Occult)", 5},
}

var horrorWeaponKeys = []string{"weapon1", "weapon2", "weapon3"}

var horrorTemplate = Template{
	ID:       horrorID,
	Name:     "Horror",
	State:    StateDraft,
	License:  license.ORC,
	Default:  false,
	Kinds:    []plan.SheetKind{plan.KindCharacter, plan.KindNPC, plan.KindEnemy},
	NameLeaf: "identity.characterName",
	Fields: FieldGroup{
		horrorIdentitySection: {
			Children: FieldGroup{
				horrorCharacterNameKey: textFieldWithLimit("Character name", 60),
				horrorPlayerNameKey:    textFieldWithLimit("Player name", 40),
				"concept":              textFieldWithLimit("Concept", 60),
				horrorOriginKey:        textFieldWithLimit("Origin", 40),
				"age":                  boundedNumber("Age", 0, 0, 999),
			},
			Order: []string{horrorCharacterNameKey, horrorPlayerNameKey, "concept", horrorOriginKey, "age"},
		},
		horrorAttributesSection: {
			Children: FieldGroup{
				"str":        boundedNumber("Strength (STR)", 10, 3, 18),
				horrorConKey: boundedNumber("Constitution (CON)", 10, 3, 18),
				horrorSizKey: boundedNumber("Size (SIZ)", 10, 3, 18),
				"dex":        boundedNumber("Dexterity (DEX)", 10, 3, 18),
				"int":        boundedNumber("Intelligence (INT)", 10, 3, 18),
				horrorPowKey: boundedNumber("Power (POW)", 10, 3, 18),
				"app":        boundedNumber("Appearance (APP)", 10, 3, 18),
			},
			Order: []string{"str", horrorConKey, horrorSizKey, "dex", "int", horrorPowKey, "app"},
		},
		horrorDerivedSection: {
			Children: FieldGroup{
				horrorHitPointsKey:   cappedCalcField("Hit points", "ceil((attributes_con + attributes_siz) / 2)", 0, 99, []string{horrorAttributesSection, horrorConKey}, []string{horrorAttributesSection, horrorSizKey}),
				horrorMagicPointsKey: cappedCalcField("Magic points", "attributes_pow", 0, 99, []string{horrorAttributesSection, horrorPowKey}),
				horrorSanitySection:  cappedCalcField("Sanity", "min(attributes_pow * 5, 99)", 0, 99, []string{horrorAttributesSection, horrorPowKey}),
			},
			Order: []string{horrorHitPointsKey, horrorMagicPointsKey, horrorSanitySection},
		},
		horrorSkillsSection: {
			Children: horrorSkillGroup(),
			Order:    horrorSkillOrder(),
		},
		horrorWeaponsSection: {
			Children: horrorWeaponGroup(),
			Order:    horrorWeaponKeys,
		},
		horrorGearSection: {
			Children: FieldGroup{
				"equipment":    textFieldWithLimit("Equipment", 2000),
				horrorNotesKey: textFieldWithLimit("Notes", 2000),
			},
			Order: []string{"equipment", horrorNotesKey},
		},
		horrorSanitySection: {
			Children: FieldGroup{
				horrorNotesKey: textFieldWithLimit("Sanity and madness notes", 2000),
			},
			Order: []string{horrorNotesKey},
		},
	},
	SectionOrder: []string{horrorIdentitySection, horrorAttributesSection, horrorDerivedSection, horrorSkillsSection, horrorWeaponsSection, horrorGearSection, horrorSanitySection},
}
