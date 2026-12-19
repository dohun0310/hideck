package db

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// legacyRESTAPIKey is the row shape written by the version that revoked keys in place.
type legacyRESTAPIKey struct {
	ID        string `gorm:"primaryKey"`
	Name      string
	Prefix    string
	Digest    string `gorm:"uniqueIndex;not null"`
	CreatedAt time.Time
	RevokedAt *time.Time
}

func (legacyRESTAPIKey) TableName() string { return "rest_api_keys" }

func TestRevokedRESTAPIKeysFromEarlierVersionsAreDeletedOnUpgrade(t *testing.T) {
	database, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "keys.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := database.AutoMigrate(&legacyRESTAPIKey{}); err != nil {
		t.Fatal(err)
	}
	store := NewRESTAPIKeyStore(database)
	kept, keptSecret, err := store.Create(t.Context(), "kept")
	if err != nil {
		t.Fatal(err)
	}
	revoked, revokedSecret, err := store.Create(t.Context(), "revoked")
	if err != nil {
		t.Fatal(err)
	}
	if err := database.Model(&legacyRESTAPIKey{}).Where("id = ?", revoked.ID).Update("revoked_at", time.Now()).Error; err != nil {
		t.Fatal(err)
	}
	if err := database.AutoMigrate(&RESTAPIKey{}); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := PurgeRevokedRESTAPIKeys(database); err != nil {
			t.Fatal(err)
		}
	}
	if store.Authenticate(t.Context(), revokedSecret) {
		t.Fatal("a key revoked before the upgrade works again")
	}
	if !store.Authenticate(t.Context(), keptSecret) {
		t.Fatal("an active key stopped working after the upgrade")
	}
	keys, err := store.List(t.Context())
	if err != nil || len(keys) != 1 || keys[0].ID != kept.ID {
		t.Fatalf("unexpected keys after upgrade: %v %v", keys, err)
	}
	if err := store.Delete(t.Context(), kept.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete(t.Context(), kept.ID); err != ErrRESTAPIKeyNotFound {
		t.Fatalf("second delete returned %v", err)
	}
}
