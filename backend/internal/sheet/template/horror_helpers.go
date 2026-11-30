package template

func boundedNumber(label string, def, lo, hi float64) FieldNode {
	node := numField(label, def)
	node.Schema.Min = &lo
	node.Schema.Max = &hi
	return node
}

func cappedCalcField(label, formula string, lo, hi float64, deps ...[]string) FieldNode {
	node := calcField(label, formula, deps...)
	node.Schema.Min = &lo
	node.Schema.Max = &hi
	return node
}

func horrorSkillGroup() FieldGroup {
	group := make(FieldGroup, len(horrorSkills))
	for _, skill := range horrorSkills {
		group[skill.key] = boundedNumber(skill.label, skill.base, 0, 100)
	}
	return group
}

func horrorSkillOrder() []string {
	order := make([]string, len(horrorSkills))
	for i, skill := range horrorSkills {
		order[i] = skill.key
	}
	return order
}

func horrorWeaponGroup() FieldGroup {
	group := make(FieldGroup, len(horrorWeaponKeys))
	for _, key := range horrorWeaponKeys {
		group[key] = FieldNode{
			Label: "Weapon " + key[len(key)-1:],
			Children: FieldGroup{
				"name":         textFieldWithLimit("Name", 40),
				"skill":        boundedNumber("Skill", 0, 0, 100),
				"damage":       textFieldWithLimit("Damage", 40),
				horrorNotesKey: textFieldWithLimit("Notes", 60),
			},
			Order: []string{"name", "skill", "damage", horrorNotesKey},
		}
	}
	return group
}
