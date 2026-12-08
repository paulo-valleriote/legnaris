package generation

type characterBuildCoverageEntry struct {
	Status string
	Detail string
}

const (
	characterBuildResolved   = "resolved"
	characterBuildOutOfScope = "out_of_scope"
)

var characterBuildCoverage = map[string]characterBuildCoverageEntry{
	characterFeatureFightingStyle:            {Status: characterBuildResolved, Detail: "schema enum and feat effect"},
	characterFeatureExpertise:                {Status: characterBuildResolved, Detail: "schema array limited to proficient skills, rank 2"},
	characterFeatureWeaponMastery:            {Status: characterBuildResolved, Detail: "schema array, class/level limit and attack notes"},
	characterFeatureMetamagic:                {Status: characterBuildResolved, Detail: "schema array and feature names"},
	"Eldritch Invocations":                   {Status: characterBuildResolved, Detail: "schema array; prerequisites validated; repeatable picks out_of_scope"},
	"Cantrips":                               {Status: characterBuildResolved, Detail: "schema array; excludes always-prepared and replenishes duplicates"},
	"Prepared spells":                        {Status: characterBuildResolved, Detail: "schema array; excludes always-prepared and replenishes duplicates"},
	"Spellbook contents":                     {Status: characterBuildOutOfScope, Detail: "C5 prepares spells without requiring the full spellbook"},
	"Magic Initiate":                         {Status: characterBuildResolved, Detail: "schema cantrips, level 1 spell and ability; duplicate list choice handled"},
	"Circle of the Land terrain":             {Status: characterBuildResolved, Detail: "schema terrain enum and subclass spells"},
	"Species lineage/ancestry/legacy":        {Status: characterBuildResolved, Detail: "schema enum and lineage spells"},
	"Skillful":                               {Status: characterBuildResolved, Detail: "schema skill enum and proficiency"},
	"Versatile":                              {Status: characterBuildResolved, Detail: "schema Origin feat enum and effect; Magic Initiate fields required for generation"},
	"Keen Senses":                            {Status: characterBuildResolved, Detail: "schema skill enum and proficiency"},
	"Primal Knowledge":                       {Status: characterBuildResolved, Detail: "schema Barbarian skill enum and proficiency"},
	characterFeatureDeftExplorer:             {Status: characterBuildResolved, Detail: "class/background proficient skill, Expertise, two language choices"},
	"Thieves' Cant":                          {Status: characterBuildResolved, Detail: "schema language choice"},
	"Class skills":                           {Status: characterBuildResolved, Detail: "schema exact skill array"},
	"Tools":                                  {Status: characterBuildResolved, Detail: "schema exact tool array"},
	"Languages":                              {Status: characterBuildResolved, Detail: "schema exact two-language array"},
	"Size":                                   {Status: characterBuildResolved, Detail: "schema species size enum"},
	characterFeatureAbilityScoreImprovement:  {Status: characterBuildResolved, Detail: "schema exact ASI array and ability increase"},
	"Divine Order":                           {Status: characterBuildResolved, Detail: "schema enum and class training"},
	"Scholar":                                {Status: characterBuildResolved, Detail: "class/background proficient skill enum and Expertise"},
	"Evocation Savant":                       {Status: characterBuildOutOfScope, Detail: "spellbook contents are outside C5; prepared spells are modeled"},
	"Blessed Strikes":                        {Status: characterBuildResolved, Detail: "schema enum and feature name"},
	characterFeatureEpicBoon:                 {Status: characterBuildResolved, Detail: "schema enum and feature name"},
	"Additional Fighting Style":              {Status: characterBuildOutOfScope, Detail: "C5 models the base Fighting Style only"},
	"Archery":                                {Status: characterBuildResolved, Detail: coverageDetailFightingStyle},
	"Boon of Combat Prowess":                 {Status: characterBuildResolved, Detail: coverageDetailEpicBoon},
	"Boon of Dimensional Travel":             {Status: characterBuildResolved, Detail: coverageDetailEpicBoon},
	"Boon of Fate":                           {Status: characterBuildResolved, Detail: coverageDetailEpicBoon},
	"Boon of Irresistible Offense":           {Status: characterBuildResolved, Detail: coverageDetailEpicBoon},
	"Boon of Spell Recall":                   {Status: characterBuildResolved, Detail: coverageDetailEpicBoon},
	"Boon of Truesight":                      {Status: characterBuildResolved, Detail: coverageDetailEpicBoon},
	"Boon of the Night Spirit":               {Status: characterBuildResolved, Detail: coverageDetailEpicBoon},
	"Circle of the Land Spells":              {Status: characterBuildResolved, Detail: "Circle terrain enum and subclass spells"},
	"Defense":                                {Status: characterBuildResolved, Detail: coverageDetailFightingStyle},
	"Draconic Ancestry":                      {Status: characterBuildResolved, Detail: "species ancestry enum and feature"},
	"Elven Lineage":                          {Status: characterBuildResolved, Detail: coverageDetailLineage},
	"Fiendish Legacy":                        {Status: characterBuildResolved, Detail: coverageDetailLineage},
	"Gnomish Lineage":                        {Status: characterBuildResolved, Detail: coverageDetailLineage},
	"Great Weapon Fighting":                  {Status: characterBuildResolved, Detail: coverageDetailFightingStyle},
	"Magical Secrets":                        {Status: characterBuildOutOfScope, Detail: "extra spell choices are outside C5"},
	"Mystic Arcanum (level 6 spell)":         {Status: characterBuildOutOfScope, Detail: coverageDetailWarlockCapstone},
	"Mystic Arcanum (level 7 spell)":         {Status: characterBuildOutOfScope, Detail: coverageDetailWarlockCapstone},
	"Mystic Arcanum (level 8 spell)":         {Status: characterBuildOutOfScope, Detail: coverageDetailWarlockCapstone},
	"Mystic Arcanum (level 9 spell)":         {Status: characterBuildOutOfScope, Detail: coverageDetailWarlockCapstone},
	"Primal Order":                           {Status: characterBuildResolved, Detail: "schema enum and class training"},
	"Signature Spells":                       {Status: characterBuildOutOfScope, Detail: "Wizard capstone choices are outside C5"},
	characterFeatSkilled:                     {Status: characterBuildOutOfScope, Detail: "Origin feat proficiencies are outside C5"},
	"Spell Mastery":                          {Status: characterBuildOutOfScope, Detail: "Wizard capstone choices are outside C5"},
	"Agonizing Blast (repeatable)":           {Status: characterBuildOutOfScope, Detail: coverageDetailRepeatableInvocation},
	"Eldritch Spear (repeatable)":            {Status: characterBuildOutOfScope, Detail: coverageDetailRepeatableInvocation},
	"Lessons of the First Ones (repeatable)": {Status: characterBuildOutOfScope, Detail: coverageDetailRepeatableInvocation},
	"Repelling Blast (repeatable)":           {Status: characterBuildOutOfScope, Detail: coverageDetailRepeatableInvocation},
	"Two-Weapon Fighting":                    {Status: characterBuildResolved, Detail: coverageDetailFightingStyle},
}

func CharacterBuildCoverage() map[string]characterBuildCoverageEntry {
	out := make(map[string]characterBuildCoverageEntry, len(characterBuildCoverage))
	for name, entry := range characterBuildCoverage {
		out[name] = entry
	}
	return out
}
