package idgen_test

import "testing"

func TestDeliberateGateFailure(t *testing.T) {
	t.Fatal("LGN-697: deliberate failure to verify the gate")
}
