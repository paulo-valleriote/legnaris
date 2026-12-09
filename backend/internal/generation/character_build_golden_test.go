package generation_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"legnaris/backend/internal/generation"
)

const characterBuildGoldenRevision = 1

const characterBuildGoldenPrompt = "80d895965c6ee924e5596ac1bb8243973525e80d479405f2214593e4300094af"

const characterBuildGoldenSchema = "5b918c50c4df14cfec36557f89339c400e9c0eb23416951c9e9ceca13f750665"

func TestCharacterBuildPromptGolden(t *testing.T) {
	selection := generation.Selection{Class: "Wizard", Species: "Human", Background: "Sage", Level: 20, Subclass: "Evoker", Seed: 7, Themes: []string{"fire"}}
	promptHash := sha256.Sum256([]byte(generation.CharacterBuildPrompt(selection)))
	schema, err := generation.CharacterBuildSchema(selection)
	if err != nil {
		t.Fatal(err)
	}
	schemaHash := sha256.Sum256(schema)
	prompt := hex.EncodeToString(promptHash[:])
	schemaText := hex.EncodeToString(schemaHash[:])
	if generation.CharacterBuildPromptRevision == characterBuildGoldenRevision {
		if prompt != characterBuildGoldenPrompt || schemaText != characterBuildGoldenSchema {
			t.Fatalf("the character build prompt or schema changed; bump CharacterBuildPromptRevision and update the goldens")
		}
	}
	if generation.CharacterBuildPromptRevision != characterBuildGoldenRevision {
		t.Fatalf("update characterBuildGoldenRevision to %d and the goldens", generation.CharacterBuildPromptRevision)
	}
	if prompt != characterBuildGoldenPrompt || schemaText != characterBuildGoldenSchema {
		t.Fatalf("update the character build goldens")
	}
}
