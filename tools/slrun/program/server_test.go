package program

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
)

// Programs that start at the same moment get the same machine key, and only the key stays in the directory.
//
// REQ: CONN-004
func TestMachineKeyCreatedOnce(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "keys")
	keys := make([][]byte, 16)
	errs := make([]error, len(keys))
	var wg sync.WaitGroup
	for i := range keys {
		wg.Add(1)
		go func() {
			defer wg.Done()
			keys[i], errs[i] = (&Program{KeyDir: dir}).machineKey(true)
		}()
	}
	wg.Wait()
	for i := range keys {
		if errs[i] != nil || !bytes.Equal(keys[i], keys[0]) || len(keys[i]) == 0 {
			t.Fatalf("program %d: %v, another key: %v", i, errs[i], !bytes.Equal(keys[i], keys[0]))
		}
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 || files[0].Name() != "machine.key" {
		t.Errorf("files left in the directory: %v %v", files, err)
	}
	if info, err := os.Stat(filepath.Join(dir, "machine.key")); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("the key file: %v %v", info, err)
	}
}
