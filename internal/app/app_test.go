package app

import (
	"testing"

	"github.com/Anymore0010/FieldGo/internal/converter"
)

func TestRulesCompatibleWithSample(t *testing.T) {
	sample, err := converter.NewCustomerSample()
	if err != nil {
		t.Fatal(err)
	}
	if !rulesCompatible(sample.Fields, converter.CustomerSampleRules()) {
		t.Fatal("customer rules should compile against the sample")
	}
	missing := []converter.Rule{{Source: "不存在的字段", Target: "x"}}
	if rulesCompatible(sample.Fields, missing) {
		t.Fatal("a rule with a missing source should be incompatible")
	}
}

func TestEqualStrings(t *testing.T) {
	if !equalStrings([]string{"a", "b"}, []string{"a", "b"}) {
		t.Fatal("equal slices differ")
	}
	if equalStrings([]string{"a"}, []string{"a", "b"}) {
		t.Fatal("different lengths equal")
	}
}
