package headertest_test

import (
	"testing"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/headertest"
)

type deviceType int32

type identifier string

func TestSameValue(t *testing.T) {
	tests := []struct {
		literal string
		goValue any
		want    bool
	}{
		{"7", deviceType(7), true},
		{"8", deviceType(7), false},
		{"-9999", -9999.0, true},
		{"49", uint(49), true},
		{`"-2"`, "-2", true},
		{`"ANY"`, identifier("ANY"), true},
		{`"-2"`, -2, false},
		{"-2", "-2", false},
		{"1 << 4", 16, false},
	}
	for _, test := range tests {
		if got := headertest.SameValue(test.literal, test.goValue); got != test.want {
			t.Errorf("SameValue(%s, %#v) = %v, want %v", test.literal, test.goValue, got, test.want)
		}
	}
}
