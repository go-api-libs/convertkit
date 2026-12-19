package convertkit_test

import (
	"testing"

	"github.com/go-api-libs/convertkit/pkg/convertkit"
)

func TestError(t *testing.T) {
	t.Parallel()

	err := &convertkit.Error{Err: "Authorization Failed", Message: "API Key not present"}
	if got, want := err.Error(), "Authorization Failed: API Key not present"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
