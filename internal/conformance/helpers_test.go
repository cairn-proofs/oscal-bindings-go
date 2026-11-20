package conformance

import (
	"encoding/json"
	"testing"
)

func mustCase(t testing.TB, text string) Case {
	t.Helper()
	var c Case
	if err := json.Unmarshal([]byte(text), &c); err != nil {
		t.Fatal(err)
	}
	return c
}
