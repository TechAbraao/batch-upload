package tests

import (
	"errors"
	"testing"

	"github.com/TechAbraao/batch-upload/internal"
)

func TestParseBindError(t *testing.T) {
	var request internal.RequestUser
	validationErr := bindJSONForTest(t, `{"name":"Diana","email":"invalid"}`, &request)
	if validationErr == nil {
		t.Fatal("ShouldBindJSON() error = nil, want validation error")
	}

	got := internal.ParseBindError(validationErr)
	want := []string{"Validação do campo 'Email' falhou na tag 'email'"}
	if len(got) != len(want) || got[0] != want[0] {
		t.Fatalf("ParseBindError() = %v, want %v", got, want)
	}

	got = internal.ParseBindError(errors.New("malformed JSON"))
	want = []string{"malformed JSON"}
	if len(got) != len(want) || got[0] != want[0] {
		t.Fatalf("ParseBindError() for non-validation error = %v, want %v", got, want)
	}
}
