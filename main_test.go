package main

import "testing"

func TestUniqAll(t *testing.T) {
	in := []string{"a", "b", "a", "c", "b"}
	got := uniqLines(in, "all", false)
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("期望 %v, 得到 %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("第 %d 个期望 %q 得到 %q", i, want[i], got[i])
		}
	}
}

func TestUniqAdj(t *testing.T) {
	in := []string{"a", "a", "b", "a"}
	got := uniqLines(in, "adj", false)
	want := []string{"a", "b", "a"}
	if len(got) != 3 {
		t.Fatalf("相邻去重期望 3 行, 得到 %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("第 %d 行期望 %q 得到 %q", i, want[i], got[i])
		}
	}
}

func TestUniqCount(t *testing.T) {
	in := []string{"a", "b", "a"}
	got := uniqLines(in, "all", true)
	if got[0] != "2 a" {
		t.Errorf("计数期望 '2 a', 得到 %q", got[0])
	}
}
