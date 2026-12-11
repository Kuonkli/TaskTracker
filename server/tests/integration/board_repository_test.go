//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"task-tracker/internal/models"
	"task-tracker/internal/repository"
)

func TestBoardRepository_Integration_ColumnsUniqueAndReorder(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	_, project, todo, done := createUserProjectStatus(t, db)
	defer cleanupProject(t, db, project.ID)

	c1 := models.Column{ID: uuid.New(), ProjectID: project.ID, StatusID: todo.ID, Position: 1}
	c2 := models.Column{ID: uuid.New(), ProjectID: project.ID, StatusID: done.ID, Position: 2}
	if err := repo.CreateColumn(ctx, &c1); err != nil {
		t.Fatalf("create c1: %v", err)
	}
	if err := repo.CreateColumn(ctx, &c2); err != nil {
		t.Fatalf("create c2: %v", err)
	}

	// duplicate status
	dup := models.Column{ID: uuid.New(), ProjectID: project.ID, StatusID: todo.ID, Position: 3}
	if err := repo.CreateColumn(ctx, &dup); err == nil {
		t.Fatalf("expected unique status error")
	} else if !strings.Contains(err.Error(), "columns_project_id_status_id_key") && !strings.Contains(err.Error(), "23505") {
		t.Fatalf("expected status unique constraint violation, got: %v", err)
	}

	// duplicate position (different status)
	extraStatus := models.ProjectStatus{ID: uuid.New(), ProjectID: project.ID, Name: "Extra", StatusType: "todo", Color: "#ccc"}
	mustExec(t, db, `INSERT INTO project_statuses (id,project_id,name,status_type,color,created_at,updated_at) VALUES (?,?,?,?,?,NOW(),NOW())`, extraStatus.ID, extraStatus.ProjectID, extraStatus.Name, extraStatus.StatusType, extraStatus.Color)
	dupPos := models.Column{ID: uuid.New(), ProjectID: project.ID, StatusID: extraStatus.ID, Position: 1}
	if err := repo.CreateColumn(ctx, &dupPos); err == nil {
		t.Fatalf("expected unique position error")
	} else if !strings.Contains(err.Error(), "columns_project_id_position_key") && !strings.Contains(err.Error(), "23505") {
		t.Fatalf("expected position unique constraint violation, got: %v", err)
	}

	// reorder
	if err := repo.ReorderColumns(ctx, project.ID, map[uuid.UUID]int{c1.ID: 2, c2.ID: 1}); err != nil {
		t.Fatalf("reorder: %v", err)
	}
	cols, err := repo.GetColumnsByProjectID(ctx, project.ID)
	if err != nil {
		t.Fatalf("get cols: %v", err)
	}
	if len(cols) != 2 || cols[0].ID != c2.ID || cols[1].ID != c1.ID {
		t.Fatalf("unexpected order: %+v", []uuid.UUID{cols[0].ID, cols[1].ID})
	}
}
