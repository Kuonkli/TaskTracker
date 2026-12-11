//go:build integration

package integration

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"task-tracker/internal/dto"
	"task-tracker/internal/models"
)

func createUserProjectStatus(t *testing.T, db *gorm.DB) (models.User, models.Project, models.ProjectStatus, models.ProjectStatus) {
	t.Helper()
	uniq := uuid.New().String()[:8]
	user := models.User{ID: uuid.New(), Email: uniq + "@example.com", PasswordHash: "x", FirstName: "T", LastName: "U", Nickname: "u_" + uniq, Color: "#8B5CF6"}
	mustExec(t, db, `INSERT INTO users (id,email,password_hash,first_name,last_name,nickname,color,created_at,updated_at) VALUES (?,?,?,?,?,?,?,NOW(),NOW())`,
		user.ID, user.Email, user.PasswordHash, user.FirstName, user.LastName, user.Nickname, user.Color)
	project := models.Project{ID: uuid.New(), OwnerID: user.ID, Name: "P-" + uniq}
	mustExec(t, db, `INSERT INTO projects (id,owner_id,name,created_at,updated_at) VALUES (?,?,?,NOW(),NOW())`, project.ID, project.OwnerID, project.Name)
	todo := models.ProjectStatus{ID: uuid.New(), ProjectID: project.ID, Name: "To Do", StatusType: "todo", Color: "#aaa"}
	done := models.ProjectStatus{ID: uuid.New(), ProjectID: project.ID, Name: "Done", StatusType: "completed", Color: "#bbb"}
	for _, s := range []models.ProjectStatus{todo, done} {
		mustExec(t, db, `INSERT INTO project_statuses (id,project_id,name,status_type,color,created_at,updated_at) VALUES (?,?,?,?,?,NOW(),NOW())`, s.ID, s.ProjectID, s.Name, s.StatusType, s.Color)
	}
	t.Cleanup(func() {
		cleanupProject(t, db, project.ID)
		cleanupUser(t, db, user.ID)
	})
	return user, project, todo, done
}

func createProjectWithStatus(t *testing.T, db *gorm.DB, owner models.User, name string) (models.Project, models.ProjectStatus) {
	t.Helper()
	project := models.Project{ID: uuid.New(), OwnerID: owner.ID, Name: name}
	mustExec(t, db, `INSERT INTO projects (id,owner_id,name,created_at,updated_at) VALUES (?,?,?,NOW(),NOW())`, project.ID, project.OwnerID, project.Name)
	status := models.ProjectStatus{ID: uuid.New(), ProjectID: project.ID, Name: "To Do", StatusType: "todo", Color: "#aaa"}
	mustExec(t, db, `INSERT INTO project_statuses (id,project_id,name,status_type,color,created_at,updated_at) VALUES (?,?,?,?,?,NOW(),NOW())`, status.ID, status.ProjectID, status.Name, status.StatusType, status.Color)
	return project, status
}

func createTask(t *testing.T, db *gorm.DB, projectID, creatorID, statusID uuid.UUID, title, priority string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	mustExec(t, db, `INSERT INTO tasks (id,project_id,title,creator_id,status_id,priority,created_at,updated_at,status_changed_at) VALUES (?,?,?,?,?,?,NOW(),NOW(),NOW())`,
		id, projectID, title, creatorID, statusID, priority)
	return id
}

func createLane(t *testing.T, db *gorm.DB, projectID uuid.UUID, title string, pos int, ruleJSON string) models.Lane {
	t.Helper()
	lane := models.Lane{ID: uuid.New(), ProjectID: projectID, Title: title, Position: pos, Color: "#8b5cf6", RuleCondition: []byte(ruleJSON)}
	mustExec(t, db, `INSERT INTO lanes (id,project_id,title,position,color,rule_condition,created_at,updated_at) VALUES (?,?,?,?,?,?::jsonb,NOW(),NOW())`,
		lane.ID, lane.ProjectID, lane.Title, lane.Position, lane.Color, ruleJSON)
	return lane
}

func getLaneRuleJSON(t *testing.T, db *gorm.DB, laneID uuid.UUID) string {
	t.Helper()
	var rule string
	if err := db.Raw(`SELECT rule_condition::text FROM lanes WHERE id = ?`, laneID).Scan(&rule).Error; err != nil {
		t.Fatalf("get rule: %v", err)
	}
	return rule
}

func taskIDs(tasks []dto.TaskWithMetrics) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(tasks))
	for _, task := range tasks {
		ids = append(ids, task.ID)
	}
	return ids
}

func containsID(ids []uuid.UUID, want uuid.UUID) bool {
	for _, id := range ids {
		if id == want {
			return true
		}
	}
	return false
}

func assertSameSet(t *testing.T, got []uuid.UUID, want []uuid.UUID) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("set size mismatch got=%v want=%v", got, want)
	}
	seen := map[uuid.UUID]bool{}
	for _, id := range got {
		if seen[id] {
			t.Fatalf("duplicate id in got: %v", got)
		}
		seen[id] = true
	}
	for _, id := range want {
		if !seen[id] {
			t.Fatalf("missing id %s in got=%v want=%v", id, got, want)
		}
	}
}

func mustMarshalJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}

func mustCount(t *testing.T, db *gorm.DB, dest *int64, sql string, args ...any) {
	t.Helper()
	if err := db.Raw(sql, args...).Scan(dest).Error; err != nil {
		t.Fatalf("count query failed: %v", err)
	}
}
