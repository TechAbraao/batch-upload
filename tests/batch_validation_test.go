package tests

import (
	"encoding/json"
	"testing"

	"github.com/TechAbraao/batch-upload/internal"
)

func TestBatchUploadRequestBindingValidation(t *testing.T) {
	maximumUsers := make([]internal.RequestUser, 100)
	for index := range maximumUsers {
		maximumUsers[index] = internal.RequestUser{
			Name:  "User",
			Email: "user@example.com",
		}
	}
	maximumUsersPayload, err := json.Marshal(internal.BatchUploadRequest{Users: maximumUsers})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	usersOverLimit := make([]internal.RequestUser, 101)
	for index := range usersOverLimit {
		usersOverLimit[index] = internal.RequestUser{
			Name:  "User",
			Email: "user@example.com",
		}
	}
	tooManyUsersPayload, err := json.Marshal(internal.BatchUploadRequest{Users: usersOverLimit})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	tests := []struct {
		name    string
		payload string
		wantErr bool
	}{
		{
			name:    "accepts valid batch",
			payload: `{"users":[{"name":"Diana","email":"diana@example.com"}]}`,
		},
		{
			name:    "accepts exactly 100 users",
			payload: string(maximumUsersPayload),
		},
		{
			name:    "requires at least one user",
			payload: `{"users":[]}`,
			wantErr: true,
		},
		{
			name:    "rejects more than 100 users",
			payload: string(tooManyUsersPayload),
			wantErr: true,
		},
		{
			name:    "validates nested user email",
			payload: `{"users":[{"name":"Diana","email":"invalid"}]}`,
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var request internal.BatchUploadRequest
			err := bindJSONForTest(t, test.payload, &request)
			if (err != nil) != test.wantErr {
				t.Fatalf("ShouldBindJSON() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}
