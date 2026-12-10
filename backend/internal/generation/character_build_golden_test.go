package generation_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"legnaris/backend/internal/generation"
)

const characterBuildGoldenRevision = 4

const characterBuildGoldenPrompt = "d5d0d6cf0af083dc7541de1d408131d24f4356a708cb568f45cbd4b2624be305"

const characterBuildGoldenSchema = "6e0aafc2ac1a49fe4cbc41634488ae05c1eb33618257cdfa5ae67ba89d5cd844"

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
