package test

import (
	"gofund/internal/validator"
	"testing"
)

func TestIsTransactionTypeValid(t *testing.T) {
	tests := []struct {
		name string
		input string
		want bool
	}{
		{name: "valid income", input: "income", want: true},
		{name: "valid expense", input: "expense", want: true},
		{name: "empty string", input: "", want: false},
		{name: "uppercase should fail", input: "INCOME", want: false},
		{name: "random type", input: "transfer", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validator.IsTransactionTypeValid(tt.input)
			if got != tt.want {
				t.Errorf("IsTransactionTypeValid(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}