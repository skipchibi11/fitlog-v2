package persistence

import (
	"context"
	"strings"
	"testing"
)

func TestNewPoolDoesNotLeakInvalidURL(t *testing.T) {
	_, err := NewPool(context.Background(), "postgres://user:secret@localhost:notaport/db")
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "user") {
		t.Errorf("error leaks the connection string: %v", err)
	}
}
