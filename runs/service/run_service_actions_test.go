package service

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/datatypes"

	"github.com/flyteorg/flyte/v2/gen/go/flyteidl2/common"
	"github.com/flyteorg/flyte/v2/runs/repository/models"
)

func testActionModel() *models.Action {
	parent := "script-node-a"
	started := time.Date(2026, time.March, 10, 17, 4, 35, 0, time.UTC)
	ended := started.Add(28 * time.Second)
	return &models.Action{
		Org:              "dataflight",
		Project:          "dataflight",
		Domain:           "development",
		Name:             "55j8svxo0xosr25vfytnk8eoa",
		ParentActionName: &parent,
		Phase:            int32(common.ActionPhase_ACTION_PHASE_SUCCEEDED),
		ActionSpec: datatypes.JSON([]byte(`{
			"actionId": {"run": {"name": "pipeline-62f154da"}},
			"parentActionName": "script-node-a",
			"task": {
				"id": {"name": "compute_env.run_task"},
				"spec": {
					"shortName": "config_0",
					"taskTemplate": {
						"id": {"name": "compute_env.run_task"},
						"type": "python"
					}
				}
			}
		}`)),
		CreatedAt: started,
		EndedAt:   sql.NullTime{Time: ended, Valid: true},
	}
}

func TestConvertActionToEnrichedProtoIncludesTaskMetadataAndTiming(t *testing.T) {
	svc := &RunService{}
	action := testActionModel()

	enriched := svc.convertActionToEnrichedProto(action)
	require.NotNil(t, enriched)
	require.NotNil(t, enriched.Action)
	require.NotNil(t, enriched.Action.Id)
	require.NotNil(t, enriched.Action.Id.Run)
	require.NotNil(t, enriched.Action.Metadata)
	require.NotNil(t, enriched.Action.Metadata.GetTask())
	require.NotNil(t, enriched.Action.Status)
	require.NotNil(t, enriched.Action.Status.StartTime)
	require.NotNil(t, enriched.Action.Status.EndTime)
	require.NotNil(t, enriched.Action.Status.DurationMs)

	assert.Equal(t, "pipeline-62f154da", enriched.Action.Id.Run.Name)
	assert.Equal(t, "55j8svxo0xosr25vfytnk8eoa", enriched.Action.Id.Name)
	assert.Equal(t, "script-node-a", enriched.Action.Metadata.Parent)
	assert.Equal(t, "config_0", enriched.Action.Metadata.GetTask().ShortName)
	assert.Equal(t, "compute_env.run_task", enriched.Action.Metadata.GetTask().GetId().GetName())
	assert.Equal(t, "python", enriched.Action.Metadata.GetTask().TaskType)
	assert.Equal(t, action.CreatedAt, enriched.Action.Status.StartTime.AsTime().UTC())
	assert.Equal(t, action.EndedAt.Time, enriched.Action.Status.EndTime.AsTime().UTC())
	assert.Equal(t, uint64(28000), enriched.Action.Status.GetDurationMs())
	assert.Equal(t, uint32(1), enriched.Action.Status.Attempts)
}

func TestActionModelToDetailsIncludesTaskMetadataAndTiming(t *testing.T) {
	svc := &RunService{}
	action := testActionModel()
	actionID := &common.ActionIdentifier{
		Run: &common.RunIdentifier{
			Org:     "dataflight",
			Project: "dataflight",
			Domain:  "development",
			Name:    "pipeline-62f154da",
		},
		Name: action.Name,
	}

	details := svc.actionModelToDetails(action, actionID)
	require.NotNil(t, details)
	require.NotNil(t, details.Metadata)
	require.NotNil(t, details.Metadata.GetTask())
	require.NotNil(t, details.Status)
	require.NotNil(t, details.Status.DurationMs)

	assert.Equal(t, "script-node-a", details.Metadata.Parent)
	assert.Equal(t, "config_0", details.Metadata.GetTask().ShortName)
	assert.Equal(t, "python", details.Metadata.GetTask().TaskType)
	assert.Equal(t, uint64(28000), details.Status.GetDurationMs())
	require.Len(t, details.Attempts, 1)
	assert.Equal(t, common.ActionPhase_ACTION_PHASE_SUCCEEDED, details.Attempts[0].Phase)
}

func TestBuildActionStatusFallsBackToUpdatedAtWhenEndedAtMissing(t *testing.T) {
	started := time.Date(2026, time.March, 10, 17, 4, 35, 0, time.UTC)
	updated := started.Add(19 * time.Second)
	action := &models.Action{
		Phase:     int32(common.ActionPhase_ACTION_PHASE_SUCCEEDED),
		CreatedAt: started,
		UpdatedAt: updated,
	}

	status := buildActionStatus(action)
	require.NotNil(t, status.EndTime)
	require.NotNil(t, status.DurationMs)
	assert.Equal(t, updated, status.EndTime.AsTime().UTC())
	assert.Equal(t, uint64(19000), status.GetDurationMs())
}
