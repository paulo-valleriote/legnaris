package generation

import (
	"hash/fnv"
	"strconv"

	"legnaris/backend/internal/sheet/catalog"
)

func characterSeededIndex(seed int64, salt string, count int) int {
	if count <= 1 {
		return 0
	}
	hash := fnv.New64a()
	_, _ = hash.Write([]byte(strconv.FormatInt(seed, 10) + "|" + salt))
	return int(hash.Sum64() % uint64(count))
}

func characterSeededOption(options []string, seed int64, salt string) string {
	if len(options) == 0 {
		return ""
	}
	return options[characterSeededIndex(seed, salt, len(options))]
}

func characterFillEnumSeeded(field *string, options []string, seed int64, salt string, violations *int) {
	if len(options) == 0 {
		return
	}
	if canonical, ok := characterCanonicalOption(*field, options); ok {
		*field = canonical
		return
	}
	(*violations)++
	*field = characterSeededOption(options, seed, salt)
}

func characterFillUnusedEnumSeeded(field *string, options []string, used map[string]bool, seed int64, salt string, violations *int) {
	if len(options) == 0 {
		return
	}
	if canonical, ok := characterCanonicalOption(*field, options); ok && !used[canonical] {
		*field = canonical
		used[canonical] = true
		return
	}
	(*violations)++
	*field = characterSeededOption(characterUnusedOptions(options, used), seed, salt)
	if *field != "" {
		used[*field] = true
	}
}

func characterUnusedOptions(options []string, used map[string]bool) []string {
	out := make([]string, 0, len(options))
	for _, option := range options {
		if !used[option] {
			out = append(out, option)
		}
	}
	return out
}

func characterFirstUnusedOptionsSeeded(options []string, used map[string]bool, count int, seed int64, salt string) []string {
	available := characterUnusedOptions(options, used)
	if count > len(available) {
		count = len(available)
	}
	out := make([]string, 0, count)
	for len(out) < count {
		option := characterSeededOption(available, seed, salt+"|"+strconv.Itoa(len(out)))
		out = append(out, option)
		available = characterOptionsExcept(available, option)
	}
	return out
}

func characterFillProficientSkillSeeded(field *string, options []string, background catalog.Background, build *CharacterBuild, seed int64, salt string, violations *int) {
	proficient := map[string]bool{}
	for _, skill := range background.Skills {
		proficient[skill] = true
	}
	for _, skill := range build.Skills {
		proficient[skill] = true
	}
	for _, skill := range []string{build.Skillful, build.KeenSenses, build.PrimalKnowledge} {
		if skill != "" {
			proficient[skill] = true
		}
	}
	if canonical, ok := characterCanonicalOption(*field, options); ok && proficient[canonical] {
		*field = canonical
		return
	}
	(*violations)++
	candidates := make([]string, 0, len(options))
	for _, option := range options {
		if proficient[option] {
			candidates = append(candidates, option)
		}
	}
	*field = characterSeededOption(candidates, seed, salt)
}
