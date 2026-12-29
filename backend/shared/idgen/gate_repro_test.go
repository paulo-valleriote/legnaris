package idgen_test

import (
	"os"
	"testing"
)

func TestGateReproDeliberateFailure(t *testing.T) {
	if os.Getenv("DATABASE_URI") != "" {
		t.Fatal("LGN-697: deliberate failure in the race job only")
	}
}
