package test

import (
	"testing"

	"github.com/go-test/deep"
)

func CheckEqual(t *testing.T, actual, expected interface{}) {
	t.Helper()
	if diff := deep.Equal(actual, expected); diff != nil {
		if len(diff) > 0 {
			for _, d := range diff {
				t.Log("\t -- \t", d)
			}
			t.Error("checkEqual failed.")
		}
	}
}
