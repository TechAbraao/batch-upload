package tests

import (
	"testing"

	"github.com/TechAbraao/batch-upload/internal"
)

func TestRequestUserBindingValidation(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		wantErr bool
	}{
		{
			name:    "accepts valid user",
			payload: `{"name":"Diana","email":"diana@example.com"}`,
		},
		{
			name:    "requires name",
			payload: `{"email":"diana@example.com"}`,
			wantErr: true,
		},
		{
			name:    "requires email",
			payload: `{"name":"Diana"}`,
			wantErr: true,
		},
		{
			name:    "rejects malformed email",
			payload: `{"name":"Diana","email":"not-an-email"}`,
			wantErr: true,
		},
		{
			name:    "rejects malformed JSON",
			payload: `{"name":"Diana","email":`,
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var request internal.RequestUser
			err := bindJSONForTest(t, test.payload, &request)
			if (err != nil) != test.wantErr {
				t.Fatalf("ShouldBindJSON() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}
