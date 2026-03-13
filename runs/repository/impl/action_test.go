package impl

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/datatypes"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/flyteorg/flyte/v2/gen/go/flyteidl2/common"
	"github.com/flyteorg/flyte/v2/runs/repository/models"
)

func setupActionTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&models.Action{}))
	return db
}

func TestListActionsFiltersByRunName(t *testing.T) {
	db := setupActionTestDB(t)
	repo := NewActionRepo(db)
	ctx := context.Background()

	parentA := "script-action-a"
	parentB := "script-action-b"

	require.NoError(t, db.Create(&models.Action{
		Org:              "dataflight",
		Project:          "dataflight",
		Domain:           "development",
		Name:             "child-action-a",
		ParentActionName: &parentA,
		ActionSpec: datatypes.JSON([]byte(`{
			"action_id": {"run": {"name": "run-a"}},
			"spec": {"task": {"id": {"name": "compute_env.run_task"}, "spec": {"short_name": "config_0"}}}
		}`)),
	}).Error)
	require.NoError(t, db.Create(&models.Action{
		Org:              "dataflight",
		Project:          "dataflight",
		Domain:           "development",
		Name:             "child-action-b",
		ParentActionName: &parentB,
		ActionSpec: datatypes.JSON([]byte(`{
			"action_id": {"run": {"name": "run-b"}},
			"spec": {"task": {"id": {"name": "compute_env.run_task"}, "spec": {"short_name": "config_1"}}}
		}`)),
	}).Error)

	actions, nextToken, err := repo.ListActions(ctx, &common.RunIdentifier{
		Org:     "dataflight",
		Project: "dataflight",
		Domain:  "development",
		Name:    "run-a",
	}, 10, "")
	require.NoError(t, err)
	assert.Empty(t, nextToken)
	require.Len(t, actions, 1)
	assert.Equal(t, "child-action-a", actions[0].Name)
	assert.Equal(t, "run-a", actions[0].GetRunName())
}

func TestUpdateActionPhaseClampsEndedAtOnSQLite(t *testing.T) {
	db := setupActionTestDB(t)
	repo := NewActionRepo(db)
	ctx := context.Background()

	createdAt := time.Date(2026, time.March, 10, 19, 0, 0, 500000000, time.UTC)
	require.NoError(t, db.Create(&models.Action{
		Org:       "dataflight",
		Project:   "dataflight",
		Domain:    "development",
		Name:      "action-clamp",
		Phase:     int32(common.ActionPhase_ACTION_PHASE_RUNNING),
		CreatedAt: createdAt,
		UpdatedAt: createdAt,
		ActionSpec: datatypes.JSON([]byte(`{
			"action_id": {"run": {"name": "run-a"}}
		}`)),
	}).Error)

	endTime := createdAt.Add(-1 * time.Second)
	actionID := &common.ActionIdentifier{
		Run: &common.RunIdentifier{
			Org:     "dataflight",
			Project: "dataflight",
			Domain:  "development",
			Name:    "run-a",
		},
		Name: "action-clamp",
	}

	require.NoError(t, repo.UpdateActionPhase(ctx, actionID, common.ActionPhase_ACTION_PHASE_SUCCEEDED, &endTime))

	var action models.Action
	require.NoError(t, db.First(&action, "name = ?", "action-clamp").Error)
	require.True(t, action.EndedAt.Valid)
	assert.False(t, action.EndedAt.Time.Before(createdAt))
	assert.Equal(t, createdAt.UTC(), action.EndedAt.Time.UTC())
}
