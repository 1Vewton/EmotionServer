package manager

import (
	"testing"
	"time"

	"github.com/1Vewton/EmotionServer/internal/ocean"
	"github.com/1Vewton/EmotionServer/internal/profile"
	"github.com/1Vewton/EmotionServer/pkg/database"
	"github.com/1Vewton/EmotionServer/pkg/databasetype"
	"github.com/google/uuid"
)

// inList checks if certain string is in a string list
func inList(
	t *testing.T,
	content string,
	singleString string,
	stringList []string,
) {
	for _, selectedString := range stringList {
		if selectedString == singleString {
			return
		}
	}
	t.Fatalf(
		"%s does not exists in the list of %s",
		singleString,
		content,
	)
}

// TestContextManager tests the context manager
func TestContextManager(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	// Initialize databases
	redisclient := database.NewRedisConfig(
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
	db, err := database.Connect(
		":memory:",
		databasetype.Sqlite,
		&profile.AgentProfile{},
	)
	if err != nil {
		t.Fatal(err)
	}
	// Initialize managers
	emotionManager := NewEmotionManager(
		redisclient,
	)
	profileToContextManager := NewProfileToContextManager(
		redisclient,
	)
	agentProfileManager := NewAgentProfileManager(
		db,
	)
	contextManager := NewContextManager(
		profileToContextManager,
		emotionManager,
		agentProfileManager,
	)
	// Create agent
	agentKey := uuid.NewString()
	agentProfile, err := profile.NewAgentProfile(
		agentKey,
		ocean.NewPersonality(
			0.0,
			0.0,
			0.0,
			0.0,
			0.0,
		),
		5*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}
	err = agentProfileManager.AddNewAgentProfile(
		ctx,
		agentProfile,
	)
	if err != nil {
		t.Fatal(err)
	}
	// NewContext
	contextID := uuid.NewString()
	contextKey, err := contextManager.NewContext(
		ctx,
		agentKey,
		contextID,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	contextExists, err := contextManager.HasContext(
		ctx,
		agentKey,
		contextKey,
	)
	if err != nil {
		t.Fatal(
			err,
		)
	}
	if !contextExists {
		t.Fatalf(
			"expected context with key %s to exist",
			contextKey,
		)
	}
	_, err = contextManager.NewContext(
		ctx,
		agentKey,
		contextID,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	contextsForAgent, err := contextManager.GetContextsInProfile(
		ctx,
		agentKey,
	)
	if err != nil {
		t.Fatal(err)
	}
	inList(
		t,
		"contexts",
		contextKey,
		contextsForAgent,
	)
	err = contextManager.DeleteContext(
		ctx,
		agentKey,
		contextKey,
	)
	if err != nil {
		t.Fatal(err)
	}
	contextExistsAfterDeletopm, err := contextManager.HasContext(
		ctx,
		agentKey,
		contextKey,
	)
	if err != nil {
		t.Fatal(err)
	}
	if contextExistsAfterDeletopm {
		t.Fatalf(
			"expected context with key %s to get deleted",
			contextKey,
		)
	}
}
