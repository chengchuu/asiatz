package site

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestExtractAPIUsesExportedRootPackage(t *testing.T) {
	t.Parallel()
	_, filename, _, _ := runtime.Caller(0)
	root := filepath.Clean(filepath.Join(filepath.Dir(filename), "..", ".."))
	cfg := testConfig(t)
	docs, err := ExtractAPI(root, cfg.ModulePath)
	if err != nil {
		t.Fatal(err)
	}
	if docs.PackageName != "asiatz" {
		t.Fatalf("package name = %q", docs.PackageName)
	}
	want := map[string]bool{
		"DateTimeLayout": false, "ToUTC": false, "ToUTCDateTime": false,
		"ShanghaiToUTC": false, "ShanghaiDateTimeToUTC": false,
		"TokyoToUTC": false, "TokyoDateTimeToUTC": false,
		"DelhiToUTC": false, "DelhiDateTimeToUTC": false,
		"PyongyangToUTC": false, "PyongyangDateTimeToUTC": false,
	}
	for _, item := range docs.Items {
		if _, ok := want[item.Name]; ok {
			want[item.Name] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Errorf("generated API missing %s", name)
		}
	}
}
