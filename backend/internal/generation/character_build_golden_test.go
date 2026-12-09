package generation_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"legnaris/backend/internal/generation"
)

const characterBuildGoldenRevision = 3

const characterBuildGoldenPrompt = "69f21d0cb97358e21ca3b71853661e265723bdb4837c0bbe9eee2d5043ec90f0"

const characterBuildGoldenSchema = "7fdf6f33e9be8ab0b097cd51b7337ca816deb1e63687715ec6034617fac98aa9"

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
