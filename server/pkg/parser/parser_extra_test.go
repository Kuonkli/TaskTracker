package pkg

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParsePriorityAndNesting(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		validate func(*testing.T, *ConditionNode)
	}{
		{
			name:  "AND has higher priority than OR",
			input: "priority = 'high' OR priority = 'critical' AND is_overdue = true",
			validate: func(t *testing.T, n *ConditionNode) {
				if n.Logic != "or" {
					t.Fatalf("top logic=%s want or", n.Logic)
				}
				if n.Condition2 == nil || n.Condition2.Logic != "and" {
					t.Fatalf("right side must be AND")
				}
			},
		},
		{
			name:  "parentheses override priority",
			input: "(priority = 'high' OR priority = 'critical') AND is_overdue = true",
			validate: func(t *testing.T, n *ConditionNode) {
				if n.Logic != "and" {
					t.Fatalf("top logic=%s want and", n.Logic)
				}
				if n.Condition1 == nil || n.Condition1.Logic != "or" || !n.Condition1.IsBraced {
					t.Fatalf("left side must be braced OR")
				}
			},
		},
		{
			name:  "nested parentheses",
			input: "((priority = 'high' OR priority = 'critical') AND assignee is_not_null) OR is_overdue = true",
			validate: func(t *testing.T, n *ConditionNode) {
				if n.Logic != "or" {
					t.Fatalf("top logic=%s want or", n.Logic)
				}
				if n.Condition1 == nil || n.Condition1.Logic != "and" {
					t.Fatalf("left side must be AND")
				}
			},
		},
		{
			name:  "NOT over simple condition",
			input: "NOT (assignee = 'john_doe')",
			validate: func(t *testing.T, n *ConditionNode) {
				if !n.IsNot || n.Condition1 == nil {
					t.Fatalf("expected NOT node")
				}
				if n.Condition1.Field != "assignee" || n.Condition1.Operator != "=" {
					t.Fatalf("unexpected inner condition: %+v", n.Condition1)
				}
			},
		},
		{
			name:  "NOT over composite condition",
			input: "NOT (priority = 'high' AND is_overdue = true)",
			validate: func(t *testing.T, n *ConditionNode) {
				if !n.IsNot || n.Condition1 == nil || n.Condition1.Logic != "and" {
					t.Fatalf("expected NOT(AND)")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node, err := NewRuleParser(tt.input).Parse()
			if err != nil {
				t.Fatalf("Parse() error=%v", err)
			}
			tt.validate(t, node)
		})
	}
}

func TestParseValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr string
	}{
		{name: "empty", input: "", wantErr: "empty"},
		{name: "unknown field", input: "unknown_field = 'x'", wantErr: "expected field"},
		{name: "operator not allowed for field", input: "priority > 'high'", wantErr: "not allowed"},
		{name: "missing value", input: "priority =", wantErr: "incomplete condition"},
		{name: "unclosed quote", input: "title = 'oops", wantErr: "unclosed quote"},
		{name: "unbalanced paren", input: "(priority = 'high'", wantErr: "missing closing parenthesis"},
		{name: "extra token", input: "priority = 'high' 'low'", wantErr: "unexpected token"},
		{name: "in requires paren", input: "priority in 'high'", wantErr: "expected '('"},
		{name: "string field needs quotes", input: "priority = high", wantErr: "quoted"},
		{name: "null not allowed", input: "priority is_null", wantErr: "cannot be NULL"},
		{name: "contains_any only tags", input: "priority contains_any ('high')", wantErr: "not allowed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewRuleParser(tt.input).Parse()
			if err == nil {
				t.Fatalf("expected error")
			}
			if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(tt.wantErr)) {
				t.Fatalf("error=%q want contains %q", err.Error(), tt.wantErr)
			}
		})
	}
}

func TestParseNullAndListOperators(t *testing.T) {
	t.Run("is_null on nullable field", func(t *testing.T) {
		n, err := NewRuleParser("assignee is_null").Parse()
		if err != nil {
			t.Fatalf("err=%v", err)
		}
		if n.Field != "assignee" || n.Operator != "is_null" || n.Value != nil {
			t.Fatalf("unexpected node: %+v", n)
		}
	})
	t.Run("is_not_null on description", func(t *testing.T) {
		n, err := NewRuleParser("description is_not_null").Parse()
		if err != nil {
			t.Fatalf("err=%v", err)
		}
		if n.Field != "description" || n.Operator != "is_not_null" {
			t.Fatalf("unexpected node: %+v", n)
		}
	})
	t.Run("not_in list", func(t *testing.T) {
		n, err := NewRuleParser("priority not_in ('low','medium')").Parse()
		if err != nil {
			t.Fatalf("err=%v", err)
		}
		v := n.Value.([]interface{})
		if len(v) != 2 || v[0] != "low" || v[1] != "medium" {
			t.Fatalf("unexpected value: %#v", n.Value)
		}
	})
	t.Run("numeric negative and decimal", func(t *testing.T) {
		n, err := NewRuleParser("days_to_overdue >= -1.5").Parse()
		if err != nil {
			t.Fatalf("err=%v", err)
		}
		if n.Value.(float64) != -1.5 {
			t.Fatalf("value=%v", n.Value)
		}
	})
}

func TestASTSerializationRoundTrip(t *testing.T) {
	input := "(priority = 'high' OR priority = 'critical') AND assignee is_not_null"
	node, err := NewRuleParser(input).Parse()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	b, err := json.Marshal(node)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var restored ConditionNode
	if err := json.Unmarshal(b, &restored); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if restored.Logic != "and" || restored.Condition1 == nil || restored.Condition1.Logic != "or" {
		t.Fatalf("restored structure mismatch: %+v", restored)
	}
	if !restored.Condition1.IsBraced {
		t.Fatalf("expected braced flag preserved")
	}
}
