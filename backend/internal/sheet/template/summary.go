package template

func (t *Template) ClassLevelPaths() (class, level Path, ok bool) {
	if t == nil || t.ClassSubclass == nil {
		return nil, nil, false
	}
	classLeaf := generatedLeafAt(t.Fields, t.ClassSubclass.Class)
	levelLeaf := generatedLeafAt(t.Fields, t.ClassSubclass.Level)
	if classLeaf == nil || levelLeaf == nil || classLeaf.Type != fieldTypeText || levelLeaf.Type != fieldTypeNumber {
		return nil, nil, false
	}
	return Path(t.ClassSubclass.Class), Path(t.ClassSubclass.Level), true
}

func ChallengeRatingPath(tmpl *Template) (Path, bool) {
	if !HasChallengeRating(tmpl) {
		return nil, false
	}
	return Path{fifthIdentitySection, fifthChallengeRatingKey}, true
}
