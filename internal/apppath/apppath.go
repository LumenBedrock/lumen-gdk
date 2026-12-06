// Package apppath names every file and directory LeviLauncher owns. The
// layout and its naming rules are specified in README.md next to this file;
// a path the launcher writes is added there first.
//
// Directories are PascalCase, data files lowercase kebab-case. The getters
// only compute paths; EnsureDirs creates the fixed directories once at
// startup, and callers that write below a directory create it themselves.
package apppath

import (
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
)

// Lumen change: lumenGDK is true in lumen-gdk.exe, the binary built from
// cmd/lumen-gdk. It is read from the binary's own build information, so it
// holds before any package variable is set and however the program is
// started. lumen-gdk then keeps every file of its own in
// %LOCALAPPDATA%\Lumen\gdk, apart from LeviLauncher's folders (see LocalDir).
var lumenGDK = func() bool {
	bi, ok := debug.ReadBuildInfo()
	return ok && strings.HasSuffix(bi.Path, "/cmd/lumen-gdk")
}()

// LumenGDK reports whether this is lumen-gdk.exe (Lumen change).
func LumenGDK() bool { return lumenGDK }

const (
	// AppDirName is the product directory below each known folder.
	AppDirName = "LeviLauncher"

	ConfigFileName = "config.json"

	LogsDirName        = "Logs"
	StartupLogFileName = "startup.log"
	AccountsDirName    = "Accounts"
	WebView2DirName    = "WebView2"

	InstancesDirName       = "Instances"
	BackupsDirName         = "Backups"
	WorldBackupsDirName    = "Worlds"
	InstanceBackupsDirName = "Instances"

	CacheDirName      = "Cache"
	InstallersDirName = "Installers"
	UpdatesDirName    = "Updates"
	DownloadsDirName  = "Downloads"
	ImportsDirName    = "Imports"
	// UpgradesDirName stages a new game build while an instance is upgraded in
	// place; it shares the volume of Instances, so the swap is a rename.
	UpgradesDirName            = "Upgrades"
	GDKPendingVersionsFileName = "gdk-pending-versions.json"
	GamertagsFileName          = "gamertags.json"

	// MigrationFileName records a completed migration from the legacy layout
	// (internal/storage); MigrationJournalFileName journals one in progress.
	MigrationFileName        = "storage-migration.json"
	MigrationJournalFileName = "storage-migration.journal"
	// MigrationLockFileName is locked while a process decides the layout
	// and, shared, for as long as it runs on it.
	MigrationLockFileName = "storage-migration.lock"

	// InstanceStateDirName holds the launcher's state inside an instance, as
	// .lip holds the package workspace state.
	InstanceStateDirName       = ".lumenlauncher" // lumen-gdk: was ".levilauncher" (renamed on first use, InstanceStateDir)
	LegacyInstanceStateDirName = ".levilauncher"
	InstanceMetaFileName       = "instance.json"
	InstanceIconFileName       = "icon.ico"
	InstanceAuthKeyMarker      = "xbox-auth-key-v1"
)

// Names of the legacy layout, read by the migration and by
// legacy mode.
const (
	LegacyDefaultExeName  = "levilauncher.exe"
	LegacyLogsDirName     = "logs"
	LegacyAccountsDirName = "microsoft-account"
	LegacyWebViewDirName  = "EBWebView"
	LegacyVersionsDirName = "versions"
	LegacyBackupsDirName  = "backups"
	// LegacyEraABackupDirName is where launchers 0.0.8 and 0.0.9 kept world
	// backups, <data root>\backup\worlds.
	LegacyEraABackupDirName      = "backup"
	LegacyWorldBackupsDirName    = "worlds"
	LegacyInstanceBackupsDirName = "instances"
	LegacyInstallersDirName      = "installers"
	LegacyUpdatesDirName         = "updates"
	LegacyGDKPendingFileName     = "gdk_pending_versions.json"
	LegacyGamertagsFileName      = "user_gamertag_map.json"
	LegacyInstanceMetaFileName   = "version.json"
	LegacyInstanceIconFileName   = "LargeLogo.ico"
	LegacyInstanceAuthKeyMarker  = ".levilauncher-xbox-auth-key-v1"

	// LegacyMigratedConfigFileName is the legacy config.json once migrated,
	// renamed in place so that the legacy directory no longer holds data to
	// migrate.
	LegacyMigratedConfigFileName = "config.migrated.json"
)

var (
	BaseRootOverrideProvider func() string

	mu               sync.RWMutex
	baseRootOverride string
	// legacyDir is set when the launcher runs on the legacy layout because
	// the migration could not complete (see internal/storage).
	legacyDir string
)

func SetBaseRootOverride(path string) {
	mu.Lock()
	baseRootOverride = path
	mu.Unlock()
}

// SetLegacyMode makes every getter return the legacy layout rooted at dir,
// %APPDATA%\<exe name>. An empty dir restores the current layout.
func SetLegacyMode(dir string) {
	mu.Lock()
	legacyDir = strings.TrimSpace(dir)
	mu.Unlock()
}

// LegacyMode returns the legacy directory the launcher runs on, or "".
func LegacyMode() string {
	mu.RLock()
	defer mu.RUnlock()
	return legacyDir
}

func LauncherDir() string {
	exe, err := os.Executable()
	if err != nil {
		cwd, _ := os.Getwd()
		return cwd
	}
	return filepath.Dir(exe)
}

// AppData is the roaming application data folder (FOLDERID_RoamingAppData).
func AppData() string { return roamingAppData() }

// LocalAppData is the local application data folder (FOLDERID_LocalAppData).
func LocalAppData() string { return localAppData() }

// LegacyDir is the directory of the legacy layout: %APPDATA%\<exe name>, the
// exe name lowercased, as WebView2 also used it for its user data.
func LegacyDir() string {
	exeName := LegacyDefaultExeName
	if exe, err := os.Executable(); err == nil {
		if base := strings.TrimSpace(filepath.Base(exe)); base != "" {
			exeName = strings.ToLower(base)
		}
	}
	return filepath.Join(AppData(), exeName)
}

// ConfigDir holds config.json: %APPDATA%\LeviLauncher, small and roamable.
func ConfigDir() string {
	if d := LegacyMode(); d != "" {
		return d
	}
	if lumenGDK { // Lumen change: config.json lives in lumen-gdk's own folder too
		return LocalDir()
	}
	return filepath.Join(AppData(), AppDirName)
}

func ConfigPath() string { return filepath.Join(ConfigDir(), ConfigFileName) }

// LocalDir holds what belongs to this machine: %LOCALAPPDATA%\LeviLauncher.
// It is also the default data root.
func LocalDir() string {
	if lumenGDK { // Lumen change: %LOCALAPPDATA%\Lumen\gdk, and with it the logs, accounts and default data root
		return filepath.Join(LocalAppData(), "Lumen", "gdk")
	}
	return filepath.Join(LocalAppData(), AppDirName)
}

// LogsDir is LocalDir\Logs on Windows, also in legacy mode: the log is
// opened before the migration decides the layout. On macOS it is
// ~/Library/Logs/LeviLauncher (logsDir).
func LogsDir() string { return logsDir() }

func StartupLogPath() string { return filepath.Join(LogsDir(), StartupLogFileName) }

// AccountsDir holds the DPAPI-protected Microsoft account and device records.
func AccountsDir() string {
	if d := LegacyMode(); d != "" {
		return filepath.Join(d, LegacyAccountsDirName)
	}
	return filepath.Join(LocalDir(), AccountsDirName)
}

// WebView2Dir is the WebView2 user data folder; WebView2 creates EBWebView
// below it.
func WebView2Dir() string {
	if d := LegacyMode(); d != "" {
		return d
	}
	return filepath.Join(LocalDir(), WebView2DirName)
}

// MigrationPath and MigrationJournalPath are in LocalDir, which the
// migration never moves.
func MigrationPath() string        { return filepath.Join(LocalDir(), MigrationFileName) }
func MigrationJournalPath() string { return filepath.Join(LocalDir(), MigrationJournalFileName) }
func MigrationLockPath() string    { return filepath.Join(LocalDir(), MigrationLockFileName) }

// DefaultBaseRoot is the data root when config.json names none.
func DefaultBaseRoot() string {
	if d := LegacyMode(); d != "" {
		return d
	}
	return LocalDir()
}

// BaseRoot is the data root: config.json's base_root, or DefaultBaseRoot.
func BaseRoot() string {
	mu.RLock()
	override := strings.TrimSpace(baseRootOverride)
	mu.RUnlock()
	if override != "" {
		return override
	}
	if BaseRootOverrideProvider != nil {
		if v := strings.TrimSpace(BaseRootOverrideProvider()); v != "" {
			return v
		}
	}
	return DefaultBaseRoot()
}

func ensure(dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// InstancesDir holds one directory per game instance, created on demand.
func InstancesDir() (string, error) {
	name := InstancesDirName
	if LegacyMode() != "" {
		name = LegacyVersionsDirName
	}
	return ensure(filepath.Join(BaseRoot(), name))
}

// BackupsDir is <BaseRoot>\Backups; Windows paths ignore case, so it is also
// the legacy backups directory.
func BackupsDir() string { return filepath.Join(BaseRoot(), BackupsDirName) }

func WorldBackupsDir() string { return filepath.Join(BackupsDir(), WorldBackupsDirName) }

func InstanceBackupsDir() string { return filepath.Join(BackupsDir(), InstanceBackupsDirName) }

// CacheDir holds what can be deleted at any time without losing anything:
// <BaseRoot>\Cache on Windows, ~/Library/Caches/LeviLauncher on macOS
// (cacheDir).
func CacheDir() string { return cacheDir() }

// InstallersDir holds downloaded game packages and redistributables.
func InstallersDir() (string, error) {
	if LegacyMode() != "" {
		return ensure(filepath.Join(BaseRoot(), LegacyInstallersDirName))
	}
	return ensure(filepath.Join(CacheDir(), InstallersDirName))
}

// UpdatesDir holds a downloaded launcher update until it is installed.
func UpdatesDir() string {
	if LegacyMode() != "" {
		return filepath.Join(BaseRoot(), LegacyUpdatesDirName)
	}
	return filepath.Join(CacheDir(), UpdatesDirName)
}

// DownloadsDir holds files downloaded for an import, removed once imported.
func DownloadsDir() string { return filepath.Join(CacheDir(), DownloadsDirName) }

// ImportsDir holds files the frontend hands over for an import.
func ImportsDir() string { return filepath.Join(CacheDir(), ImportsDirName) }

func GDKPendingVersionsPath() string {
	if d := LegacyMode(); d != "" {
		return filepath.Join(d, LegacyGDKPendingFileName)
	}
	return filepath.Join(CacheDir(), GDKPendingVersionsFileName)
}

func GamertagsPath() string {
	if d := LegacyMode(); d != "" {
		return filepath.Join(d, LegacyGamertagsFileName)
	}
	return filepath.Join(CacheDir(), GamertagsFileName)
}

// InstanceStateDir is <instance>\.levilauncher.
func InstanceStateDir(instanceDir string) string {
	dir := filepath.Join(instanceDir, InstanceStateDirName)
	// lumen-gdk: instances made before the rename keep their state, moved once to the new name
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		old := filepath.Join(instanceDir, LegacyInstanceStateDirName)
		if st, err := os.Stat(old); err == nil && st.IsDir() {
			_ = os.Rename(old, dir)
		}
	}
	return dir
}

// EnsureDirs creates the fixed directories of the layout.
func EnsureDirs() error {
	for _, dir := range fixedDirs() {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}
