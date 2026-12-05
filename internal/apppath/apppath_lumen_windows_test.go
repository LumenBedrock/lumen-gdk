// SPDX-License-Identifier: GPL-3.0-only
// Lumen change: lumen-gdk keeps every file of its own in %LOCALAPPDATA%\Lumen\gdk.

package apppath

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLumenGDKKeepsEverythingInItsOwnFolder(t *testing.T) {
	roaming, local := t.TempDir(), t.TempDir()
	t.Setenv("APPDATA", roaming)
	t.Setenv("LOCALAPPDATA", local)
	SetBaseRootOverride("")
	lumenGDK = true
	t.Cleanup(func() { lumenGDK = false })

	root := filepath.Join(local, "Lumen", "gdk")
	inst, err := InstancesDir()
	if err != nil {
		t.Fatal(err)
	}
	inst2, err := InstallersDir()
	if err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string]string{
		"ConfigPath": ConfigPath(), "LocalDir": LocalDir(), "LogsDir": LogsDir(), "AccountsDir": AccountsDir(),
		"WebView2Dir": WebView2Dir(), "BaseRoot": BaseRoot(), "CacheDir": CacheDir(), "InstancesDir": inst,
		"InstallersDir": inst2, "MigrationLockPath": MigrationLockPath(), "GamertagsPath": GamertagsPath(),
	} {
		if !strings.HasPrefix(got, root+string(filepath.Separator)) && got != root {
			t.Errorf("%s() = %q, not in %q", name, got, root)
		}
	}
	if err := EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{roaming, local} {
		ents, _ := os.ReadDir(dir)
		for _, e := range ents {
			if dir == roaming || e.Name() != "Lumen" {
				t.Errorf("wrote %s outside Lumen\\gdk", filepath.Join(dir, e.Name()))
			}
		}
	}
}
