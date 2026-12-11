package pkg

import (
	"strings"
	"testing"
)

func normalizeSQL(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	for strings.Contains(s, "  ") {
		s = strings.ReplaceAll(s, "  ", " ")
	}
	return strings.TrimSpace(s)
}

func mustGenerate(t *testing.T, gen *SQLGenerator, json string) (string, []string, bool) {
	t.Helper()
	sql, joins, groupBy, err := gen.Generate(json)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	return normalizeSQL(sql), joins, groupBy
}

func boolPtr(v bool) *bool { return &v }
func intPtr(v int) *int    { return &v }

func TestSQLGenerator_SimpleConditions(t *testing.T) {
	gen := NewSQLGenerator()

	tests := []struct {
		name          string
		json          string
		expected      string
		wantGroupBy   *bool
		wantJoinCount *int
	}{
		{
			name:          "равенство строки",
			json:          `{"field":"priority","operator":"=","value":"high"}`,
			expected:      "tasks.priority = 'high'",
			wantGroupBy:   boolPtr(false),
			wantJoinCount: intPtr(0),
		},
		{
			name:          "неравенство",
			json:          `{"field":"priority","operator":"!=","value":"low"}`,
			expected:      "tasks.priority != 'low'",
			wantGroupBy:   boolPtr(false),
			wantJoinCount: intPtr(0),
		},
		{
			name:          "числовое значение",
			json:          `{"field":"age_days","operator":">","value":7}`,
			expected:      "EXTRACT(DAY FROM NOW() - tasks.created_at) > 7",
			wantGroupBy:   boolPtr(false),
			wantJoinCount: intPtr(0),
		},
		{
			name:          "меньше или равно",
			json:          `{"field":"days_to_overdue","operator":"<=","value":3}`,
			expected:      "EXTRACT(DAY FROM tasks.due_date - NOW()) <= 3",
			wantGroupBy:   boolPtr(false),
			wantJoinCount: intPtr(0),
		},
		{
			name:          "contains",
			json:          `{"field":"title","operator":"contains","value":"bug"}`,
			expected:      "tasks.title ILIKE '%bug%'",
			wantGroupBy:   boolPtr(false),
			wantJoinCount: intPtr(0),
		},
		{
			name:          "not_contains",
			json:          `{"field":"description","operator":"not_contains","value":"test"}`,
			expected:      "tasks.description NOT ILIKE '%test%'",
			wantGroupBy:   boolPtr(false),
			wantJoinCount: intPtr(0),
		},
		{
			name:          "is_null",
			json:          `{"field":"assignee","operator":"is_null"}`,
			expected:      "assignee_user.nickname IS NULL",
			wantGroupBy:   boolPtr(false),
			wantJoinCount: intPtr(1),
		},
		{
			name:          "is_not_null",
			json:          `{"field":"assignee","operator":"is_not_null"}`,
			expected:      "assignee_user.nickname IS NOT NULL",
			wantGroupBy:   boolPtr(false),
			wantJoinCount: intPtr(1),
		},
		{
			name:          "булево поле is_completed true",
			json:          `{"field":"is_completed","operator":"=","value":true}`,
			expected:      "ps_completed.status_type IS NOT NULL = true",
			wantGroupBy:   boolPtr(false),
			wantJoinCount: intPtr(1),
		},
		{
			name:          "булево поле is_overdue false",
			json:          `{"field":"is_overdue","operator":"=","value":false}`,
			expected:      "(tasks.due_date < NOW() AND tasks.closed_at IS NULL) = false",
			wantGroupBy:   boolPtr(false),
			wantJoinCount: intPtr(0),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sql, joins, groupBy := mustGenerate(t, gen, tt.json)
			if normalizeSQL(tt.expected) != sql {
				t.Errorf("SQL mismatch\n got:  %s\n want: %s", sql, normalizeSQL(tt.expected))
			}
			if tt.wantGroupBy != nil && groupBy != *tt.wantGroupBy {
				t.Errorf("groupBy=%v want %v", groupBy, *tt.wantGroupBy)
			}
			if tt.wantJoinCount != nil && len(joins) != *tt.wantJoinCount {
				t.Errorf("joins=%v want count %d", joins, *tt.wantJoinCount)
			}
		})
	}
}

func TestSQLGenerator_InOperator(t *testing.T) {
	gen := NewSQLGenerator()

	tests := []struct {
		name     string
		json     string
		expected string
	}{
		{
			name:     "IN с двумя значениями",
			json:     `{"field":"priority","operator":"in","value":["high","critical"]}`,
			expected: "tasks.priority IN ('high', 'critical')",
		},
		{
			name:     "NOT IN",
			json:     `{"field":"priority","operator":"not_in","value":["low","medium"]}`,
			expected: "tasks.priority NOT IN ('low', 'medium')",
		},
		{
			name:     "IN с assignee по nickname",
			json:     `{"field":"assignee","operator":"in","value":["john_doe","jane_smith"]}`,
			expected: "assignee_user.nickname IN ('john_doe', 'jane_smith')",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sql, _, _ := mustGenerate(t, gen, tt.json)
			if normalizeSQL(tt.expected) != sql {
				t.Errorf("SQL mismatch\n got:  %s\n want: %s", sql, normalizeSQL(tt.expected))
			}
		})
	}
}

func TestSQLGenerator_ComplexConditions(t *testing.T) {
	gen := NewSQLGenerator()

	tests := []struct {
		name       string
		json       string
		expected   string
		checkJoins bool
	}{
		{
			name: "AND условие с assignee",
			json: `{
				"logic": "and",
				"condition_1": {"field": "priority", "operator": "=", "value": "high"},
				"condition_2": {"field": "assignee", "operator": "=", "value": "john_doe"}
			}`,
			expected:   "(tasks.priority = 'high' AND assignee_user.nickname = 'john_doe')",
			checkJoins: true,
		},
		{
			name: "OR условие",
			json: `{
				"logic": "or",
				"condition_1": {"field": "priority", "operator": "=", "value": "high"},
				"condition_2": {"field": "priority", "operator": "=", "value": "critical"}
			}`,
			expected: "(tasks.priority = 'high' OR tasks.priority = 'critical')",
		},
		{
			name: "NOT условие (простое) с assignee",
			json: `{
				"is_not": true,
				"field": "assignee",
				"operator": "=",
				"value": "john_doe"
			}`,
			expected:   "NOT (assignee_user.nickname = 'john_doe')",
			checkJoins: true,
		},
		{
			name: "NOT условие (сложное)",
			json: `{
				"is_not": true,
				"condition_1": {
					"logic": "and",
					"condition_1": {"field": "priority", "operator": "=", "value": "high"},
					"condition_2": {"field": "assignee", "operator": "=", "value": "john_doe"}
				}
			}`,
			expected:   "NOT ((tasks.priority = 'high' AND assignee_user.nickname = 'john_doe'))",
			checkJoins: true,
		},
		{
			name: "сложное вложенное условие",
			json: `{
				"logic": "and",
				"condition_1": {
					"logic": "or",
					"condition_1": {"field": "priority", "operator": "=", "value": "high"},
					"condition_2": {"field": "priority", "operator": "=", "value": "critical"}
				},
				"condition_2": {
					"is_not": true,
					"field": "assignee",
					"operator": "=",
					"value": "john_doe"
				}
			}`,
			expected:   "((tasks.priority = 'high' OR tasks.priority = 'critical') AND NOT (assignee_user.nickname = 'john_doe'))",
			checkJoins: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sql, joins, _ := mustGenerate(t, gen, tt.json)
			if tt.checkJoins && len(joins) == 0 {
				t.Error("Expected JOIN for assignee field, got none")
			}
			if normalizeSQL(tt.expected) != sql {
				t.Errorf("SQL mismatch\n got:  %s\n want: %s", sql, normalizeSQL(tt.expected))
			}
		})
	}
}

func TestSQLGenerator_Errors(t *testing.T) {
	gen := NewSQLGenerator()

	tests := []struct {
		name      string
		json      string
		errorText string
	}{
		{
			name:      "неверный JSON",
			json:      `{"field": "priority", "operator": "=", "value": "high"`,
			errorText: "invalid JSON",
		},
		{
			name:      "неизвестное поле",
			json:      `{"field": "unknown", "operator": "=", "value": "test"}`,
			errorText: "unknown field",
		},
		{
			name:      "неизвестный оператор",
			json:      `{"field": "priority", "operator": "???", "value": "high"}`,
			errorText: "unknown operator",
		},
		{
			name:      "IN без массива",
			json:      `{"field": "priority", "operator": "in", "value": "high"}`,
			errorText: "operator in requires array",
		},
		{
			name:      "contains_any без массива",
			json:      `{"field": "tags", "operator": "contains_any", "value": "urgent"}`,
			errorText: "contains_any requires array",
		},
		{
			name:      "логический узел без двух условий",
			json:      `{"logic": "and", "condition_1": {"field": "priority", "operator": "=", "value": "high"}}`,
			errorText: "logic node must have two conditions",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, _, err := gen.Generate(tt.json)
			if err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.errorText) {
				t.Fatalf("error=%q, want contains %q", err.Error(), tt.errorText)
			}
		})
	}
}

func TestSQLGenerator_TagsAndSecurity(t *testing.T) {
	gen := NewSQLGenerator()

	t.Run("tags contains uses ANY", func(t *testing.T) {
		sql, joins, groupBy := mustGenerate(t, gen, `{"field":"tags","operator":"contains","value":"bug"}`)
		if !strings.Contains(sql, "= ANY(") {
			t.Fatalf("expected ANY() for tags contains, got: %s", sql)
		}
		if !strings.Contains(sql, "COALESCE(tag.tags_array") {
			t.Fatalf("expected tags array expression, got: %s", sql)
		}
		if len(joins) == 0 {
			t.Fatalf("expected join for tags")
		}
		if !groupBy {
			t.Fatalf("expected groupBy for tags")
		}
	})

	t.Run("tags contains_any and contains_all", func(t *testing.T) {
		sqlAny, _, _ := mustGenerate(t, gen, `{"field":"tags","operator":"contains_any","value":["a","b"]}`)
		if !strings.Contains(sqlAny, "&& ARRAY[") {
			t.Fatalf("expected && ARRAY for contains_any, got: %s", sqlAny)
		}
		sqlAll, _, _ := mustGenerate(t, gen, `{"field":"tags","operator":"contains_all","value":["a","b"]}`)
		if !strings.Contains(sqlAll, "NOT EXISTS") || !strings.Contains(sqlAll, "unnest(ARRAY[") || !strings.Contains(sqlAll, "= ANY(") {
			t.Fatalf("expected contains_all semantics via NOT EXISTS/unnest/ANY, got: %s", sqlAll)
		}
	})

	t.Run("tags null semantics", func(t *testing.T) {
		sqlNull, _, _ := mustGenerate(t, gen, `{"field":"tags","operator":"is_null"}`)
		if !strings.Contains(sqlNull, "COALESCE(array_length(") {
			t.Fatalf("expected array_length null check, got: %s", sqlNull)
		}
		sqlNotNull, _, _ := mustGenerate(t, gen, `{"field":"tags","operator":"is_not_null"}`)
		if !strings.Contains(sqlNotNull, "> 0") {
			t.Fatalf("expected > 0 for is_not_null, got: %s", sqlNotNull)
		}
	})

	t.Run("escapes single quote in string", func(t *testing.T) {
		sql, _, _ := mustGenerate(t, gen, `{"field":"title","operator":"=","value":"O'Hara"}`)
		if !strings.Contains(sql, "'O''Hara'") {
			t.Fatalf("expected escaped quote, got: %s", sql)
		}
	})

	t.Run("escapes LIKE wildcards", func(t *testing.T) {
		sql, _, _ := mustGenerate(t, gen, `{"field":"title","operator":"contains","value":"50%_done"}`)
		if !strings.Contains(sql, `50\%\_done`) {
			t.Fatalf("expected escaped LIKE wildcards, got: %s", sql)
		}
		// also should still be wrapped in %...%
		if !strings.HasPrefix(sql, "tasks.title ILIKE '%") || !strings.HasSuffix(sql, "%'") {
			t.Fatalf("expected ILIKE pattern wrapping, got: %s", sql)
		}
	})

	t.Run("injection-like payload is quoted as literal", func(t *testing.T) {
		payload := "x' OR 1=1 --"
		sql, _, _ := mustGenerate(t, gen, `{"field":"title","operator":"=","value":"x' OR 1=1 --"}`)
		// value must be a single quoted literal with escaped quote; no raw OR 1=1 token injection outside string
		if !strings.Contains(sql, "'x'' OR 1=1 --'") {
			t.Fatalf("expected safely quoted literal, got: %s", sql)
		}
		_ = payload
	})
}

func TestSQLGenerator_GroupByAndJoins(t *testing.T) {
	gen := NewSQLGenerator()

	t.Run("comments_count requires join and group by", func(t *testing.T) {
		sql, joins, groupBy := mustGenerate(t, gen, `{"field":"comments_count","operator":">","value":2}`)
		if !strings.Contains(sql, "COALESCE(com.cnt, 0) > 2") {
			t.Fatalf("unexpected sql: %s", sql)
		}
		if !groupBy {
			t.Fatalf("expected groupBy")
		}
		if len(joins) != 1 {
			t.Fatalf("expected 1 join, got %d: %v", len(joins), joins)
		}
	})

	t.Run("dedup joins for same field repeated", func(t *testing.T) {
		sql, joins, _ := mustGenerate(t, gen, `{"logic":"and","condition_1":{"field":"assignee","operator":"=","value":"a"},"condition_2":{"field":"assignee","operator":"!=","value":"b"}}`)
		if strings.Count(sql, "assignee_user.nickname") != 2 {
			t.Fatalf("expected two comparisons, got: %s", sql)
		}
		if len(joins) != 1 {
			t.Fatalf("expected deduped 1 join, got %d: %v", len(joins), joins)
		}
	})

	t.Run("no joins for simple task field", func(t *testing.T) {
		_, joins, groupBy := mustGenerate(t, gen, `{"field":"priority","operator":"=","value":"high"}`)
		if len(joins) != 0 {
			t.Fatalf("expected no joins, got %v", joins)
		}
		if groupBy {
			t.Fatalf("expected no groupBy")
		}
	})
}
