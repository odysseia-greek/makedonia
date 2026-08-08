package philia

import (
	"testing"

	v1 "github.com/odysseia-greek/makedonia/hefaistion/gen/go/v1"
)

func TestNormalizeRandomAmount(t *testing.T) {
	tests := []struct {
		name    string
		request *v1.RandomExtendedWordsRequest
		want    int32
	}{
		{name: "defaults", request: nil, want: defaultRandomAmount},
		{name: "requested", request: &v1.RandomExtendedWordsRequest{Amount: 12}, want: 12},
		{name: "invalid value uses default", request: &v1.RandomExtendedWordsRequest{Amount: -1}, want: defaultRandomAmount},
		{name: "amount is capped", request: &v1.RandomExtendedWordsRequest{Amount: 1000}, want: maxRandomAmount},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizeRandomAmount(tt.request); got != tt.want {
				t.Fatalf("normalizeRandomAmount() = %d, want %d", got, tt.want)
			}
		})
	}
}
