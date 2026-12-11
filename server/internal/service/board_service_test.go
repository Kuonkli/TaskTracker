package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"task-tracker/internal/dto"
	"task-tracker/internal/models"
	"task-tracker/internal/repository"
	"task-tracker/internal/uow"
	"task-tracker/pkg/exceptions"
)

type mockBoardRepo struct {
	columns                 []models.Column
	lanes                   []models.Lane
	column                  *models.Column
	lane                    *models.Lane
	laneWithTasks           []dto.LaneWithTasks
	createColumnErr         error
	updateColumnErr         error
	deleteColumnErr         error
	reorderColumnErr        error
	createLaneErr           error
	updateLaneErr           error
	deleteLaneErr           error
	reorderLaneErr          error
	getColumnErr            error
	getLaneErr              error
	lastCreatedLane         *models.Lane
	lastUpdatedLane         *models.Lane
	fixedCreateColumnID     uuid.UUID
	createColumnCalls       int
	getColumnByIDCalls      int
	deleteColumnCalls       int
	reorderColumnsCalls     int
	getColumnsByProjectID   int
	createLaneCalls         int
	updateLaneCalls         int
	getLaneByIDCalls        int
	lastGetColumnID         uuid.UUID
	lastDeleteColumnID      uuid.UUID
	lastReorderProjectID    uuid.UUID
	lastReorderPositions    map[uuid.UUID]int
	lastGetColumnsProject   uuid.UUID
	lastGetLanesProject     uuid.UUID
	deleteLaneCalls         int
	lastDeleteLaneID        uuid.UUID
	reorderLanesCalls       int
	lastReorderLanesProject uuid.UUID
	lastReorderLanesPos     map[uuid.UUID]int
}

func (m *mockBoardRepo) CreateColumn(ctx context.Context, column *models.Column) error {
	m.createColumnCalls++
	if m.createColumnErr != nil {
		return m.createColumnErr
	}
	if column.ID == uuid.Nil {
		if m.fixedCreateColumnID != uuid.Nil {
			column.ID = m.fixedCreateColumnID
		} else {
			column.ID = uuid.New()
		}
	}
	m.column = column
	return nil
}
func (m *mockBoardRepo) GetColumnByID(ctx context.Context, id uuid.UUID) (*models.Column, error) {
	m.getColumnByIDCalls++
	m.lastGetColumnID = id
	if m.getColumnErr != nil {
		return nil, m.getColumnErr
	}
	if m.column != nil && m.column.ID == id {
		return m.column, nil
	}
	return nil, errors.New("not found")
}
func (m *mockBoardRepo) UpdateColumn(ctx context.Context, column *models.Column) error {
	m.column = column
	return m.updateColumnErr
}
func (m *mockBoardRepo) DeleteColumn(ctx context.Context, id uuid.UUID) error {
	m.deleteColumnCalls++
	m.lastDeleteColumnID = id
	return m.deleteColumnErr
}
func (m *mockBoardRepo) ListColumns(ctx context.Context, filter dto.ColumnFilter, limit, offset int) ([]models.Column, error) {
	return m.columns, nil
}
func (m *mockBoardRepo) GetColumnsByProjectID(ctx context.Context, projectID uuid.UUID) ([]models.Column, error) {
	m.getColumnsByProjectID++
	m.lastGetColumnsProject = projectID
	return m.columns, nil
}
func (m *mockBoardRepo) GetColumnByStatusID(ctx context.Context, statusID uuid.UUID) (*models.Column, error) {
	return m.column, nil
}
func (m *mockBoardRepo) ReorderColumns(ctx context.Context, projectID uuid.UUID, positions map[uuid.UUID]int) error {
	m.reorderColumnsCalls++
	m.lastReorderProjectID = projectID
	m.lastReorderPositions = positions
	return m.reorderColumnErr
}
func (m *mockBoardRepo) CreateLane(ctx context.Context, lane *models.Lane) error {
	m.createLaneCalls++
	if m.createLaneErr != nil {
		return m.createLaneErr
	}
	if lane.ID == uuid.Nil {
		lane.ID = uuid.New()
	}
	m.lastCreatedLane = lane
	m.lane = lane
	return nil
}
func (m *mockBoardRepo) GetLaneByID(ctx context.Context, id uuid.UUID) (*models.Lane, error) {
	m.getLaneByIDCalls++
	if m.getLaneErr != nil {
		return nil, m.getLaneErr
	}
	if m.lane != nil && m.lane.ID == id {
		return m.lane, nil
	}
	return nil, errors.New("not found")
}
func (m *mockBoardRepo) UpdateLane(ctx context.Context, lane *models.Lane) error {
	m.updateLaneCalls++
	if m.updateLaneErr != nil {
		return m.updateLaneErr
	}
	m.lastUpdatedLane = lane
	m.lane = lane
	return nil
}
func (m *mockBoardRepo) DeleteLane(ctx context.Context, id uuid.UUID) error {
	m.deleteLaneCalls++
	m.lastDeleteLaneID = id
	return m.deleteLaneErr
}
func (m *mockBoardRepo) ListLanes(ctx context.Context, filter dto.LaneFilter, limit, offset int) ([]models.Lane, error) {
	return m.lanes, nil
}
func (m *mockBoardRepo) GetLanesByProjectID(ctx context.Context, projectID uuid.UUID) ([]models.Lane, error) {
	m.lastGetLanesProject = projectID
	return m.lanes, nil
}
func (m *mockBoardRepo) ReorderLanes(ctx context.Context, projectID uuid.UUID, positions map[uuid.UUID]int) error {
	m.reorderLanesCalls++
	m.lastReorderLanesProject = projectID
	m.lastReorderLanesPos = positions
	return m.reorderLaneErr
}
func (m *mockBoardRepo) GetLanesWithTasks(ctx context.Context, projectID uuid.UUID) ([]dto.LaneWithTasks, error) {
	m.lastGetLanesProject = projectID
	return m.laneWithTasks, nil
}

type mockStatusRepo struct {
	status      *models.ProjectStatus
	err         error
	findByIDIDs []uuid.UUID
}

func (m *mockStatusRepo) Create(ctx context.Context, status *models.ProjectStatus) error { return nil }
func (m *mockStatusRepo) FindByID(ctx context.Context, id uuid.UUID) (*models.ProjectStatus, error) {
	m.findByIDIDs = append(m.findByIDIDs, id)
	if m.err != nil {
		return nil, m.err
	}
	if m.status == nil || m.status.ID != id {
		return nil, errors.New("not found")
	}
	return m.status, nil
}
func (m *mockStatusRepo) Update(ctx context.Context, status *models.ProjectStatus) error { return nil }
func (m *mockStatusRepo) Delete(ctx context.Context, id uuid.UUID) error                 { return nil }
func (m *mockStatusRepo) List(ctx context.Context, filter dto.ProjectStatusFilter, limit, offset int) ([]models.ProjectStatus, error) {
	return nil, nil
}
func (m *mockStatusRepo) FindByProjectID(ctx context.Context, projectID uuid.UUID) ([]models.ProjectStatus, error) {
	return nil, nil
}
func (m *mockStatusRepo) FindByType(ctx context.Context, projectID uuid.UUID, statusType string) ([]models.ProjectStatus, error) {
	return nil, nil
}

type mockBoardUoW struct {
	boardRepo  *mockBoardRepo
	statusRepo *mockStatusRepo
	committed  bool
	rolledBack bool
	commitErr  error
}

func (m *mockBoardUoW) BoardRepo() repository.BoardRepository          { return m.boardRepo }
func (m *mockBoardUoW) StatusRepo() repository.ProjectStatusRepository { return m.statusRepo }
func (m *mockBoardUoW) Commit(ctx context.Context) error {
	m.committed = true
	return m.commitErr
}
func (m *mockBoardUoW) Rollback() { m.rolledBack = true }

type mockBoardUoWFactory struct {
	nonTx    *mockBoardUoW
	tx       *mockBoardUoW
	txErr    error
	txCalls  int
	nonCalls int
}

func (f *mockBoardUoWFactory) New() uow.BoardUoW {
	f.nonCalls++
	return f.nonTx
}
func (f *mockBoardUoWFactory) NewTransaction(ctx context.Context) (uow.BoardUoWTx, error) {
	f.txCalls++
	if f.txErr != nil {
		return nil, f.txErr
	}
	return f.tx, nil
}

func TestBoardService_CreateLane_ValidRuleSavedAsAST(t *testing.T) {
	projectID := uuid.New()
	repo := &mockBoardRepo{}
	statusRepo := &mockStatusRepo{}
	tx := &mockBoardUoW{boardRepo: repo, statusRepo: statusRepo}
	factory := &mockBoardUoWFactory{tx: tx, nonTx: &mockBoardUoW{boardRepo: repo, statusRepo: statusRepo}}
	svc := NewBoardService(factory)

	lane, err := svc.CreateLane(context.Background(), projectID, dto.CreateLaneRequest{
		Title:         "High priority",
		Color:         "#ff0000",
		RuleCondition: "priority = 'high'",
	})
	if err != nil {
		t.Fatalf("CreateLane error: %v", err)
	}
	if !tx.committed || tx.rolledBack {
		t.Fatalf("expected commit without rollback, committed=%v rolledBack=%v", tx.committed, tx.rolledBack)
	}
	if factory.txCalls != 1 || factory.nonCalls != 1 {
		t.Fatalf("expected tx=1 nonTx=1, got tx=%d nonTx=%d", factory.txCalls, factory.nonCalls)
	}
	if repo.createLaneCalls != 1 || repo.lastCreatedLane == nil {
		t.Fatalf("expected one CreateLane call")
	}
	if repo.lastCreatedLane.ProjectID != projectID {
		t.Fatalf("projectID mismatch: %v", repo.lastCreatedLane.ProjectID)
	}
	if lane == nil || lane.ProjectID != projectID {
		t.Fatalf("returned lane mismatch: %+v", lane)
	}
	if string(repo.lastCreatedLane.RuleCondition) == "priority = 'high'" {
		t.Fatalf("rule was stored as raw string, expected AST JSON")
	}
	var node map[string]any
	if err := json.Unmarshal(repo.lastCreatedLane.RuleCondition, &node); err != nil {
		t.Fatalf("stored rule is not valid JSON: %v", err)
	}
	if node["field"] != "priority" || node["operator"] != "=" || node["value"] != "high" {
		t.Fatalf("unexpected AST: %v", node)
	}
}

func TestBoardService_CreateLane_InvalidRule(t *testing.T) {
	projectID := uuid.New()
	repo := &mockBoardRepo{}
	tx := &mockBoardUoW{boardRepo: repo, statusRepo: &mockStatusRepo{}}
	factory := &mockBoardUoWFactory{tx: tx, nonTx: &mockBoardUoW{boardRepo: repo, statusRepo: &mockStatusRepo{}}}
	svc := NewBoardService(factory)

	_, err := svc.CreateLane(context.Background(), projectID, dto.CreateLaneRequest{
		Title:         "Bad",
		Color:         "#ff0000",
		RuleCondition: "priority = ",
	})
	if err == nil {
		t.Fatalf("expected error")
	}
	if !tx.rolledBack || tx.committed {
		t.Fatalf("expected rollback without commit")
	}
	if repo.createLaneCalls != 0 {
		t.Fatalf("CreateLane must not be called, calls=%d", repo.createLaneCalls)
	}
}

func TestBoardService_CreateColumn_StatusMustBelongToProject(t *testing.T) {
	projectID := uuid.New()
	otherProject := uuid.New()
	statusID := uuid.New()
	repo := &mockBoardRepo{columns: []models.Column{}}
	statusRepo := &mockStatusRepo{status: &models.ProjectStatus{ID: statusID, ProjectID: otherProject}}
	tx := &mockBoardUoW{boardRepo: repo, statusRepo: statusRepo}
	factory := &mockBoardUoWFactory{tx: tx, nonTx: &mockBoardUoW{boardRepo: repo, statusRepo: statusRepo}}
	svc := NewBoardService(factory)

	_, err := svc.CreateColumn(context.Background(), projectID, dto.CreateColumnRequest{StatusID: statusID})
	if !errors.Is(err, exceptions.ErrStatusNotFound) {
		t.Fatalf("expected ErrStatusNotFound, got %v", err)
	}
	if len(statusRepo.findByIDIDs) != 1 || statusRepo.findByIDIDs[0] != statusID {
		t.Fatalf("FindByID called with wrong ids: %v", statusRepo.findByIDIDs)
	}
	if repo.createColumnCalls != 0 {
		t.Fatalf("CreateColumn must not be called")
	}
	if !tx.rolledBack || tx.committed {
		t.Fatalf("expected rollback without commit")
	}
}

func TestBoardService_ReorderColumns_UnknownColumn(t *testing.T) {
	projectID := uuid.New()
	known := uuid.New()
	unknown := uuid.New()
	repo := &mockBoardRepo{columns: []models.Column{{ID: known, ProjectID: projectID, Position: 1}}}
	tx := &mockBoardUoW{boardRepo: repo, statusRepo: &mockStatusRepo{}}
	factory := &mockBoardUoWFactory{tx: tx, nonTx: &mockBoardUoW{boardRepo: repo, statusRepo: &mockStatusRepo{}}}
	svc := NewBoardService(factory)

	positions := map[uuid.UUID]int{unknown: 1}
	err := svc.ReorderColumns(context.Background(), projectID, dto.ReorderColumnsRequest{Positions: positions})
	if !errors.Is(err, exceptions.ErrColumnNotFound) {
		t.Fatalf("expected ErrColumnNotFound, got %v", err)
	}
	if repo.lastGetColumnsProject != projectID {
		t.Fatalf("GetColumnsByProjectID project mismatch: %v", repo.lastGetColumnsProject)
	}
	if repo.reorderColumnsCalls != 0 {
		t.Fatalf("ReorderColumns repo must not be called")
	}
	if !tx.rolledBack || tx.committed {
		t.Fatalf("expected rollback without commit")
	}
}

func TestBoardService_DeleteColumn_NotFound(t *testing.T) {
	columnID := uuid.New()
	repo := &mockBoardRepo{getColumnErr: errors.New("not found")}
	tx := &mockBoardUoW{boardRepo: repo, statusRepo: &mockStatusRepo{}}
	factory := &mockBoardUoWFactory{tx: tx, nonTx: &mockBoardUoW{boardRepo: repo, statusRepo: &mockStatusRepo{}}}
	svc := NewBoardService(factory)

	err := svc.DeleteColumn(context.Background(), columnID)
	if !errors.Is(err, exceptions.ErrColumnNotFound) {
		t.Fatalf("expected ErrColumnNotFound, got %v", err)
	}
	if repo.lastGetColumnID != columnID {
		t.Fatalf("GetColumnByID got wrong id: %v", repo.lastGetColumnID)
	}
	if repo.deleteColumnCalls != 0 {
		t.Fatalf("DeleteColumn must not be called")
	}
	if !tx.rolledBack {
		t.Fatalf("expected rollback")
	}
}

func TestBoardService_UpdateLane_InvalidRule(t *testing.T) {
	laneID := uuid.New()
	existing := &models.Lane{ID: laneID, ProjectID: uuid.New(), Title: "L1", RuleCondition: datatypes.JSON(`{"field":"priority","operator":"=","value":"high"}`)}
	repo := &mockBoardRepo{lane: existing}
	tx := &mockBoardUoW{boardRepo: repo, statusRepo: &mockStatusRepo{}}
	factory := &mockBoardUoWFactory{tx: tx, nonTx: &mockBoardUoW{boardRepo: repo, statusRepo: &mockStatusRepo{}}}
	svc := NewBoardService(factory)

	bad := "(priority = 'high'"
	_, err := svc.UpdateLane(context.Background(), laneID, dto.UpdateLaneRequest{RuleCondition: &bad})
	if err == nil {
		t.Fatalf("expected parse error")
	}
	if repo.getLaneByIDCalls != 1 {
		t.Fatalf("expected one GetLaneByID call, got %d", repo.getLaneByIDCalls)
	}
	if repo.updateLaneCalls != 0 {
		t.Fatalf("UpdateLane must not be called")
	}
	if !tx.rolledBack || tx.committed {
		t.Fatalf("expected rollback without commit")
	}
}

func TestBoardService_CreateColumn_PositionIsAppend(t *testing.T) {
	projectID := uuid.New()
	statusID := uuid.New()
	createdID := uuid.New()
	repo := &mockBoardRepo{columns: []models.Column{{ID: uuid.New()}, {ID: uuid.New()}}, fixedCreateColumnID: createdID}
	statusRepo := &mockStatusRepo{status: &models.ProjectStatus{ID: statusID, ProjectID: projectID}}
	tx := &mockBoardUoW{boardRepo: repo, statusRepo: statusRepo}
	// after commit service reads via non-tx factory.New()
	readRepo := &mockBoardRepo{column: &models.Column{ID: createdID, ProjectID: projectID, StatusID: statusID, Position: 3}}
	factory := &mockBoardUoWFactory{tx: tx, nonTx: &mockBoardUoW{boardRepo: readRepo, statusRepo: statusRepo}}
	svc := NewBoardService(factory)

	col, err := svc.CreateColumn(context.Background(), projectID, dto.CreateColumnRequest{StatusID: statusID})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if repo.lastGetColumnsProject != projectID {
		t.Fatalf("GetColumnsByProjectID project mismatch: %v", repo.lastGetColumnsProject)
	}
	if repo.createColumnCalls != 1 || repo.column == nil {
		t.Fatalf("expected one CreateColumn call")
	}
	if repo.column.ProjectID != projectID || repo.column.StatusID != statusID || repo.column.Position != 3 {
		t.Fatalf("unexpected created column: %+v", repo.column)
	}
	if readRepo.lastGetColumnID != repo.column.ID {
		t.Fatalf("service should read created column by id %v, got %v", repo.column.ID, readRepo.lastGetColumnID)
	}
	if !tx.committed || tx.rolledBack {
		t.Fatalf("expected commit without rollback")
	}
	if col.Position != 3 || col.ID != createdID {
		t.Fatalf("returned col mismatch: %+v", col)
	}
}

func TestBoardService_GetBoard(t *testing.T) {
	projectID := uuid.New()
	colID := uuid.New()
	repo := &mockBoardRepo{
		columns:       []models.Column{{ID: colID, ProjectID: projectID, Position: 1}},
		laneWithTasks: []dto.LaneWithTasks{{ID: uuid.New(), ProjectID: projectID, Title: "L1"}},
	}
	factory := &mockBoardUoWFactory{nonTx: &mockBoardUoW{boardRepo: repo, statusRepo: &mockStatusRepo{}}}
	svc := NewBoardService(factory)

	board, err := svc.GetBoard(context.Background(), projectID)
	if err != nil {
		t.Fatalf("GetBoard: %v", err)
	}
	if board.ProjectID != projectID {
		t.Fatalf("project id mismatch: %v", board.ProjectID)
	}
	if len(board.Columns) != 1 || board.Columns[0].ID != colID {
		t.Fatalf("columns mismatch: %+v", board.Columns)
	}
	if len(board.Lanes) != 1 || board.Lanes[0].Title != "L1" {
		t.Fatalf("lanes mismatch: %+v", board.Lanes)
	}
	if repo.lastGetColumnsProject != projectID || repo.lastGetLanesProject != projectID {
		t.Fatalf("repo called with wrong project: cols=%v lanes=%v", repo.lastGetColumnsProject, repo.lastGetLanesProject)
	}
	if factory.nonCalls != 1 || factory.txCalls != 0 {
		t.Fatalf("expected one non-tx call, got nonTx=%d tx=%d", factory.nonCalls, factory.txCalls)
	}
}

func TestBoardService_UpdateColumn_SuccessAndStatusValidation(t *testing.T) {
	projectID := uuid.New()
	columnID := uuid.New()
	oldStatus := uuid.New()
	newStatus := uuid.New()
	repo := &mockBoardRepo{column: &models.Column{ID: columnID, ProjectID: projectID, StatusID: oldStatus, Position: 1}}
	statusRepo := &mockStatusRepo{status: &models.ProjectStatus{ID: newStatus, ProjectID: projectID}}
	tx := &mockBoardUoW{boardRepo: repo, statusRepo: statusRepo}
	readRepo := &mockBoardRepo{column: &models.Column{ID: columnID, ProjectID: projectID, StatusID: newStatus, Position: 2}}
	factory := &mockBoardUoWFactory{tx: tx, nonTx: &mockBoardUoW{boardRepo: readRepo, statusRepo: statusRepo}}
	svc := NewBoardService(factory)

	pos := 2
	got, err := svc.UpdateColumn(context.Background(), columnID, dto.UpdateColumnRequest{StatusID: &newStatus, Position: &pos})
	if err != nil {
		t.Fatalf("UpdateColumn: %v", err)
	}
	if repo.lastGetColumnID != columnID {
		t.Fatalf("GetColumnByID wrong id: %v", repo.lastGetColumnID)
	}
	if repo.column.StatusID != newStatus || repo.column.Position != 2 {
		t.Fatalf("column not updated: %+v", repo.column)
	}
	if !tx.committed || tx.rolledBack {
		t.Fatalf("expected commit without rollback")
	}
	if got.StatusID != newStatus || got.Position != 2 {
		t.Fatalf("returned column mismatch: %+v", got)
	}
}

func TestBoardService_UpdateColumn_StatusOtherProject(t *testing.T) {
	projectID := uuid.New()
	columnID := uuid.New()
	newStatus := uuid.New()
	repo := &mockBoardRepo{column: &models.Column{ID: columnID, ProjectID: projectID, StatusID: uuid.New(), Position: 1}}
	statusRepo := &mockStatusRepo{status: &models.ProjectStatus{ID: newStatus, ProjectID: uuid.New()}} // other project
	tx := &mockBoardUoW{boardRepo: repo, statusRepo: statusRepo}
	factory := &mockBoardUoWFactory{tx: tx, nonTx: &mockBoardUoW{boardRepo: repo, statusRepo: statusRepo}}
	svc := NewBoardService(factory)

	_, err := svc.UpdateColumn(context.Background(), columnID, dto.UpdateColumnRequest{StatusID: &newStatus})
	if !errors.Is(err, exceptions.ErrStatusNotFound) {
		t.Fatalf("expected ErrStatusNotFound, got %v", err)
	}
	if !tx.rolledBack || tx.committed {
		t.Fatalf("expected rollback without commit")
	}
}

func TestBoardService_DeleteLane_NotFoundAndSuccess(t *testing.T) {
	laneID := uuid.New()
	// not found
	repoNF := &mockBoardRepo{getLaneErr: errors.New("not found")}
	txNF := &mockBoardUoW{boardRepo: repoNF, statusRepo: &mockStatusRepo{}}
	svcNF := NewBoardService(&mockBoardUoWFactory{tx: txNF, nonTx: &mockBoardUoW{boardRepo: repoNF, statusRepo: &mockStatusRepo{}}})
	err := svcNF.DeleteLane(context.Background(), laneID)
	if !errors.Is(err, exceptions.ErrLaneNotFound) {
		t.Fatalf("expected ErrLaneNotFound, got %v", err)
	}
	if !txNF.rolledBack || txNF.committed {
		t.Fatalf("expected rollback without commit on not found")
	}

	// success
	repo := &mockBoardRepo{lane: &models.Lane{ID: laneID, ProjectID: uuid.New()}}
	tx := &mockBoardUoW{boardRepo: repo, statusRepo: &mockStatusRepo{}}
	svc := NewBoardService(&mockBoardUoWFactory{tx: tx, nonTx: &mockBoardUoW{boardRepo: repo, statusRepo: &mockStatusRepo{}}})
	if err := svc.DeleteLane(context.Background(), laneID); err != nil {
		t.Fatalf("DeleteLane: %v", err)
	}
	if !tx.committed || tx.rolledBack {
		t.Fatalf("expected commit without rollback")
	}
}

func TestBoardService_ReorderLanes_UnknownLane(t *testing.T) {
	projectID := uuid.New()
	known := uuid.New()
	unknown := uuid.New()
	repo := &mockBoardRepo{lanes: []models.Lane{{ID: known, ProjectID: projectID, Position: 1}}}
	tx := &mockBoardUoW{boardRepo: repo, statusRepo: &mockStatusRepo{}}
	svc := NewBoardService(&mockBoardUoWFactory{tx: tx, nonTx: &mockBoardUoW{boardRepo: repo, statusRepo: &mockStatusRepo{}}})
	err := svc.ReorderLanes(context.Background(), projectID, dto.ReorderLanesRequest{Positions: map[uuid.UUID]int{unknown: 1}})
	if !errors.Is(err, exceptions.ErrLaneNotFound) {
		t.Fatalf("expected ErrLaneNotFound, got %v", err)
	}
	if repo.lastGetLanesProject != projectID {
		t.Fatalf("wrong project id: %v", repo.lastGetLanesProject)
	}
	if !tx.rolledBack || tx.committed {
		t.Fatalf("expected rollback without commit")
	}
}

func TestBoardService_ReorderLanes_Success(t *testing.T) {
	projectID := uuid.New()
	l1 := uuid.New()
	l2 := uuid.New()
	repo := &mockBoardRepo{lanes: []models.Lane{{ID: l1, ProjectID: projectID}, {ID: l2, ProjectID: projectID}}}
	tx := &mockBoardUoW{boardRepo: repo, statusRepo: &mockStatusRepo{}}
	svc := NewBoardService(&mockBoardUoWFactory{tx: tx, nonTx: &mockBoardUoW{boardRepo: repo, statusRepo: &mockStatusRepo{}}})
	positions := map[uuid.UUID]int{l1: 2, l2: 1}
	if err := svc.ReorderLanes(context.Background(), projectID, dto.ReorderLanesRequest{Positions: positions}); err != nil {
		t.Fatalf("ReorderLanes: %v", err)
	}
	if !tx.committed || tx.rolledBack {
		t.Fatalf("expected commit without rollback")
	}
}
