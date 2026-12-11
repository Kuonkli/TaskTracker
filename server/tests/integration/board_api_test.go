//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"unsafe"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"task-tracker/internal/dto"
	"task-tracker/internal/handlers"
	"task-tracker/internal/models"
	"task-tracker/internal/router"
	"task-tracker/internal/service"
	"task-tracker/pkg/utils"
)

const testJWTSecret = "test-secret-32-bytes-minimum-!!!!"

func newTestRouter(t *testing.T, db *gorm.DB) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	svcs := service.NewServices(db, nil)
	h := handlers.NewHandlers(svcs, testJWTSecret)
	r := router.NewRouter(h, svcs, testJWTSecret)
	r.Setup()
	// Router.engine is unexported; extract for httptest without changing production code.
	v := reflect.ValueOf(r).Elem().FieldByName("engine")
	if !v.IsValid() {
		t.Fatalf("router.engine field not found")
	}
	engine := reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem().Interface().(*gin.Engine)
	return engine
}

func doJSON(r http.Handler, method, path string, body any, token string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func makeToken(t *testing.T, userID uuid.UUID) string {
	t.Helper()
	tok, err := utils.GenerateAccess(userID, 0, []byte(testJWTSecret))
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	return tok
}

func createUser(t *testing.T, db *gorm.DB, name string) models.User {
	t.Helper()
	uniq := uuid.New().String()[:8]
	u := models.User{ID: uuid.New(), Email: name + "-" + uniq + "@example.com", PasswordHash: "x", FirstName: "T", LastName: name, Nickname: name + "_" + uniq, Color: "#8B5CF6"}
	mustExec(t, db, `INSERT INTO users (id,email,password_hash,first_name,last_name,nickname,color,created_at,updated_at) VALUES (?,?,?,?,?,?,?,NOW(),NOW())`,
		u.ID, u.Email, u.PasswordHash, u.FirstName, u.LastName, u.Nickname, u.Color)
	t.Cleanup(func() { cleanupUser(t, db, u.ID) })
	return u
}

func addMember(t *testing.T, db *gorm.DB, projectID, userID uuid.UUID, role string) {
	t.Helper()
	mustExec(t, db, `INSERT INTO project_members (id,project_id,user_id,permission_level,joined_at,granted_at) VALUES (?,?,?,?,NOW(),NOW())`, uuid.New(), projectID, userID, role)
}

func TestBoardAPI_Integration_GetBoard_Unauthorized(t *testing.T) {
	db := openIntegrationDB(t)
	r := newTestRouter(t, db)
	owner := createUser(t, db, "owner")
	project := models.Project{ID: uuid.New(), OwnerID: owner.ID, Name: "P"}
	mustExec(t, db, `INSERT INTO projects (id,owner_id,name,created_at,updated_at) VALUES (?,?,?,NOW(),NOW())`, project.ID, project.OwnerID, project.Name)
	t.Cleanup(func() { cleanupProject(t, db, project.ID) })

	w := doJSON(r, http.MethodGet, "/api/projects/"+project.ID.String()+"/board", nil, "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestBoardAPI_Integration_GetBoard_MemberAndForbiddenForOutsider(t *testing.T) {
	db := openIntegrationDB(t)
	r := newTestRouter(t, db)
	owner := createUser(t, db, "owner")
	member := createUser(t, db, "member")
	outsider := createUser(t, db, "outsider")
	project := models.Project{ID: uuid.New(), OwnerID: owner.ID, Name: "P"}
	mustExec(t, db, `INSERT INTO projects (id,owner_id,name,created_at,updated_at) VALUES (?,?,?,NOW(),NOW())`, project.ID, project.OwnerID, project.Name)
	t.Cleanup(func() { cleanupProject(t, db, project.ID) })
	addMember(t, db, project.ID, owner.ID, "owner")
	addMember(t, db, project.ID, member.ID, "member")

	// member allowed
	w := doJSON(r, http.MethodGet, "/api/projects/"+project.ID.String()+"/board", nil, makeToken(t, member.ID))
	if w.Code != http.StatusOK {
		t.Fatalf("member status=%d body=%s", w.Code, w.Body.String())
	}
	var board dto.Board
	if err := json.Unmarshal(w.Body.Bytes(), &board); err != nil {
		t.Fatalf("unmarshal: %v body=%s", err, w.Body.String())
	}
	if board.ProjectID != project.ID {
		t.Fatalf("project mismatch: %+v", board)
	}

	// outsider forbidden
	w2 := doJSON(r, http.MethodGet, "/api/projects/"+project.ID.String()+"/board", nil, makeToken(t, outsider.ID))
	if w2.Code != http.StatusForbidden && w2.Code != http.StatusNotFound {
		t.Fatalf("outsider expected 403/404, got %d body=%s", w2.Code, w2.Body.String())
	}
}

type boardAPIEnv struct {
	db      *gorm.DB
	router  http.Handler
	owner   models.User
	admin   models.User
	member  models.User
	project models.Project
}

func setupBoardAPIEnv(t *testing.T) *boardAPIEnv {
	t.Helper()
	db := openIntegrationDB(t)
	r := newTestRouter(t, db)
	owner := createUser(t, db, "owner")
	admin := createUser(t, db, "admin")
	member := createUser(t, db, "member")
	project := models.Project{ID: uuid.New(), OwnerID: owner.ID, Name: "P"}
	mustExec(t, db, `INSERT INTO projects (id,owner_id,name,created_at,updated_at) VALUES (?,?,?,NOW(),NOW())`, project.ID, project.OwnerID, project.Name)
	t.Cleanup(func() { cleanupProject(t, db, project.ID) })
	addMember(t, db, project.ID, owner.ID, "owner")
	addMember(t, db, project.ID, admin.ID, "admin")
	addMember(t, db, project.ID, member.ID, "member")
	return &boardAPIEnv{db: db, router: r, owner: owner, admin: admin, member: member, project: project}
}

func TestBoardAPI_Integration_CreateLane(t *testing.T) {
	t.Run("member forbidden", func(t *testing.T) {
		env := setupBoardAPIEnv(t)
		body := map[string]any{"title": "High", "color": "#ff0000", "rule_condition": "priority = 'high'"}
		w := doJSON(env.router, http.MethodPost, "/api/projects/"+env.project.ID.String()+"/lanes", body, makeToken(t, env.member.ID))
		if w.Code != http.StatusForbidden {
			t.Fatalf("member status=%d body=%s", w.Code, w.Body.String())
		}
		var count int64
		mustCount(t, env.db, &count, "SELECT COUNT(*) FROM lanes WHERE project_id = ?", env.project.ID)
		if count != 0 {
			t.Fatalf("lane must not be created by member, count=%d", count)
		}
	})

	t.Run("invalid DSL returns 400 and does not create lane", func(t *testing.T) {
		env := setupBoardAPIEnv(t)
		bad := map[string]any{"title": "Bad", "color": "#ff0000", "rule_condition": "priority ="}
		w := doJSON(env.router, http.MethodPost, "/api/projects/"+env.project.ID.String()+"/lanes", bad, makeToken(t, env.admin.ID))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("bad dsl status=%d body=%s", w.Code, w.Body.String())
		}
		var count int64
		mustCount(t, env.db, &count, "SELECT COUNT(*) FROM lanes WHERE project_id = ?", env.project.ID)
		if count != 0 {
			t.Fatalf("lane was created despite invalid DSL, count=%d", count)
		}
	})

	t.Run("admin allowed", func(t *testing.T) {
		env := setupBoardAPIEnv(t)
		body := map[string]any{"title": "High", "color": "#ff0000", "rule_condition": "priority = 'high'"}
		w := doJSON(env.router, http.MethodPost, "/api/projects/"+env.project.ID.String()+"/lanes", body, makeToken(t, env.admin.ID))
		if w.Code != http.StatusCreated {
			t.Fatalf("admin status=%d body=%s", w.Code, w.Body.String())
		}
		var count int64
		mustCount(t, env.db, &count, "SELECT COUNT(*) FROM lanes WHERE project_id = ?", env.project.ID)
		if count != 1 {
			t.Fatalf("expected 1 lane, got %d", count)
		}
	})
}
