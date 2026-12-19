package db

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

const (
	restAPIKeyPrefix = "hideck_api_"
	restAPIKeyBytes  = 32
)

var ErrRESTAPIKeyNotFound = errors.New("REST API key not found")

type RESTAPIKey struct {
	ID        string     `json:"id" gorm:"primaryKey"`
	Name      string     `json:"name"`
	Prefix    string     `json:"prefix"`
	Digest    string     `json:"-" gorm:"uniqueIndex;not null"`
	CreatedAt time.Time  `json:"created_at"`
	RevokedAt *time.Time `json:"revoked_at"`
}

func (RESTAPIKey) TableName() string { return "rest_api_keys" }

type RESTAPIKeyStore struct{ database *gorm.DB }

// IsRESTAPIKey reports whether a bearer credential has the REST API key shape,
// so callers can tell it apart from a web session token.
func IsRESTAPIKey(secret string) bool { return strings.HasPrefix(secret, restAPIKeyPrefix) }

func NewRESTAPIKeyStore(database *gorm.DB) *RESTAPIKeyStore {
	return &RESTAPIKeyStore{database: database}
}

func (s *RESTAPIKeyStore) Create(ctx context.Context, name string) (RESTAPIKey, string, error) {
	var random [restAPIKeyBytes]byte
	if _, err := rand.Read(random[:]); err != nil {
		return RESTAPIKey{}, "", err
	}
	secret := restAPIKeyPrefix + base64.RawURLEncoding.EncodeToString(random[:])
	key := RESTAPIKey{
		ID: rand.Text(), Name: name, Prefix: secret[:len(restAPIKeyPrefix)+6],
		Digest: restAPIKeyDigest(secret), CreatedAt: time.Now().UTC(),
	}
	if err := s.database.WithContext(ctx).Create(&key).Error; err != nil {
		return RESTAPIKey{}, "", err
	}
	return key, secret, nil
}

func (s *RESTAPIKeyStore) List(ctx context.Context) ([]RESTAPIKey, error) {
	keys := []RESTAPIKey{}
	err := s.database.WithContext(ctx).Order("created_at DESC, id DESC").Find(&keys).Error
	return keys, err
}

func (s *RESTAPIKeyStore) Authenticate(ctx context.Context, secret string) bool {
	if !IsRESTAPIKey(secret) || len(secret) != len(restAPIKeyPrefix)+base64.RawURLEncoding.EncodedLen(restAPIKeyBytes) {
		return false
	}
	var key RESTAPIKey
	return s.database.WithContext(ctx).Select("id").Where("digest = ? AND revoked_at IS NULL", restAPIKeyDigest(secret)).Take(&key).Error == nil
}

// Revoke keeps the record for reference, but the key stops working immediately.
func (s *RESTAPIKeyStore) Revoke(ctx context.Context, id string) error {
	result := s.database.WithContext(ctx).Model(&RESTAPIKey{}).Where("id = ? AND revoked_at IS NULL", id).Update("revoked_at", time.Now().UTC())
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrRESTAPIKeyNotFound
	}
	return nil
}

// Delete removes an active or revoked key record; an active key stops working immediately.
func (s *RESTAPIKeyStore) Delete(ctx context.Context, id string) error {
	result := s.database.WithContext(ctx).Where("id = ?", id).Delete(&RESTAPIKey{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrRESTAPIKeyNotFound
	}
	return nil
}

func restAPIKeyDigest(secret string) string {
	digest := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(digest[:])
}
