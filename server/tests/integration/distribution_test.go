//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"task-tracker/internal/models"
	"task-tracker/internal/repository"
	pkg "task-tracker/pkg/parser"
)

func TestBoardRepository_Integration_LanesDistributionAndPriority(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	user, project, todo, _ := createUserProjectStatus(t, db)
	defer cleanupProject(t, db, project.ID)

	highID := createTask(t, db, project.ID, user.ID, todo.ID, "High", "high")
	lowID := createTask(t, db, project.ID, user.ID, todo.ID, "Low", "low")
	_ = createTask(t, db, project.ID, user.ID, todo.ID, "Medium", "medium")

	laneHigh := models.Lane{ID: uuid.New(), ProjectID: project.ID, Title: "High", Position: 1, Color: "#f00", RuleCondition: []byte(`{"field":"priority","operator":"=","value":"high"}`)}
	laneAll := models.Lane{ID: uuid.New(), ProjectID: project.ID, Title: "AllHighOrLow", Position: 2, Color: "#0f0", RuleCondition: []byte(`{"logic":"or","condition_1":{"field":"priority","operator":"=","value":"high"},"condition_2":{"field":"priority","operator":"=","value":"low"}}`)}
	for _, l := range []models.Lane{laneHigh, laneAll} {
		if err := repo.CreateLane(ctx, &l); err != nil {
			t.Fatalf("create lane: %v", err)
		}
	}

	lanes, err := repo.GetLanesWithTasks(ctx, project.ID)
	if err != nil {
		t.Fatalf("GetLanesWithTasks: %v", err)
	}
	if len(lanes) != 2 {
		t.Fatalf("expected 2 lanes, got %d", len(lanes))
	}
	// high task must be only in laneHigh (priority 1), not duplicated in laneAll
	if len(lanes[0].Tasks) != 1 || lanes[0].Tasks[0].ID != highID {
		t.Fatalf("laneHigh tasks=%v", taskIDs(lanes[0].Tasks))
	}
	if len(lanes[1].Tasks) != 1 || lanes[1].Tasks[0].ID != lowID {
		t.Fatalf("laneAll tasks=%v", taskIDs(lanes[1].Tasks))
	}
}

func TestBoardRepository_Integration_IT09_ThreeOverlappingRulesHighestPriorityWins(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	user, project, todo, _ := createUserProjectStatus(t, db)
	defer cleanupProject(t, db, project.ID)

	// matches all 3 rules
	t1 := createTask(t, db, project.ID, user.ID, todo.ID, "T1", "critical")
	// matches rule2 and rule3
	t2 := createTask(t, db, project.ID, user.ID, todo.ID, "T2", "high")
	// matches only rule3
	t3 := createTask(t, db, project.ID, user.ID, todo.ID, "T3", "low")

	createLane(t, db, project.ID, "Critical", 1, `{"field":"priority","operator":"=","value":"critical"}`)
	createLane(t, db, project.ID, "HighOrCritical", 2, `{"logic":"or","condition_1":{"field":"priority","operator":"=","value":"high"},"condition_2":{"field":"priority","operator":"=","value":"critical"}}`)
	createLane(t, db, project.ID, "Any", 3, `{"field":"is_closed","operator":"=","value":false}`)

	lanes, err := repo.GetLanesWithTasks(ctx, project.ID)
	if err != nil {
		t.Fatalf("GetLanesWithTasks: %v", err)
	}
	assertSameSet(t, taskIDs(lanes[0].Tasks), []uuid.UUID{t1})
	assertSameSet(t, taskIDs(lanes[1].Tasks), []uuid.UUID{t2})
	assertSameSet(t, taskIDs(lanes[2].Tasks), []uuid.UUID{t3})
}

func TestBoardRepository_Integration_IT10_RedistributionAfterLaneReorder(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	user, project, todo, _ := createUserProjectStatus(t, db)
	defer cleanupProject(t, db, project.ID)

	tHigh := createTask(t, db, project.ID, user.ID, todo.ID, "High", "high")
	lHigh := createLane(t, db, project.ID, "High", 1, `{"field":"priority","operator":"=","value":"high"}`)
	lAll := createLane(t, db, project.ID, "AllOpen", 2, `{"field":"is_closed","operator":"=","value":false}`)

	lanes, err := repo.GetLanesWithTasks(ctx, project.ID)
	if err != nil {
		t.Fatalf("before reorder: %v", err)
	}
	assertSameSet(t, taskIDs(lanes[0].Tasks), []uuid.UUID{tHigh})
	assertSameSet(t, taskIDs(lanes[1].Tasks), []uuid.UUID{})

	// swap priorities
	if err := repo.ReorderLanes(ctx, project.ID, map[uuid.UUID]int{lHigh.ID: 2, lAll.ID: 1}); err != nil {
		t.Fatalf("ReorderLanes: %v", err)
	}
	lanes, err = repo.GetLanesWithTasks(ctx, project.ID)
	if err != nil {
		t.Fatalf("after reorder: %v", err)
	}
	// lane order is by position now: lAll then lHigh
	if lanes[0].ID != lAll.ID || lanes[1].ID != lHigh.ID {
		t.Fatalf("unexpected lane order: %v %v", lanes[0].ID, lanes[1].ID)
	}
	assertSameSet(t, taskIDs(lanes[0].Tasks), []uuid.UUID{tHigh})
	assertSameSet(t, taskIDs(lanes[1].Tasks), []uuid.UUID{})
}

func TestBoardRepository_Integration_IT11_RedistributionAfterTaskAttributeChange(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	user, project, todo, _ := createUserProjectStatus(t, db)
	defer cleanupProject(t, db, project.ID)

	taskID := createTask(t, db, project.ID, user.ID, todo.ID, "T", "high")
	createLane(t, db, project.ID, "High", 1, `{"field":"priority","operator":"=","value":"high"}`)
	createLane(t, db, project.ID, "Low", 2, `{"field":"priority","operator":"=","value":"low"}`)

	lanes, err := repo.GetLanesWithTasks(ctx, project.ID)
	if err != nil {
		t.Fatalf("before: %v", err)
	}
	assertSameSet(t, taskIDs(lanes[0].Tasks), []uuid.UUID{taskID})
	assertSameSet(t, taskIDs(lanes[1].Tasks), []uuid.UUID{})

	mustExec(t, db, `UPDATE tasks SET priority='low' WHERE id=?`, taskID)
	lanes, err = repo.GetLanesWithTasks(ctx, project.ID)
	if err != nil {
		t.Fatalf("after: %v", err)
	}
	assertSameSet(t, taskIDs(lanes[0].Tasks), []uuid.UUID{})
	assertSameSet(t, taskIDs(lanes[1].Tasks), []uuid.UUID{taskID})
}

func TestBoardRepository_Integration_IT12_RedistributionAfterRuleChange(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	user, project, todo, _ := createUserProjectStatus(t, db)
	defer cleanupProject(t, db, project.ID)

	taskID := createTask(t, db, project.ID, user.ID, todo.ID, "T", "high")
	lane := createLane(t, db, project.ID, "LowOnly", 1, `{"field":"priority","operator":"=","value":"low"}`)

	lanes, err := repo.GetLanesWithTasks(ctx, project.ID)
	if err != nil {
		t.Fatalf("before: %v", err)
	}
	assertSameSet(t, taskIDs(lanes[0].Tasks), []uuid.UUID{})

	mustExec(t, db, `UPDATE lanes SET rule_condition=?::jsonb WHERE id=?`, `{"field":"priority","operator":"=","value":"high"}`, lane.ID)
	lanes, err = repo.GetLanesWithTasks(ctx, project.ID)
	if err != nil {
		t.Fatalf("after: %v", err)
	}
	assertSameSet(t, taskIDs(lanes[0].Tasks), []uuid.UUID{taskID})
}

func TestBoardRepository_Integration_IT13_EmptyLanesPreserved(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	_, project, _, _ := createUserProjectStatus(t, db)
	defer cleanupProject(t, db, project.ID)

	createLane(t, db, project.ID, "Empty", 1, `{"field":"priority","operator":"=","value":"critical"}`)
	lanes, err := repo.GetLanesWithTasks(ctx, project.ID)
	if err != nil {
		t.Fatalf("GetLanesWithTasks: %v", err)
	}
	if len(lanes) != 1 {
		t.Fatalf("expected 1 lane, got %d", len(lanes))
	}
	if lanes[0].Tasks == nil || len(lanes[0].Tasks) != 0 {
		t.Fatalf("expected empty tasks slice, got %#v", lanes[0].Tasks)
	}
}

func TestBoardRepository_Integration_IT14_UnmatchedTasksExcludedFromLanes(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	user, project, todo, _ := createUserProjectStatus(t, db)
	defer cleanupProject(t, db, project.ID)

	_ = createTask(t, db, project.ID, user.ID, todo.ID, "NoMatch", "medium")
	matched := createTask(t, db, project.ID, user.ID, todo.ID, "Match", "high")
	createLane(t, db, project.ID, "High", 1, `{"field":"priority","operator":"=","value":"high"}`)

	lanes, err := repo.GetLanesWithTasks(ctx, project.ID)
	if err != nil {
		t.Fatalf("GetLanesWithTasks: %v", err)
	}
	assertSameSet(t, taskIDs(lanes[0].Tasks), []uuid.UUID{matched})
}

func TestBoardRepository_Integration_IT15_CompoundANDORNOT(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	user, project, todo, _ := createUserProjectStatus(t, db)
	defer cleanupProject(t, db, project.ID)

	cancelledStatus := models.ProjectStatus{ID: uuid.New(), ProjectID: project.ID, Name: "Cancelled", StatusType: "cancelled", Color: "#000"}
	mustExec(t, db, `INSERT INTO project_statuses (id,project_id,name,status_type,color,created_at,updated_at) VALUES (?,?,?,?,?,NOW(),NOW())`, cancelledStatus.ID, cancelledStatus.ProjectID, cancelledStatus.Name, cancelledStatus.StatusType, cancelledStatus.Color)

	// matches: high AND (Bug OR Fix) AND NOT cancelled
	tBug := createTask(t, db, project.ID, user.ID, todo.ID, "Bug report", "high")
	tFix := createTask(t, db, project.ID, user.ID, todo.ID, "Fix issue", "high")
	// fails OR branch (no Bug/Fix)
	tFeature := createTask(t, db, project.ID, user.ID, todo.ID, "Feature", "high")
	// fails AND (priority low) even though has Bug
	tLowBug := createTask(t, db, project.ID, user.ID, todo.ID, "Bug low", "low")
	// fails NOT (cancelled)
	tCancelledBug := createTask(t, db, project.ID, user.ID, cancelledStatus.ID, "Bug cancelled", "high")

	// (priority='high' AND (title contains 'Bug' OR title contains 'Fix')) AND NOT (is_cancelled = true)
	rule := `{"logic":"and","condition_1":{"logic":"and","condition_1":{"field":"priority","operator":"=","value":"high"},"condition_2":{"logic":"or","condition_1":{"field":"title","operator":"contains","value":"Bug"},"condition_2":{"field":"title","operator":"contains","value":"Fix"}}},"condition_2":{"is_not":true,"condition_1":{"field":"is_cancelled","operator":"=","value":true}}}`
	createLane(t, db, project.ID, "HighBugOrFixNotCancelled", 1, rule)

	lanes, err := repo.GetLanesWithTasks(ctx, project.ID)
	if err != nil {
		t.Fatalf("GetLanesWithTasks: %v", err)
	}
	got := taskIDs(lanes[0].Tasks)
	assertSameSet(t, got, []uuid.UUID{tBug, tFix})
	// explicit independence checks
	if containsID(got, tFeature) {
		t.Fatalf("OR/AND branch failed: feature task must not match")
	}
	if containsID(got, tLowBug) {
		t.Fatalf("AND priority failed: low-priority bug must not match")
	}
	if containsID(got, tCancelledBug) {
		t.Fatalf("NOT failed: cancelled task must not match")
	}
}

func TestBoardRepository_Integration_IT16_TagsContainsAnyAll(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	user, project, todo, _ := createUserProjectStatus(t, db)
	defer cleanupProject(t, db, project.ID)

	tagBug := uuid.New()
	tagUI := uuid.New()
	mustExec(t, db, `INSERT INTO tags (id,project_id,title,color,created_at) VALUES (?,?,?,?,NOW())`, tagBug, project.ID, "bug", "#f00")
	mustExec(t, db, `INSERT INTO tags (id,project_id,title,color,created_at) VALUES (?,?,?,?,NOW())`, tagUI, project.ID, "ui", "#0f0")

	tBugUI := createTask(t, db, project.ID, user.ID, todo.ID, "A", "high")
	tBug := createTask(t, db, project.ID, user.ID, todo.ID, "B", "high")
	tNone := createTask(t, db, project.ID, user.ID, todo.ID, "C", "high")
	mustExec(t, db, `INSERT INTO task_tags (tag_id,task_id,created_at) VALUES (?,?,NOW())`, tagBug, tBugUI)
	mustExec(t, db, `INSERT INTO task_tags (tag_id,task_id,created_at) VALUES (?,?,NOW())`, tagUI, tBugUI)
	mustExec(t, db, `INSERT INTO task_tags (tag_id,task_id,created_at) VALUES (?,?,NOW())`, tagBug, tBug)
	_ = tNone

	createLane(t, db, project.ID, "All bug+ui", 1, `{"field":"tags","operator":"contains_all","value":["bug","ui"]}`)
	createLane(t, db, project.ID, "Any bug/ui", 2, `{"field":"tags","operator":"contains_any","value":["bug","ui"]}`)

	lanes, err := repo.GetLanesWithTasks(ctx, project.ID)
	if err != nil {
		t.Fatalf("GetLanesWithTasks: %v", err)
	}
	// contains_all (pos1): only task with BOTH tags
	assertSameSet(t, taskIDs(lanes[0].Tasks), []uuid.UUID{tBugUI})
	// contains_any (pos2): bug-only matches; bug+ui was already taken by higher-priority lane
	assertSameSet(t, taskIDs(lanes[1].Tasks), []uuid.UUID{tBug})
}

func TestBoardRepository_Integration_IT17_AssigneeAndNull(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	user, project, todo, _ := createUserProjectStatus(t, db)
	defer cleanupProject(t, db, project.ID)

	assigned := createTask(t, db, project.ID, user.ID, todo.ID, "Assigned", "high")
	unassigned := createTask(t, db, project.ID, user.ID, todo.ID, "Unassigned", "high")
	mustExec(t, db, `UPDATE tasks SET assignee_id=? WHERE id=?`, user.ID, assigned)

	createLane(t, db, project.ID, "NoAssignee", 1, `{"field":"assignee","operator":"is_null"}`)
	createLane(t, db, project.ID, "HasAssignee", 2, `{"field":"assignee","operator":"is_not_null"}`)

	lanes, err := repo.GetLanesWithTasks(ctx, project.ID)
	if err != nil {
		t.Fatalf("GetLanesWithTasks: %v", err)
	}
	assertSameSet(t, taskIDs(lanes[0].Tasks), []uuid.UUID{unassigned})
	assertSameSet(t, taskIDs(lanes[1].Tasks), []uuid.UUID{assigned})
}

func TestBoardRepository_Integration_IT18_ComputedTimeCharacteristics(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	user, project, todo, _ := createUserProjectStatus(t, db)
	defer cleanupProject(t, db, project.ID)

	oldOverdue := createTask(t, db, project.ID, user.ID, todo.ID, "OldOverdue", "high")
	fresh := createTask(t, db, project.ID, user.ID, todo.ID, "Fresh", "high")
	// oldOverdue: created 40 days ago, due 10 days ago (overdue, age > 30)
	mustExec(t, db, `UPDATE tasks SET created_at=NOW() - INTERVAL '40 days', due_date=NOW() - INTERVAL '10 days' WHERE id=?`, oldOverdue)
	// fresh: created now, due in 10 days
	mustExec(t, db, `UPDATE tasks SET created_at=NOW(), due_date=NOW() + INTERVAL '10 days' WHERE id=?`, fresh)

	createLane(t, db, project.ID, "OverdueOld", 1, `{"logic":"and","condition_1":{"field":"is_overdue","operator":"=","value":true},"condition_2":{"field":"age_days","operator":">","value":30}}`)
	createLane(t, db, project.ID, "NotOverdue", 2, `{"field":"is_overdue","operator":"=","value":false}`)

	lanes, err := repo.GetLanesWithTasks(ctx, project.ID)
	if err != nil {
		t.Fatalf("GetLanesWithTasks: %v", err)
	}
	assertSameSet(t, taskIDs(lanes[0].Tasks), []uuid.UUID{oldOverdue})
	assertSameSet(t, taskIDs(lanes[1].Tasks), []uuid.UUID{fresh})
}

func TestBoardRepository_Integration_IT19_ProjectIsolation(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	user, project1, todo1, _ := createUserProjectStatus(t, db)
	project2, todo2 := createProjectWithStatus(t, db, user, "P2")
	defer cleanupProject(t, db, project1.ID)
	defer cleanupProject(t, db, project2.ID)

	t1 := createTask(t, db, project1.ID, user.ID, todo1.ID, "P1", "high")
	t2 := createTask(t, db, project2.ID, user.ID, todo2.ID, "P2", "high")
	createLane(t, db, project1.ID, "High", 1, `{"field":"priority","operator":"=","value":"high"}`)
	createLane(t, db, project2.ID, "High", 1, `{"field":"priority","operator":"=","value":"high"}`)

	lanes1, err := repo.GetLanesWithTasks(ctx, project1.ID)
	if err != nil {
		t.Fatalf("project1: %v", err)
	}
	lanes2, err := repo.GetLanesWithTasks(ctx, project2.ID)
	if err != nil {
		t.Fatalf("project2: %v", err)
	}
	assertSameSet(t, taskIDs(lanes1[0].Tasks), []uuid.UUID{t1})
	assertSameSet(t, taskIDs(lanes2[0].Tasks), []uuid.UUID{t2})
}

func TestBoardRepository_Integration_IT21_SpecialCharsAndApostropheRealSQL(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	user, project, todo, _ := createUserProjectStatus(t, db)
	defer cleanupProject(t, db, project.ID)

	// full chain: DSL -> Parser -> AST -> JSONB -> SQLGenerator -> Postgres
	// Double quotes are used as string delimiters in DSL, so apostrophe is safe inside.
	node, err := pkg.NewRuleParser(`title = "O'Hara"`).Parse()
	if err != nil {
		t.Fatalf("parse DSL with apostrophe: %v", err)
	}
	ast, err := json.Marshal(node)
	if err != nil {
		t.Fatalf("marshal AST: %v", err)
	}

	taskMatch := createTask(t, db, project.ID, user.ID, todo.ID, "O'Hara", "high")
	_ = createTask(t, db, project.ID, user.ID, todo.ID, "Other", "high")
	createLane(t, db, project.ID, "Apostrophe", 1, string(ast))

	lanes, err := repo.GetLanesWithTasks(ctx, project.ID)
	if err != nil {
		t.Fatalf("GetLanesWithTasks: %v", err)
	}
	assertSameSet(t, taskIDs(lanes[0].Tasks), []uuid.UUID{taskMatch})
}

func TestBoardRepository_Integration_IT22_JoinGroupByNoDuplicateTasks(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewBoardRepository(db)
	ctx := context.Background()
	user, project, todo, _ := createUserProjectStatus(t, db)
	defer cleanupProject(t, db, project.ID)

	taskID := createTask(t, db, project.ID, user.ID, todo.ID, "Commented", "high")
	other := createTask(t, db, project.ID, user.ID, todo.ID, "NoComments", "high")
	// two comments on same task -> join/group by must not duplicate task
	mustExec(t, db, `INSERT INTO comments (id,task_id,user_id,content,created_at,updated_at) VALUES (?,?,?,?,NOW(),NOW())`, uuid.New(), taskID, user.ID, "c1")
	mustExec(t, db, `INSERT INTO comments (id,task_id,user_id,content,created_at,updated_at) VALUES (?,?,?,?,NOW(),NOW())`, uuid.New(), taskID, user.ID, "c2")
	_ = other

	createLane(t, db, project.ID, "HasComments", 1, `{"field":"comments_count","operator":">","value":1}`)

	lanes, err := repo.GetLanesWithTasks(ctx, project.ID)
	if err != nil {
		t.Fatalf("GetLanesWithTasks: %v", err)
	}
	got := taskIDs(lanes[0].Tasks)
	assertSameSet(t, got, []uuid.UUID{taskID})
	if len(got) != 1 {
		t.Fatalf("duplicate tasks in lane: %v", got)
	}
}
