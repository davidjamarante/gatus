package jsonpath

import "testing"

// FuzzEval feeds arbitrary paths and bodies to Eval. The body comes straight from the
// monitored endpoint, so it must never be able to crash the watchdog.
func FuzzEval(f *testing.F) {
	f.Add("data.name", []byte(`{"data":{"name":"john"}}`))
	f.Add("data[0].id", []byte(`{"data":[{"id":1}]}`))
	f.Add("[0][1]", []byte(`[[1,2],[3,4]]`))
	f.Add(`data["name.with.dots"]`, []byte(`{"data":{"name.with.dots":true}}`))
	f.Add("", []byte(`[]`))
	f.Fuzz(func(t *testing.T, path string, body []byte) {
		output, length, err := Eval(path, body)
		if err != nil && (output != "" || length != 0) {
			t.Fatalf("Eval(%q, %q) returned output %q and length %d along with error %v", path, body, output, length, err)
		}
	})
}
