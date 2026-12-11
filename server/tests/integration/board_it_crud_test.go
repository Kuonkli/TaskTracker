//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"task-tracker/internal/models"
	"task-tracker/internal/repository"
	pkg "task-tracker/pkg/parser"
)

// IT-03: создание дорожки и сохранение AST в JSONB.
func TestBoardRepository_Integration_IT03_LaneASTStoredAsJSONB(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	_, project, _, _ := createUserProjectStatus(t, db)

	node, err := pkg.NewRuleParser("priority = 'high'").Parse()
	if err != nil {
		t.Fatalf("parse rule: %v", err)
	}
	raw, err := json.Marshal(node)
	if err != nil {
		t.Fatalf("marshal AST: %v", err)
	}

	lane := models.Lane{
		ID:            uuid.New(),
		ProjectID:     project.ID,
		Title:         "High",
		Position:      1,
		Color:         "#ff0000",
		RuleCondition: raw,
	}
	if err := repo.CreateLane(ctx, &lane); err != nil {
		t.Fatalf("CreateLane: %v", err)
	}

	got, err := repo.GetLaneByID(ctx, lane.ID)
	if err != nil {
		t.Fatalf("GetLaneByID: %v", err)
	}
	var ast map[string]any
	if err := json.Unmarshal(got.RuleCondition, &ast); err != nil {
		t.Fatalf("stored rule is not valid JSONB: %v raw=%s", err, string(got.RuleCondition))
	}
	if ast["field"] != "priority" || ast["operator"] != "=" || ast["value"] != "high" {
		t.Fatalf("unexpected stored AST: %v", ast)
	}
}

// IT-04: чтение AST из БД и генерация SQL.
func TestBoardRepository_Integration_IT04_ReadASTAndGenerateSQL(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	_, project, _, _ := createUserProjectStatus(t, db)

	lane := createLane(t, db, project.ID, "High", 1, `{"field":"priority","operator":"=","value":"high"}`)

	stored, err := repo.GetLaneByID(ctx, lane.ID)
	if err != nil {
		t.Fatalf("GetLaneByID: %v", err)
	}
	sql, joins, requiresGroupBy, err := pkg.NewSQLGenerator().Generate(string(stored.RuleCondition))
	if err != nil {
		t.Fatalf("Generate SQL from stored AST: %v", err)
	}
	if !strings.Contains(sql, "tasks.priority = 'high'") {
		t.Fatalf("unexpected SQL: %s", sql)
	}
	if len(joins) != 0 {
		t.Fatalf("unexpected joins: %v", joins)
	}
	if requiresGroupBy {
		t.Fatalf("priority condition must not require GROUP BY")
	}
}

// IT-05: редактирование параметров и правила дорожки.
func TestBoardRepository_Integration_IT05_UpdateLaneFieldsAndRule(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	_, project, _, _ := createUserProjectStatus(t, db)

	lane := createLane(t, db, project.ID, "Original", 1, `{"field":"priority","operator":"=","value":"high"}`)

	got, err := repo.GetLaneByID(ctx, lane.ID)
	if err != nil {
		t.Fatalf("GetLaneByID: %v", err)
	}
	node, err := pkg.NewRuleParser("priority = 'low'").Parse()
	if err != nil {
		t.Fatalf("parse new rule: %v", err)
	}
	raw, err := json.Marshal(node)
	if err != nil {
		t.Fatalf("marshal new rule: %v", err)
	}
	desc := "updated description"
	got.Title = "Updated"
	got.Description = &desc
	got.Color = "#00ff00"
	got.RuleCondition = raw
	if err := repo.UpdateLane(ctx, got); err != nil {
		t.Fatalf("UpdateLane: %v", err)
	}

	reread, err := repo.GetLaneByID(ctx, lane.ID)
	if err != nil {
		t.Fatalf("re-read lane: %v", err)
	}
	if reread.Title != "Updated" {
		t.Fatalf("title not updated: %q", reread.Title)
	}
	if reread.Description == nil || *reread.Description != desc {
		t.Fatalf("description not updated: %v", reread.Description)
	}
	if reread.Color != "#00ff00" {
		t.Fatalf("color not updated: %q", reread.Color)
	}
	var ast map[string]any
	if err := json.Unmarshal(reread.RuleCondition, &ast); err != nil {
		t.Fatalf("stored rule is not JSON: %v", err)
	}
	if ast["field"] != "priority" || ast["value"] != "low" {
		t.Fatalf("rule not updated: %v", ast)
	}
}

// IT-06: удаление дорожки не удаляет задачи.
func TestBoardRepository_Integration_IT06_DeleteLaneKeepsTasks(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	user, project, todo, _ := createUserProjectStatus(t, db)

	taskID := createTask(t, db, project.ID, user.ID, todo.ID, "Task", "high")
	lane := createLane(t, db, project.ID, "High", 1, `{"field":"priority","operator":"=","value":"high"}`)

	if err := repo.DeleteLane(ctx, lane.ID); err != nil {
		t.Fatalf("DeleteLane: %v", err)
	}
	if _, err := repo.GetLaneByID(ctx, lane.ID); err == nil {
		t.Fatalf("lane still exists after delete")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected record not found, got: %v", err)
	}

	var count int64
	mustCount(t, db, &count, "SELECT COUNT(*) FROM tasks WHERE id = ?", taskID)
	if count != 1 {
		t.Fatalf("task must survive lane deletion, count=%d", count)
	}
}

// IT-07: запрет двух дорожек с одинаковой позицией.
func TestBoardRepository_Integration_IT07_LanePositionMustBeUnique(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	_, project, _, _ := createUserProjectStatus(t, db)

	first := models.Lane{ID: uuid.New(), ProjectID: project.ID, Title: "First", Position: 1, Color: "#8b5cf6", RuleCondition: []byte(`{"field":"priority","operator":"=","value":"high"}`)}
	if err := repo.CreateLane(ctx, &first); err != nil {
		t.Fatalf("create first lane: %v", err)
	}
	dup := models.Lane{ID: uuid.New(), ProjectID: project.ID, Title: "Duplicate", Position: 1, Color: "#8b5cf6", RuleCondition: []byte(`{"field":"priority","operator":"=","value":"low"}`)}
	err := repo.CreateLane(ctx, &dup)
	if err == nil {
		t.Fatalf("expected unique position violation")
	}
	if !strings.Contains(err.Error(), "lanes_project_id_position_key") && !strings.Contains(err.Error(), "23505") {
		t.Fatalf("expected position unique constraint violation, got: %v", err)
	}
}

// IT-08: изменение порядка дорожек.
func TestBoardRepository_Integration_IT08_ReorderLanes(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	_, project, _, _ := createUserProjectStatus(t, db)

	l1 := createLane(t, db, project.ID, "L1", 1, `{"field":"priority","operator":"=","value":"high"}`)
	l2 := createLane(t, db, project.ID, "L2", 2, `{"field":"priority","operator":"=","value":"medium"}`)
	l3 := createLane(t, db, project.ID, "L3", 3, `{"field":"priority","operator":"=","value":"low"}`)

	if err := repo.ReorderLanes(ctx, project.ID, map[uuid.UUID]int{l1.ID: 3, l2.ID: 1, l3.ID: 2}); err != nil {
		t.Fatalf("ReorderLanes: %v", err)
	}
	lanes, err := repo.GetLanesByProjectID(ctx, project.ID)
	if err != nil {
		t.Fatalf("GetLanesByProjectID: %v", err)
	}
	if len(lanes) != 3 {
		t.Fatalf("expected 3 lanes, got %d", len(lanes))
	}
	want := []uuid.UUID{l2.ID, l3.ID, l1.ID}
	for i, id := range want {
		if lanes[i].ID != id {
			t.Fatalf("lane order[%d]=%s want %s (all=%v)", i, lanes[i].ID, id, []uuid.UUID{lanes[0].ID, lanes[1].ID, lanes[2].ID})
		}
	}
}

// IT-20: атомарность reorder при ошибке (дубликат позиции).
func TestBoardRepository_Integration_IT20_ReorderLanesAtomicOnError(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	_, project, _, _ := createUserProjectStatus(t, db)

	l1 := createLane(t, db, project.ID, "L1", 1, `{"field":"priority","operator":"=","value":"high"}`)
	l2 := createLane(t, db, project.ID, "L2", 2, `{"field":"priority","operator":"=","value":"low"}`)

	err := repo.ReorderLanes(ctx, project.ID, map[uuid.UUID]int{l1.ID: 1, l2.ID: 1})
	if err == nil {
		t.Fatalf("expected duplicate position error")
	}
	if !strings.Contains(err.Error(), "lanes_project_id_position_key") && !strings.Contains(err.Error(), "23505") {
		t.Fatalf("expected position unique constraint violation, got: %v", err)
	}

	lanes, err := repo.GetLanesByProjectID(ctx, project.ID)
	if err != nil {
		t.Fatalf("GetLanesByProjectID: %v", err)
	}
	if len(lanes) != 2 {
		t.Fatalf("expected 2 lanes, got %d", len(lanes))
	}
	if lanes[0].ID != l1.ID || lanes[0].Position != 1 {
		t.Fatalf("original order not preserved: first=%s pos=%d", lanes[0].ID, lanes[0].Position)
	}
	if lanes[1].ID != l2.ID || lanes[1].Position != 2 {
		t.Fatalf("original order not preserved: second=%s pos=%d", lanes[1].ID, lanes[1].Position)
	}
}
