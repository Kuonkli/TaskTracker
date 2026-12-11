//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"task-tracker/internal/dto"
	"task-tracker/internal/service"
	"task-tracker/internal/uow"
)

func newBoardService(db *gorm.DB) service.BoardService {
	return service.NewBoardService(uow.NewBoardUoWFactory(db))
}

func TestBoardService_Integration_IT_S1_CreateLaneWithDSLText(t *testing.T) {
	db := openIntegrationDB(t)
	svc := newBoardService(db)
	ctx := context.Background()
	_, project, _, _ := createUserProjectStatus(t, db)

	lane, err := svc.CreateLane(ctx, project.ID, dto.CreateLaneRequest{
		Title:         "High",
		Color:         "#ff0000",
		RuleCondition: "priority = 'high'",
	})
	if err != nil {
		t.Fatalf("CreateLane: %v", err)
	}
	if lane.ID == uuid.Nil || lane.ProjectID != project.ID {
		t.Fatalf("unexpected lane: %+v", lane)
	}
	// stored as AST JSON, not raw text
	var node map[string]any
	if err := json.Unmarshal(lane.RuleCondition, &node); err != nil {
		t.Fatalf("rule not JSON: %v raw=%s", err, string(lane.RuleCondition))
	}
	if node["field"] != "priority" || node["value"] != "high" {
		t.Fatalf("unexpected AST: %v", node)
	}
}

func TestBoardService_Integration_IT_S2_InvalidDSL_NoDBChange(t *testing.T) {
	db := openIntegrationDB(t)
	svc := newBoardService(db)
	ctx := context.Background()
	_, project, _, _ := createUserProjectStatus(t, db)

	var before int64
	mustCount(t, db, &before, "SELECT COUNT(*) FROM lanes WHERE project_id = ?", project.ID)
	_, err := svc.CreateLane(ctx, project.ID, dto.CreateLaneRequest{Title: "Bad", Color: "#ff0000", RuleCondition: "priority ="})
	if err == nil {
		t.Fatalf("expected error")
	}
	var after int64
	mustCount(t, db, &after, "SELECT COUNT(*) FROM lanes WHERE project_id = ?", project.ID)
	if before != after {
		t.Fatalf("lane count changed: before=%d after=%d", before, after)
	}
}

func TestBoardService_Integration_IT_S3_GetBoardFullStructure(t *testing.T) {
	db := openIntegrationDB(t)
	svc := newBoardService(db)
	ctx := context.Background()
	user, project, todo, _ := createUserProjectStatus(t, db)

	// create column via service
	col, err := svc.CreateColumn(ctx, project.ID, dto.CreateColumnRequest{StatusID: todo.ID})
	if err != nil {
		t.Fatalf("CreateColumn: %v", err)
	}
	// create lane via service
	_, err = svc.CreateLane(ctx, project.ID, dto.CreateLaneRequest{Title: "All high", Color: "#00ff00", RuleCondition: "priority = 'high'"})
	if err != nil {
		t.Fatalf("CreateLane: %v", err)
	}
	_ = createTask(t, db, project.ID, user.ID, todo.ID, "T1", "high")
	_ = createTask(t, db, project.ID, user.ID, todo.ID, "T2", "low")

	board, err := svc.GetBoard(ctx, project.ID)
	if err != nil {
		t.Fatalf("GetBoard: %v", err)
	}
	if board.ProjectID != project.ID {
		t.Fatalf("project mismatch")
	}
	if len(board.Columns) != 1 || board.Columns[0].ID != col.ID {
		t.Fatalf("columns mismatch: %+v", board.Columns)
	}
	if len(board.Lanes) != 1 {
		t.Fatalf("lanes count=%d", len(board.Lanes))
	}
	if len(board.Lanes[0].Tasks) != 1 || board.Lanes[0].Tasks[0].Title != "T1" {
		t.Fatalf("unexpected tasks: %+v", board.Lanes[0].Tasks)
	}
}

func TestBoardService_Integration_IT_S4_GetBoardEmptyProject(t *testing.T) {
	db := openIntegrationDB(t)
	svc := newBoardService(db)
	ctx := context.Background()
	_, project, _, _ := createUserProjectStatus(t, db)

	board, err := svc.GetBoard(ctx, project.ID)
	if err != nil {
		t.Fatalf("GetBoard: %v", err)
	}
	if board.ProjectID != project.ID {
		t.Fatalf("project mismatch")
	}
	if len(board.Columns) != 0 || len(board.Lanes) != 0 {
		t.Fatalf("expected empty board, got cols=%d lanes=%d", len(board.Columns), len(board.Lanes))
	}
}

func TestBoardService_Integration_IT_S5_UpdateLanePartialPreservesFields(t *testing.T) {
	db := openIntegrationDB(t)
	svc := newBoardService(db)
	ctx := context.Background()
	_, project, _, _ := createUserProjectStatus(t, db)

	lane, err := svc.CreateLane(ctx, project.ID, dto.CreateLaneRequest{Title: "T1", Color: "#111111", RuleCondition: "priority = 'high'"})
	if err != nil {
		t.Fatalf("CreateLane: %v", err)
	}
	newTitle := "T2"
	updated, err := svc.UpdateLane(ctx, lane.ID, dto.UpdateLaneRequest{Title: &newTitle})
	if err != nil {
		t.Fatalf("UpdateLane: %v", err)
	}
	if updated.Title != "T2" {
		t.Fatalf("title not updated: %+v", updated)
	}
	if updated.Color != "#111111" {
		t.Fatalf("color changed: %+v", updated)
	}
	// rule should remain equivalent AST for priority high
	var node map[string]any
	if err := json.Unmarshal(updated.RuleCondition, &node); err != nil {
		t.Fatalf("rule json: %v", err)
	}
	if node["field"] != "priority" || node["value"] != "high" {
		t.Fatalf("rule changed unexpectedly: %v", node)
	}
}

func TestBoardService_Integration_IT_S6_InvalidRuleUpdateKeepsOldAST(t *testing.T) {
	db := openIntegrationDB(t)
	svc := newBoardService(db)
	ctx := context.Background()
	_, project, _, _ := createUserProjectStatus(t, db)
	lane, err := svc.CreateLane(ctx, project.ID, dto.CreateLaneRequest{Title: "T1", Color: "#111111", RuleCondition: "priority = 'high'"})
	if err != nil {
		t.Fatalf("CreateLane: %v", err)
	}
	before := getLaneRuleJSON(t, db, lane.ID)

	bad := "(priority = 'high'"
	_, err = svc.UpdateLane(ctx, lane.ID, dto.UpdateLaneRequest{RuleCondition: &bad})
	if err == nil {
		t.Fatalf("expected error")
	}
	after := getLaneRuleJSON(t, db, lane.ID)
	if before != after {
		t.Fatalf("rule changed on failed update:\nbefore=%s\nafter=%s", before, after)
	}
}

func TestBoardService_Integration_IT_S8_DeleteLane_ReleasesTasks(t *testing.T) {
	db := openIntegrationDB(t)
	svc := newBoardService(db)
	ctx := context.Background()
	user, project, todo, _ := createUserProjectStatus(t, db)
	// two lanes: first catches high, second catches all
	_, err := svc.CreateLane(ctx, project.ID, dto.CreateLaneRequest{Title: "High", Color: "#f00", RuleCondition: "priority = 'high'"})
	if err != nil {
		t.Fatalf("create lane1: %v", err)
	}
	l2, err := svc.CreateLane(ctx, project.ID, dto.CreateLaneRequest{Title: "All", Color: "#0f0", RuleCondition: "is_cancelled = false"})
	if err != nil {
		t.Fatalf("create lane2: %v", err)
	}
	// make l2 lower priority by ensuring position order; CreateLane appends so l2 is after l1 - good
	_ = l2
	taskHigh := createTask(t, db, project.ID, user.ID, todo.ID, "H", "high")
	taskLow := createTask(t, db, project.ID, user.ID, todo.ID, "L", "low")

	board, err := svc.GetBoard(ctx, project.ID)
	if err != nil {
		t.Fatalf("GetBoard: %v", err)
	}
	// high in lane1, low in lane2
	if len(board.Lanes) != 2 {
		t.Fatalf("expected 2 lanes")
	}
	assertSameSet(t, taskIDs(board.Lanes[0].Tasks), []uuid.UUID{taskHigh})
	assertSameSet(t, taskIDs(board.Lanes[1].Tasks), []uuid.UUID{taskLow})

	// delete first lane -> high task should fall into remaining lane
	if err := svc.DeleteLane(ctx, board.Lanes[0].ID); err != nil {
		t.Fatalf("DeleteLane: %v", err)
	}
	board2, err := svc.GetBoard(ctx, project.ID)
	if err != nil {
		t.Fatalf("GetBoard2: %v", err)
	}
	if len(board2.Lanes) != 1 {
		t.Fatalf("expected 1 lane, got %d", len(board2.Lanes))
	}
	assertSameSet(t, taskIDs(board2.Lanes[0].Tasks), []uuid.UUID{taskHigh, taskLow})
}
