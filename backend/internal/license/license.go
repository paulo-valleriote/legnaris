package license

type ID string

const (
	Own   ID = "own"
	CCBY4 ID = "cc-by-4.0"
	ORC   ID = "orc"
)

const (
	ORCNotice      = "This product is licensed under the ORC License held in the Library of Congress at TX 9-307-067 and available online at various locations including www.chaosium.com/orclicense, www.azoralaw.com/orclicense, www.gencon.com/orclicense and others. All warranties are disclaimed as set forth therein."
	ORCAttribution = "This product is based on the following Licensed Material: \"Basic Roleplaying: Universal Game Engine,\" copyright \u00a9 2024 Chaosium Inc., by Jason Durall and Steve Perrin."
	SRDAttribution = "This work includes material from the System Reference Document 5.2.1 (\"SRD 5.2.1\") by Wizards of the Coast LLC, available at https://www.dndbeyond.com/srd. The SRD 5.2.1 is licensed under the Creative Commons Attribution 4.0 International License, available at https://creativecommons.org/licenses/by/4.0/legalcode."
)

type Section struct {
	ID               ID     `json:"id"`
	Title            string `json:"title"`
	Notice           string `json:"notice"`
	Attribution      string `json:"attribution,omitempty"`
	Changes          string `json:"changes,omitempty"`
	ReservedMaterial string `json:"reserved_material"`
}

var sections = []Section{
	{
		ID:               CCBY4,
		Title:            "System Reference Document 5.2.1 (CC-BY-4.0)",
		Notice:           SRDAttribution,
		Changes:          "Legnaris adapts SRD 5.2.1 rules into sheet fields, formulas and labels; rule text is shortened and the name of the publisher's game is removed.",
		ReservedMaterial: "The Legnaris name, logo, interface, original template text and artwork are Reserved Material.",
	},
	{
		ID:               ORC,
		Title:            "Basic Roleplaying (ORC)",
		Notice:           ORCNotice,
		Attribution:      ORCAttribution,
		ReservedMaterial: "The Legnaris name, logo, interface, original template text and artwork are Reserved Material. Basic Roleplaying and the Chaosium Product Identity marks, including Call of Cthulhu, Chaosium, RuneQuest, Pendragon, Fantasy World, Futureworld and Superworld, are Product Identity of Chaosium Inc.",
	},
}

func Sections() []Section {
	return append([]Section(nil), sections...)
}

func Valid(id ID) bool {
	switch Normalize(id) {
	case Own, CCBY4, ORC:
		return true
	default:
		return false
	}
}

func Normalize(id ID) ID {
	if id == "" {
		return Own
	}
	return id
}
