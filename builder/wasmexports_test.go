package builder

import (
	"os"
	"path/filepath"
	"testing"
)

// wasmModule builds a module with an unknown section (id 13) and an export
// section that exports the given function names.
func wasmModule(exports ...string) []byte {
	data := []byte("\x00asm\x01\x00\x00\x00")
	data = append(data, 13, 2, 0, 0)
	var sec []byte
	sec = append(sec, byte(len(exports)))
	for _, name := range exports {
		sec = append(sec, byte(len(name)))
		sec = append(sec, name...)
		sec = append(sec, 0, 0) // function export, index 0
	}
	data = append(data, 7, byte(len(sec)))
	return append(data, sec...)
}

func TestWasmExportsHTTPHandler(t *testing.T) {
	tests := []struct {
		name    string
		data    []byte
		want    bool
		wantErr bool
	}{
		{"handler", wasmModule("memory", "[async-lift-stackful]wasi:http/handler@0.3.2#handle"), true, false},
		{"command", wasmModule("memory", "wasi:cli/run@0.3.2#run"), false, false},
		{"no exports", wasmModule(), false, false},
		{"not wasm", []byte("hello world"), false, true},
		{"truncated", wasmModule("[async-lift-stackful]wasi:http/handler@0.3.2#handle")[:20], false, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "m.wasm")
			if err := os.WriteFile(path, tc.data, 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := wasmExportsHTTPHandler(path)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, want error %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
