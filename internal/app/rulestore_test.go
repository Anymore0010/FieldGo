package app

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Anymore0010/FieldGo/internal/converter"
	"github.com/Anymore0010/FieldGo/internal/store"
)

func testRule() converter.Rule {
	return converter.Rule{ID: "r1", Target: "结果", Transform: converter.TransformConstant, Params: converter.Params{Constant: "x"}}
}

func TestBuiltinFullChainRule(t *testing.T) {
	set, err := builtinRuleSet()
	if err != nil {
		t.Fatal(err)
	}
	if set.Name != "全链路表格转换" {
		t.Fatalf("name = %q", set.Name)
	}
	if len(set.Rules) == 0 {
		t.Fatal("builtin has no rules")
	}
	data, err := os.ReadFile(filepath.Join("..", "..", "examples", "全链路表格转换.json"))
	if err != nil {
		t.Fatal(err)
	}
	example, err := converter.ParseRuleSet(data, "全链路表格转换")
	if err != nil {
		t.Fatal(err)
	}
	example.Name = "全链路表格转换"
	if !reflect.DeepEqual(set.Rules, example.Rules) {
		t.Fatal("embedded preset drifted from examples/全链路表格转换.json")
	}
}

func TestUserRuleStoreLifecycle(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	id := newUserRuleID()
	name := uniqueRuleName(store.ConvertTool, "我的规则", "")
	if err := saveUserRule(store.ConvertTool, id, name, []converter.Rule{testRule()}); err != nil {
		t.Fatal(err)
	}
	list := listUserRules(store.ConvertTool)
	if len(list) != 1 || list[0].Name != name || list[0].ID != id {
		t.Fatalf("list = %+v", list)
	}
	set, err := loadUserRule(store.ConvertTool, id)
	if err != nil || set.Name != name || len(set.Rules) != 1 {
		t.Fatalf("loaded = %+v, %v", set, err)
	}
	renamed := uniqueRuleName(store.ConvertTool, "重命名后", id)
	if err := saveUserRule(store.ConvertTool, id, renamed, set.Rules); err != nil {
		t.Fatal(err)
	}
	set, err = loadUserRule(store.ConvertTool, id)
	if err != nil || set.Name != renamed {
		t.Fatalf("renamed = %+v, %v", set, err)
	}
	if got := uniqueRuleName(store.ConvertTool, renamed, ""); got == renamed {
		t.Fatalf("duplicate name should be made unique, got %q", got)
	}
}

func TestLegacyRulesMigrateIntoLibrary(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FIELDGO_DATA_DIR", dir)
	legacy := filepath.Join(dir, "rules.json")
	if err := converter.SaveRuleSet(legacy, "旧规则", []converter.Rule{testRule()}); err != nil {
		t.Fatal(err)
	}
	a := New()
	a.migrateLegacyRules()
	list := listUserRules(store.ConvertTool)
	if len(list) != 1 || list[0].Name != "旧规则" {
		t.Fatalf("migrated list = %+v", list)
	}
	if _, err := os.Stat(legacy + ".migrated"); err != nil {
		t.Fatalf("legacy file not marked migrated: %v", err)
	}
}

func TestSwitchingRulesFlushesPreviousEdits(t *testing.T) {
	t.Setenv("FIELDGO_DATA_DIR", t.TempDir())
	aID, bID := newUserRuleID(), newUserRuleID()
	aRule := converter.Rule{ID: "a1", Target: "A", Transform: converter.TransformConstant, Params: converter.Params{Constant: "a"}}
	bRule := converter.Rule{ID: "b1", Target: "B", Transform: converter.TransformConstant, Params: converter.Params{Constant: "b"}}
	if err := saveUserRule(store.ConvertTool, aID, "规则A", []converter.Rule{aRule}); err != nil {
		t.Fatal(err)
	}
	if err := saveUserRule(store.ConvertTool, bID, "规则B", []converter.Rule{bRule}); err != nil {
		t.Fatal(err)
	}
	a := New()
	a.ready = true
	if !a.selectStoredRule(aID) {
		t.Fatal("select A")
	}
	a.setRules(a.savedRules)
	a.rules.Peek()[0].target.Set("A-edited")
	a.rulesDirty = true
	if !a.selectStoredRule(bID) {
		t.Fatal("select B")
	}
	setA, err := loadUserRule(store.ConvertTool, aID)
	if err != nil {
		t.Fatal(err)
	}
	if setA.Rules[0].Target != "A-edited" {
		t.Fatalf("previous rule was not flushed: %+v", setA.Rules)
	}
	setB, err := loadUserRule(store.ConvertTool, bID)
	if err != nil {
		t.Fatal(err)
	}
	if setB.Rules[0].Target != "B" {
		t.Fatalf("new rule was overwritten: %+v", setB.Rules)
	}
	if a.ruleID != bID || a.ruleName != "规则B" {
		t.Fatalf("active = %q %q", a.ruleID, a.ruleName)
	}
}
