package auth_test

import (
	"errors"
	"net/http"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/config"
	"dwb-courses/internal/database"
)

const (
	loginPath    = "/api/v1/auth/login"
	logoutPath   = "/api/v1/auth/logout"
	validatePath = "/api/v1/auth/validate"
	createPath   = "/api/v1/auth/create-user"

	anaName   = "Ana"
	anaEmail  = "ana@example.com"
	anaPhrase = "contraseña-segura"
	luisName  = "Luis"
	luisEmail = "luis@example.com"
	trueData  = "true"

	successMessage = "Success"
)

// newApp mounts the auth routes; configure, when set, changes the config
// before the routes read it.
func newApp(
	t *testing.T,
	configure func(*config.Config),
) (*apitest.App, *auth.Hasher) {
	t.Helper()

	if configure == nil {
		configure = func(*config.Config) {}
	}

	hasher := auth.NewTestHasher(t)
	app := apitest.New(
		t,
		auth.Router,
		apitest.WithHasher(hasher),
		apitest.WithConfig(configure),
	)

	return app, hasher
}

// addAna stores the user Ana with role and the password anaPhrase.
func addAna(
	t *testing.T,
	app *apitest.App,
	hasher *auth.Hasher,
	role auth.Role,
) {
	t.Helper()

	hash, err := hasher.Hash(t.Context(), anaPhrase)
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}

	userID := uuid.Must(uuid.NewV7())
	if _, err := database.New(app.Server.DB()).CreateUser(
		t.Context(),
		database.CreateUserParams{
			ID:           userID[:],
			Name:         anaName,
			Email:        anaEmail,
			Role:         string(role),
			PasswordHash: hash,
		},
	); err != nil {
		t.Fatalf("CreateUser(%s) error = %v", anaEmail, err)
	}
}

// sessionCookie returns the session cookie res sets, or nil.
func sessionCookie(app *apitest.App, res apitest.Response) *http.Cookie {
	for _, cookie := range res.Cookies {
		if cookie.Name == app.Server.Cfg().Auth.CookieName {
			return cookie
		}
	}

	return nil
}

var errStorageDown = errors.New("storage down")

// failingStorage is the real session storage until fail is called; then its
// Get and Delete return errStorageDown.
type failingStorage struct {
	fiber.Storage

	mu     sync.Mutex
	failed bool
}

func (s *failingStorage) Get(key string) ([]byte, error) {
	if err := s.err(); err != nil {
		return nil, err
	}

	return s.Storage.Get(key)
}

func (s *failingStorage) Delete(key string) error {
	if err := s.err(); err != nil {
		return err
	}

	return s.Storage.Delete(key)
}

func (s *failingStorage) fail() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.failed = true
}

func (s *failingStorage) err() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.failed {
		return errStorageDown
	}

	return nil
}

// newFailingStorageApp is newApp over a failingStorage.
func newFailingStorageApp(
	t *testing.T,
) (*apitest.App, *auth.Hasher, *failingStorage) {
	t.Helper()

	storage := &failingStorage{Storage: nil, mu: sync.Mutex{}, failed: false}
	hasher := auth.NewTestHasher(t)
	app := apitest.New(
		t,
		auth.Router,
		apitest.WithHasher(hasher),
		apitest.WithStorage(func(inner fiber.Storage) fiber.Storage {
			storage.Storage = inner

			return storage
		}),
	)

	return app, hasher, storage
}
