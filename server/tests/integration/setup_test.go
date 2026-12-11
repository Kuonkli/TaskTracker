//go:build integration

package integration

import (
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func openIntegrationDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN is not set")
	}
	if !strings.Contains(dsn, "task_tracker_test") {
		t.Fatalf("refusing to run integration tests: TEST_DATABASE_DSN must point to task_tracker_test")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	var dbName string
	if err := db.Raw("SELECT current_database()").Scan(&dbName).Error; err != nil {
		t.Fatalf("check current database: %v", err)
	}
	if dbName != "task_tracker_test" {
		t.Fatalf("refusing to run integration tests on database %q", dbName)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get sql db: %v", err)
	}
	t.Cleanup(func() {
		_ = sqlDB.Close()
	})
	return db
}

func mustExec(t *testing.T, db *gorm.DB, sql string, args ...any) {
	t.Helper()
	if err := db.Exec(sql, args...).Error; err != nil {
		t.Fatalf("exec failed: %v\nsql=%s", err, sql)
	}
}

func cleanupProject(t *testing.T, db *gorm.DB, projectID uuid.UUID) {
	t.Helper()
	mustExec(t, db, "DELETE FROM projects WHERE id = ?", projectID)
}

func cleanupUser(t *testing.T, db *gorm.DB, userID uuid.UUID) {
	t.Helper()
	mustExec(t, db, "DELETE FROM users WHERE id = ?", userID)
}
