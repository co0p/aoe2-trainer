package main

import (
	"testing"

	"github.com/co0p/aoe2-trainer/internal/adapters/xslint"
)

func TestRunValid(t *testing.T) {
	src := `int add(int a, int b) {
    return (a + b);
}`
	errors := xslint.Check(src, "test.xs")
	if len(errors) > 0 {
		t.Errorf("valid script has errors: %v", errors)
	}
}

func TestRunInvalid(t *testing.T) {
	src := `int getValue() {
    return 42;
}`
	errors := xslint.Check(src, "test.xs")
	if len(errors) == 0 {
		t.Error("should detect missing parentheses in return")
	}
}
