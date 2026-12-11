package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"task-tracker/internal/dto"
	"task-tracker/internal/models"
	"task-tracker/pkg/exceptions"
)

type mockBoardService struct {
	getBoardFn       func(ctx context.Context, projectID uuid.UUID) (*dto.Board, error)
	createColumnFn   func(ctx context.Context, projectID uuid.UUID, req dto.CreateColumnRequest) (*models.Column, error)
	updateColumnFn   func(ctx context.Context, columnID uuid.UUID, req dto.UpdateColumnRequest) (*models.Column, error)
	deleteColumnFn   func(ctx context.Context, columnID uuid.UUID) error
	reorderColumnsFn func(ctx context.Context, projectID uuid.UUID, req dto.ReorderColumnsRequest) error
	createLaneFn     func(ctx context.Context, projectID uuid.UUID, req dto.CreateLaneRequest) (*models.Lane, error)
	updateLaneFn     func(ctx context.Context, laneID uuid.UUID, req dto.UpdateLaneRequest) (*models.Lane, error)
	deleteLaneFn     func(ctx context.Context, laneID uuid.UUID) error
	reorderLanesFn   func(ctx context.Context, projectID uuid.UUID, req dto.ReorderLanesRequest) error

	lastProjectID uuid.UUID
	lastColumnID  uuid.UUID
	lastLaneID    uuid.UUID
	lastReq       any
	calls         map[string]int
}

func newMockBoardService() *mockBoardService {
	return &mockBoardService{calls: map[string]int{}}
}
func (m *mockBoardService) GetBoard(ctx context.Context, projectID uuid.UUID) (*dto.Board, error) {
	m.calls["GetBoard"]++
	m.lastProjectID = projectID
	if m.getBoardFn != nil {
		return m.getBoardFn(ctx, projectID)
	}
	return &dto.Board{ProjectID: projectID}, nil
}
func (m *mockBoardService) CreateColumn(ctx context.Context, projectID uuid.UUID, req dto.CreateColumnRequest) (*models.Column, error) {
	m.calls["CreateColumn"]++
	m.lastProjectID = projectID
	m.lastReq = req
	if m.createColumnFn != nil {
		return m.createColumnFn(ctx, projectID, req)
	}
	return &models.Column{ID: uuid.New(), ProjectID: projectID, StatusID: req.StatusID, Position: 1}, nil
}
func (m *mockBoardService) UpdateColumn(ctx context.Context, columnID uuid.UUID, req dto.UpdateColumnRequest) (*models.Column, error) {
	m.calls["UpdateColumn"]++
	m.lastColumnID = columnID
	m.lastReq = req
	if m.updateColumnFn != nil {
		return m.updateColumnFn(ctx, columnID, req)
	}
	return &models.Column{ID: columnID}, nil
}
func (m *mockBoardService) DeleteColumn(ctx context.Context, columnID uuid.UUID) error {
	m.calls["DeleteColumn"]++
	m.lastColumnID = columnID
	if m.deleteColumnFn != nil {
		return m.deleteColumnFn(ctx, columnID)
	}
	return nil
}
func (m *mockBoardService) ReorderColumns(ctx context.Context, projectID uuid.UUID, req dto.ReorderColumnsRequest) error {
	m.calls["ReorderColumns"]++
	m.lastProjectID = projectID
	m.lastReq = req
	if m.reorderColumnsFn != nil {
		return m.reorderColumnsFn(ctx, projectID, req)
	}
	return nil
}
func (m *mockBoardService) CreateLane(ctx context.Context, projectID uuid.UUID, req dto.CreateLaneRequest) (*models.Lane, error) {
	m.calls["CreateLane"]++
	m.lastProjectID = projectID
	m.lastReq = req
	if m.createLaneFn != nil {
		return m.createLaneFn(ctx, projectID, req)
	}
	return &models.Lane{ID: uuid.New(), ProjectID: projectID, Title: req.Title}, nil
}
func (m *mockBoardService) UpdateLane(ctx context.Context, laneID uuid.UUID, req dto.UpdateLaneRequest) (*models.Lane, error) {
	m.calls["UpdateLane"]++
	m.lastLaneID = laneID
	m.lastReq = req
	if m.updateLaneFn != nil {
		return m.updateLaneFn(ctx, laneID, req)
	}
	return &models.Lane{ID: laneID}, nil
}
func (m *mockBoardService) DeleteLane(ctx context.Context, laneID uuid.UUID) error {
	m.calls["DeleteLane"]++
	m.lastLaneID = laneID
	if m.deleteLaneFn != nil {
		return m.deleteLaneFn(ctx, laneID)
	}
	return nil
}
func (m *mockBoardService) ReorderLanes(ctx context.Context, projectID uuid.UUID, req dto.ReorderLanesRequest) error {
	m.calls["ReorderLanes"]++
	m.lastProjectID = projectID
	m.lastReq = req
	if m.reorderLanesFn != nil {
		return m.reorderLanesFn(ctx, projectID, req)
	}
	return nil
}

func performJSON(r http.Handler, method, path string, body any, params map[string]string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	// install params via gin context by wrapping
	// caller will use router
	r.ServeHTTP(w, req)
	return w
}

func TestBoardHandler_GetBoard(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ms := newMockBoardService()
	h := NewBoardHandler(ms)
	r := gin.New()
	r.GET("/projects/:project_id/board", h.GetBoard)

	projectID := uuid.New()
	ms.getBoardFn = func(ctx context.Context, id uuid.UUID) (*dto.Board, error) {
		return &dto.Board{ProjectID: id, Columns: []models.Column{}, Lanes: []dto.LaneWithTasks{}}, nil
	}
	w := performJSON(r, http.MethodGet, "/projects/"+projectID.String()+"/board", nil, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if ms.calls["GetBoard"] != 1 || ms.lastProjectID != projectID {
		t.Fatalf("service call mismatch: %+v", ms)
	}
}

func TestBoardHandler_GetBoard_InvalidUUID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ms := newMockBoardService()
	h := NewBoardHandler(ms)
	r := gin.New()
	r.GET("/projects/:project_id/board", h.GetBoard)
	w := performJSON(r, http.MethodGet, "/projects/bad/board", nil, nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if ms.calls["GetBoard"] != 0 {
		t.Fatalf("service must not be called")
	}
}

func TestBoardHandler_CreateLane(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ms := newMockBoardService()
	h := NewBoardHandler(ms)
	r := gin.New()
	r.POST("/projects/:project_id/lanes", h.CreateLane)
	projectID := uuid.New()
	body := dto.CreateLaneRequest{Title: "High", Color: "#ff0000", RuleCondition: "priority = 'high'"}
	w := performJSON(r, http.MethodPost, "/projects/"+projectID.String()+"/lanes", body, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if ms.calls["CreateLane"] != 1 || ms.lastProjectID != projectID {
		t.Fatalf("call mismatch")
	}
	got := ms.lastReq.(dto.CreateLaneRequest)
	if got.Title != "High" || got.RuleCondition != "priority = 'high'" {
		t.Fatalf("req mismatch: %+v", got)
	}
}

func TestBoardHandler_CreateLane_BadJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ms := newMockBoardService()
	h := NewBoardHandler(ms)
	r := gin.New()
	r.POST("/projects/:project_id/lanes", h.CreateLane)
	req := httptest.NewRequest(http.MethodPost, "/projects/"+uuid.NewString()+"/lanes", bytes.NewBufferString("{"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if ms.calls["CreateLane"] != 0 {
		t.Fatalf("service must not be called")
	}
}

func TestBoardHandler_CreateLane_ServiceError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ms := newMockBoardService()
	h := NewBoardHandler(ms)
	ms.createLaneFn = func(ctx context.Context, projectID uuid.UUID, req dto.CreateLaneRequest) (*models.Lane, error) {
		return nil, exceptions.NotFound("project")
	}
	r := gin.New()
	r.POST("/projects/:project_id/lanes", h.CreateLane)
	body := dto.CreateLaneRequest{Title: "High", Color: "#ff0000", RuleCondition: "priority = 'high'"}
	w := performJSON(r, http.MethodPost, "/projects/"+uuid.NewString()+"/lanes", body, nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestBoardHandler_UpdateLane_InvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ms := newMockBoardService()
	h := NewBoardHandler(ms)
	r := gin.New()
	r.PUT("/lanes/:lane_id", h.UpdateLane)
	w := performJSON(r, http.MethodPut, "/lanes/bad", dto.UpdateLaneRequest{}, nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if ms.calls["UpdateLane"] != 0 {
		t.Fatalf("service must not be called")
	}
}

func TestBoardHandler_DeleteLane_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ms := newMockBoardService()
	h := NewBoardHandler(ms)
	r := gin.New()
	r.DELETE("/lanes/:lane_id", h.DeleteLane)
	id := uuid.New()
	req := httptest.NewRequest(http.MethodDelete, "/lanes/"+id.String(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if ms.lastLaneID != id {
		t.Fatalf("wrong id")
	}
}

func TestBoardHandler_CreateColumn_InvalidProjectID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ms := newMockBoardService()
	h := NewBoardHandler(ms)
	r := gin.New()
	r.POST("/projects/:project_id/columns", h.CreateColumn)
	w := performJSON(r, http.MethodPost, "/projects/bad/columns", dto.CreateColumnRequest{StatusID: uuid.New()}, nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", w.Code)
	}
}

func TestBoardHandler_ReorderColumns_BadJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ms := newMockBoardService()
	h := NewBoardHandler(ms)
	r := gin.New()
	r.PUT("/projects/:project_id/columns/reorder", h.ReorderColumns)
	req := httptest.NewRequest(http.MethodPut, "/projects/"+uuid.NewString()+"/columns/reorder", bytes.NewBufferString("{"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}
