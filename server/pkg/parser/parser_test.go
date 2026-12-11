package pkg

import (
	"strings"
	"testing"
)

func TestParseSimpleCondition(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		validate func(*testing.T, *ConditionNode)
	}{
		{
			name:  "простое равенство со строкой в кавычках",
			input: "priority = 'high'",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Field != "priority" {
					t.Errorf("Field = %v, want priority", node.Field)
				}
				if node.Operator != "=" {
					t.Errorf("Operator = %v, want =", node.Operator)
				}
				if node.Value != "high" {
					t.Errorf("Value = %v, want high", node.Value)
				}
				if node.Logic != "" {
					t.Error("простое условие не должно иметь Logic")
				}
			},
		},
		{
			name:  "простое неравенство со строкой в кавычках",
			input: "assignee != 'ivan_ivanov'",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Field != "assignee" || node.Operator != "!=" || node.Value != "ivan_ivanov" {
					t.Error("неправильное условие")
				}
			},
		},
		{
			name:  "числовое значение (без кавычек)",
			input: "age_days > 7",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Field != "age_days" || node.Operator != ">" || node.Value != float64(7) {
					t.Error("неправильное условие")
				}
			},
		},
		{
			name:  "оператор contains со строкой в кавычках",
			input: "title contains 'bug'",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Field != "title" || node.Operator != "contains" || node.Value != "bug" {
					t.Error("неправильное условие")
				}
			},
		},
		{
			name:  "булево поле true (без кавычек)",
			input: "is_completed = true",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Field != "is_completed" || node.Operator != "=" || node.Value != true {
					t.Errorf("неправильное условие: Field=%v Operator=%v Value=%v", node.Field, node.Operator, node.Value)
				}
			},
		},
		{
			name:  "булево поле false (без кавычек)",
			input: "is_overdue = false",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Field != "is_overdue" || node.Operator != "=" || node.Value != false {
					t.Error("неправильное условие")
				}
			},
		},
		{
			name:  "оператор in с массивом строк в кавычках",
			input: "priority in ('high', 'critical')",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Field != "priority" || node.Operator != "in" {
					t.Error("неправильное поле или оператор")
				}
				values, ok := node.Value.([]interface{})
				if !ok || len(values) != 2 || values[0] != "high" || values[1] != "critical" {
					t.Errorf("неправильный массив значений: %v", node.Value)
				}
			},
		},
		{
			name:  "оператор in с одним значением в кавычках",
			input: "priority in ('critical')",
			validate: func(t *testing.T, node *ConditionNode) {
				values, ok := node.Value.([]interface{})
				if !ok || len(values) != 1 || values[0] != "critical" {
					t.Error("неправильный массив значений")
				}
			},
		},
		{
			name:  "оператор not_in с массивом строк в кавычках",
			input: "priority not_in ('low', 'medium')",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Operator != "not_in" {
					t.Error("должен быть not_in")
				}
			},
		},
		{
			name:  "оператор contains_any с массивом строк в кавычках",
			input: "tags contains_any ('bug', 'critical')",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Field != "tags" || node.Operator != "contains_any" {
					t.Error("неправильное поле или оператор")
				}
				values, ok := node.Value.([]interface{})
				if !ok || len(values) != 2 || values[0] != "bug" || values[1] != "critical" {
					t.Errorf("неправильные значения: %v", node.Value)
				}
			},
		},
		{
			name:  "оператор contains_all с массивом строк в кавычках",
			input: "tags contains_all ('frontend', 'backend')",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Field != "tags" || node.Operator != "contains_all" {
					t.Error("неправильное поле или оператор")
				}
				values, ok := node.Value.([]interface{})
				if !ok || len(values) != 2 || values[0] != "frontend" || values[1] != "backend" {
					t.Errorf("неправильные значения: %v", node.Value)
				}
			},
		},
		{
			name:  "is_null оператор (без кавычек)",
			input: "assignee is_null",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Field != "assignee" || node.Operator != "is_null" || node.Value != nil {
					t.Error("неправильное поле или оператор")
				}
			},
		},
		{
			name:  "is_not_null оператор (без кавычек)",
			input: "assignee is_not_null",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Field != "assignee" || node.Operator != "is_not_null" || node.Value != nil {
					t.Error("неправильное поле или оператор")
				}
			},
		},
		{
			name:  "not_contains оператор со строкой в кавычках",
			input: "title not_contains 'spam'",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Field != "title" || node.Operator != "not_contains" || node.Value != "spam" {
					t.Error("неправильное условие")
				}
			},
		},
		{
			name:  "отрицательное число (без кавычек)",
			input: "days_to_overdue < -1",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Value != float64(-1) {
					t.Error("неправильное отрицательное число")
				}
			},
		},
		{
			name:  "значение с пробелами в кавычках",
			input: "title = '[Error] bug fix'",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Value != "[Error] bug fix" {
					t.Errorf("Value = %v, want '[Error] bug fix'", node.Value)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewRuleParser(tt.input)
			node, err := parser.Parse()

			if err != nil {
				t.Errorf("Parse() error = %v", err)
				return
			}

			tt.validate(t, node)
		})
	}
}

func TestParseComplexConditions(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		validate func(*testing.T, *ConditionNode)
	}{
		{
			name:  "AND условие с isBraced: false",
			input: "priority = 'high' AND assignee = 'ivan_ivanov'",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Logic != "and" {
					t.Errorf("Logic = %v, want and", node.Logic)
				}
				if node.IsBraced != false {
					t.Error("верхний уровень должен быть isBraced: false")
				}
				if node.Condition1 == nil || node.Condition2 == nil {
					t.Fatal("условия nil")
				}
				if node.Condition1.Field != "priority" || node.Condition1.Value != "high" {
					t.Error("Condition1 неправильный")
				}
				if node.Condition2.Field != "assignee" || node.Condition2.Value != "ivan_ivanov" {
					t.Error("Condition2 неправильный")
				}
			},
		},
		{
			name:  "OR условие с isBraced: false",
			input: "priority = 'high' OR priority = 'critical'",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Logic != "or" {
					t.Errorf("Logic = %v, want or", node.Logic)
				}
				if node.IsBraced != false {
					t.Error("верхний уровень должен быть isBraced: false")
				}
			},
		},
		{
			name:  "скобки дают isBraced: true",
			input: "(priority = 'high' OR priority = 'critical')",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Logic != "or" {
					t.Error("должен быть OR")
				}
				if node.IsBraced != true {
					t.Error("скобки должны давать isBraced: true")
				}
			},
		},
		{
			name:  "скобки с AND внутри скобок",
			input: "(priority = 'high' OR priority = 'critical') AND assignee = 'ivan_ivanov'",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Logic != "and" {
					t.Error("Верхний уровень должен быть AND")
				}
				if node.IsBraced != false {
					t.Error("верхний AND без скобок - isBraced: false")
				}
				if node.Condition1.Logic != "or" {
					t.Error("Левая часть должна быть OR")
				}
				if node.Condition1.IsBraced != true {
					t.Error("левая часть в скобках - isBraced: true")
				}
				if node.Condition2.Field != "assignee" {
					t.Error("Правая часть должна быть assignee")
				}
			},
		},
		{
			name:  "NOT с условием",
			input: "NOT(assignee = 'ivan_ivanov')",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.IsNot != true {
					t.Error("IsNot должно быть true")
				}
				if node.Condition1 == nil {
					t.Fatal("Condition1 nil")
				}
				if node.Condition1.Field != "assignee" || node.Condition1.Value != "ivan_ivanov" {
					t.Error("Внутреннее условие неправильное")
				}
			},
		},
		{
			name:  "вложенные скобки",
			input: "((priority = 'critical' AND is_overdue = true) OR tags contains 'urgent') AND days_to_overdue <= 2",
			validate: func(t *testing.T, node *ConditionNode) {
				if node.Logic != "and" {
					t.Error("верхний уровень AND")
				}
				if node.IsBraced != false {
					t.Error("верхнее условие без скобок")
				}
				if node.Condition1.IsBraced != true {
					t.Error("вложенное в скобках")
				}
				if node.Condition1.Logic != "or" {
					t.Error("внутри OR")
				}
				if node.Condition1.Condition1.IsBraced != true {
					t.Error("двойные скобки")
				}
				if node.Condition1.Condition1.Logic != "and" {
					t.Error("внутри AND")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewRuleParser(tt.input)
			node, err := parser.Parse()

			if err != nil {
				t.Errorf("Parse() error = %v", err)
				return
			}

			tt.validate(t, node)
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectError bool
		errorText   string
	}{
		{
			name:        "пустая строка",
			input:       "",
			expectError: true,
			errorText:   "empty rule",
		},
		{
			name:        "только оператор",
			input:       "AND",
			expectError: true,
			errorText:   "incomplete condition",
		},
		{
			name:        "незаконченное условие",
			input:       "priority =",
			expectError: true,
			errorText:   "incomplete condition",
		},
		{
			name:        "незакрытая скобка",
			input:       "(priority = 'high'",
			expectError: true,
			errorText:   "missing closing parenthesis",
		},
		{
			name:        "лишняя закрывающая скобка",
			input:       "priority = 'high')",
			expectError: true,
			errorText:   "unexpected token",
		},
		{
			name:        "AND без правой части",
			input:       "priority = 'high' AND",
			expectError: true,
			errorText:   "unexpected end of expression",
		},
		{
			name:        "NOT без скобок",
			input:       "NOT priority = 'high'",
			expectError: true,
			errorText:   "expected '('",
		},
		{
			name:        "строка без кавычек",
			input:       "priority = high",
			expectError: true,
			errorText:   "requires quoted value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewRuleParser(tt.input)
			_, err := parser.Parse()

			if tt.expectError && err == nil {
				t.Error("Ожидалась ошибка, но её нет")
				return
			}
			if !tt.expectError && err != nil {
				t.Errorf("Не ожидалось ошибки, но получили: %v", err)
				return
			}
			if tt.expectError && err != nil && tt.errorText != "" {
				if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(tt.errorText)) {
					t.Errorf("Ошибка = %v, ожидалось содержит %v", err, tt.errorText)
				}
			}
		})
	}
}
