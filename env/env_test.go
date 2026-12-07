package env

import "testing"

func TestEnv(t *testing.T) {
	parent := New(nil)
	parent.Define("x", 1)
	child := New(parent)
	if v, ok := child.Get("x"); !ok || v != 1 {
		t.Errorf("child Get(x) = %v, %v", v, ok)
	}
	child.Define("x", 2)
	if v, _ := child.Get("x"); v != 2 {
		t.Errorf("child shadow = %v", v)
	}
	if v, _ := parent.Get("x"); v != 1 {
		t.Errorf("parent changed to %v", v)
	}
	if _, ok := child.Get("missing"); ok {
		t.Error("missing name found")
	}
	other := New(nil)
	other.Define("y", 3)
	child.SetParent(other)
	if v, ok := child.Get("y"); !ok || v != 3 || child.Parent() != other {
		t.Errorf("SetParent: Get(y) = %v, %v", v, ok)
	}
}
