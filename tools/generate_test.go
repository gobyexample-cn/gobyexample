package main

import "testing"

func TestExampleNames(t *testing.T) {
	for _, tc := range []struct{ line, id, title string }{
		{"Hello World", "hello-world", "Hello World"},
		{"Epoch->时间戳", "epoch", "时间戳"},
		{"Time Formatting / Parsing->时间的格式化和解析", "time-formatting-parsing", "时间的格式化和解析"},
		{"Exec'ing Processes->执行进程", "execing-processes", "执行进程"},
	} {
		ex := newExample(tc.line)
		if ex.ID != tc.id || ex.Name != tc.title {
			t.Errorf("%q: got (%q, %q), want (%q, %q)", tc.line, ex.ID, ex.Name, tc.id, tc.title)
		}
	}
}
