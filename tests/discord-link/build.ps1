param(
    [string]$Output = (Join-Path $env:TEMP 'LmnDiscordWin/build/fake-link-gdk.exe')
)
$ErrorActionPreference = 'Stop'
if ($env:OS -ne 'Windows_NT') { throw 'Windows is required' }
$root = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '../..'))
$Output = [IO.Path]::GetFullPath($Output)
New-Item -ItemType Directory -Force (Split-Path $Output) | Out-Null
$scratch = Join-Path ([IO.Path]::GetTempPath()) ('lumen-discord-overlay-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory $scratch | Out-Null
$placeholder = Join-Path $root 'internal/leviloader/LeviLauncher.dll'
$createdPlaceholder = $false
Push-Location $root
try {
    # The upstream embed expects this ignored, empty file for the Lumen build.
    if (!(Test-Path -LiteralPath $placeholder)) {
        [IO.File]::WriteAllBytes($placeholder, [byte[]]::new(0))
        $createdPlaceholder = $true
    }
    $resolve = [IO.File]::ReadAllText((Join-Path $root 'internal/cli/resolve.go'))
    $restore = 'return nativeinstall.RestoreSharedAccount(ctx, apppath.AccountsDir())'
    if (!$resolve.Contains($restore)) { throw 'Account restore source changed' }
    $resolve = $resolve.Replace($restore, 'return nil')
    $resolve = $resolve.Replace('"github.com/liteldev/LeviLauncher/internal/nativeinstall"', '')
    $resolveFile = Join-Path $scratch 'resolve.go'
    [IO.File]::WriteAllText($resolveFile, $resolve)
    $overlayFile = Join-Path $scratch 'overlay.json'
    $replace = @{}
    $replace[(Join-Path $root 'internal/cli/resolve.go')] = $resolveFile
    $replace[(Join-Path $root 'internal/xbox/discord_fixture.go')] = Join-Path $PSScriptRoot 'xbox-fixture.go.txt'
    $replace[(Join-Path $root 'internal/cli/discord_fixture_windows_test.go')] = Join-Path $PSScriptRoot 'cli-fixture_test.go.txt'
    [IO.File]::WriteAllText($overlayFile, (@{ Replace = $replace } | ConvertTo-Json -Depth 4))
    & go test -c -overlay $overlayFile -o $Output ./internal/cli
    if ($LASTEXITCODE -ne 0) { throw 'Test binary build failed' }
} finally {
    Pop-Location
    if ($createdPlaceholder -and (Test-Path -LiteralPath $placeholder) -and (Get-Item -LiteralPath $placeholder).Length -eq 0) {
        Remove-Item -LiteralPath $placeholder
    }
    foreach ($name in @('resolve.go', 'overlay.json')) {
        $file = Join-Path $scratch $name
        if (Test-Path -LiteralPath $file) { Remove-Item -LiteralPath $file }
    }
    Remove-Item -LiteralPath $scratch
}
