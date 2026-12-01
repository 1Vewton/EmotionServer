package manager

import (
	"testing"

	"github.com/1Vewton/EmotionServer/pkg/database"
	"github.com/google/uuid"
)

// TestProfileToContextCRUD tests the CRUD for profile to contexxt
func TestProfileToContextCRUD(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	testClient := database.NewRedisConfig(
		"localhost:6379",
		"",
	).WithDialTimeout(
		5,
	).WithReadTimeout(
		5,
	).WithMaxRetries(
		3,
	).WithMaxRetryBackoff(
		5,
	).WithMinRetryBackoff(
		3,
	).ToClient()
	agentKey := uuid.NewString()
	contextKeys := []string{
		uuid.NewString(),
	}
	profileToContextManager := NewProfileToContextManager(
		testClient,
	)
	for _, contextKey := range contextKeys {
		err := profileToContextManager.AddContext(
			ctx,
			agentKey,
			contextKey,
		)
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, contextKey := range contextKeys {
		profileToContextManager.ContextExistsWithAgentProfile(
			ctx,
			agentKey,
			contextKey,
		)
	}
}
