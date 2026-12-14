package generation

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCharacterFeatEffects(t *testing.T) {
	tests := []struct {
		id   string
		want characterFeatEffect
	}{
		{id: "alert", want: characterFeatEffect{Initiative: true}},
		{id: "defense", want: characterFeatEffect{AC: 1}},
		{id: "archery", want: characterFeatEffect{RangedAttack: 2}},
		{id: "magic_initiate", want: characterFeatEffect{Resource: "Magic Initiate"}},
		{id: "savage_attacker", want: characterFeatEffect{}},
		{id: "skilled", want: characterFeatEffect{}},
		{id: "ability_score_improvement", want: characterFeatEffect{}},
		{id: "grappler", want: characterFeatEffect{}},
		{id: "great_weapon_fighting", want: characterFeatEffect{}},
		{id: "two_weapon_fighting", want: characterFeatEffect{}},
		{id: "boon_of_combat_prowess", want: characterFeatEffect{}},
		{id: "boon_of_dimensional_travel", want: characterFeatEffect{}},
		{id: "boon_of_fate", want: characterFeatEffect{}},
		{id: "boon_of_irresistible_offense", want: characterFeatEffect{}},
		{id: "boon_of_spell_recall", want: characterFeatEffect{}},
		{id: "boon_of_the_night_spirit", want: characterFeatEffect{}},
		{id: "boon_of_truesight", want: characterFeatEffect{}},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.id, func(t *testing.T) {
			assert.Equal(t, test.want, characterFeatEffectFor(test.id))
		})
	}
}
