package dns

import (
	"context"
	"errors"
	"testing"
	"time"
	"fmt"
)

func TestLookupIP(t *testing.T) {
	t.Run("unknown", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		_, err := LookupIP(ctx, "1.1.1.1:53", "unknown.sia.host")
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected %q, got %q", ErrNotFound, err)
		}
	})

	t.Run("host", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		res, err := LookupIP(ctx, "1.1.1.1:53", "nomad.sia.host")
		if err != nil {
			t.Fatal(err)
		} else if len(res) == 0 {
			t.Fatal("expected results")
		}
	})

	t.Run("host2", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		res, err := LookupIP(ctx, "1.1.1.1:53", "m9ngsjhdqvvdo4l133lm82rer1biiq72s5metc21i6aibbs4k69g.sia.host:9684")
		if err != nil {
			t.Fatal(err)
		} else if len(res) == 0 {
			t.Fatal("expected results")
		}
		fmt.Printf("%+v\n", res)
	})
}
