package db

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestRESTAPIKeysAreRevokedOrDeletedLikeMCPTokens(t *testing.T) {
	database, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "keys.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := database.AutoMigrate(&RESTAPIKey{}); err != nil {
		t.Fatal(err)
	}
	store := NewRESTAPIKeyStore(database)
	key, secret, err := store.Create(t.Context(), "automation")
	if err != nil {
		t.Fatal(err)
	}
	if !store.Authenticate(t.Context(), secret) {
		t.Fatal("new key does not authenticate")
	}
	if err := store.Revoke(t.Context(), key.ID); err != nil {
		t.Fatal(err)
	}
	if store.Authenticate(t.Context(), secret) {
		t.Fatal("revoked key still authenticates")
	}
	keys, err := store.List(t.Context())
	if err != nil || len(keys) != 1 || keys[0].RevokedAt == nil {
		t.Fatalf("revoked key is not kept as revoked: %v %v", keys, err)
	}
	if err := store.Revoke(t.Context(), key.ID); !errors.Is(err, ErrRESTAPIKeyNotFound) {
		t.Fatalf("second revoke returned %v", err)
	}
	if err := store.Delete(t.Context(), key.ID); err != nil {
		t.Fatal(err)
	}
	if keys, err := store.List(t.Context()); err != nil || len(keys) != 0 {
		t.Fatalf("deleted key is still stored: %v %v", keys, err)
	}
	if err := store.Delete(t.Context(), key.ID); !errors.Is(err, ErrRESTAPIKeyNotFound) {
		t.Fatalf("second delete returned %v", err)
	}
}
