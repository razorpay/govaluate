package govaluate

import "testing"

func TestOptimizerIdentifierComparisons(t *testing.T) {
	list := []interface{}{"other", "MSTRMMTB2C", float64(42)}
	params := map[string]interface{}{
		"$payment.optimizer_identifier_1": "mstrmmtb2c",
		"$payment.optimizer_identifier_2": "Abcbcbc",
		"$payment.optimizer_identifier_3": "AgentC",
		"$payment.custom_identifier_1":    "AgentC",
		"$payment.optimizer_identifier_4": "AgentC",
		"ids":                             list,
	}
	for _, tc := range []struct {
		expression string
		want       bool
	}{
		{"[$payment.optimizer_identifier_1] in ('OTHER','MSTRMMTB2C')", true},
		{"[$payment.optimizer_identifier_2] == 'abcbcbc'", true},
		{"[$payment.optimizer_identifier_3] != 'AGENTC'", false},
		{"'AGENTC' == ([$payment.optimizer_identifier_3])", true},
		{"[$payment.optimizer_identifier_1] not_in ids", false},
		{"[$payment.optimizer_identifier_3] in ids", false},
		{"[$payment.optimizer_identifier_3] == 'AgentC '", false},
		{"[$payment.optimizer_identifier_3] == 'AgentD'", false},
		{"[$payment.optimizer_identifier_3] != 'AgentD'", true},
		{"[$payment.optimizer_identifier_3] not_in ids", true},
		{"[$payment.optimizer_identifier_3] == 'agentc' && [$payment.custom_identifier_1] == 'agentc'", false},
		{"[$payment.optimizer_identifier_4] in ('AGENTC','other')", false},
		{"[$payment.optimizer_identifier_3] =~ '^agentc$'", false},
		{"[$payment.optimizer_identifier_3] + '!' == 'AgentC!'", true},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			expr, err := NewEvaluableExpression(tc.expression)
			if err != nil {
				t.Fatal(err)
			}
			got, err := expr.Evaluate(params)
			if err != nil || got != tc.want {
				t.Fatalf("got %v, %v, want %v", got, err, tc.want)
			}
		})
	}
	if list[1] != "MSTRMMTB2C" || params["$payment.optimizer_identifier_2"] != "Abcbcbc" {
		t.Fatal("comparison modified the caller's values")
	}
}

func TestOptimizerIdentifierRejectsMixedEqualityTypes(t *testing.T) {
	expr, err := NewEvaluableExpression("[$payment.optimizer_identifier_3] == 42")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := expr.Evaluate(map[string]interface{}{"$payment.optimizer_identifier_3": "42"}); err == nil {
		t.Fatal("expected the existing equality type check to reject string and number")
	}
}

func TestOptimizerIdentifierReusedExpression(t *testing.T) {
	expr, err := NewEvaluableExpression("[$payment.optimizer_identifier_1] in ('Agent', 42)")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		input interface{}
		want  bool
	}{{"AGENT", true}, {"other", false}, {float64(42), true}, {"42", false}, {"", false}} {
		got, err := expr.Evaluate(map[string]interface{}{"$payment.optimizer_identifier_1": tc.input})
		if err != nil || got != tc.want {
			t.Fatalf("input %v got %v, %v, want %v", tc.input, got, err, tc.want)
		}
	}
}
