package cli

import (
	"errors"
	"strings"
	"testing"

	"github.com/mairesse24/ExcluDB/internal/engine"
)

func TestRunStopsOnPersistenceError(t *testing.T) {
	failure := errors.New("sync failed")
	db := engine.New(func(batch []engine.Mutation) error {
		m := batch[0]
		if m.Kind == engine.MutationDelete {
			return failure
		}
		return nil
	})
	var stdout strings.Builder
	err := Run(strings.NewReader("SET key old\nDEL key\nSET other new\n"), &stdout, db)
	if !errors.Is(err, failure) || stdout.String() != "OK\n" {
		t.Fatalf("Run = %v with stdout %q, want persistence error and SET reply only", err, stdout.String())
	}
	if value, found, _ := db.Get("key"); !found || value != "old" || db.Exists("other") {
		t.Fatal("failed deletion or subsequent command changed the index")
	}
}
