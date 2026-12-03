# Build the port and run the Lua smoke-test suite.
# Usage: pwsh -File run_tests.ps1 [-Verbose]
param([switch]$Verbose)

$ErrorActionPreference = 'Stop'
$go = 'C:\Users\admin\gotool\go\bin\go.exe'
Set-Location $PSScriptRoot

Write-Host '=== gofmt ===' -ForegroundColor Cyan
$unformatted = & $go fmt ./kurumi 2>&1
if ($unformatted) { Write-Host $unformatted -ForegroundColor Yellow }

Write-Host '=== go vet ===' -ForegroundColor Cyan
& $go vet ./kurumi 2>&1 | ForEach-Object { Write-Host $_ -ForegroundColor Yellow }

Write-Host '=== build ===' -ForegroundColor Cyan
& $go build -o bin\lua.exe .\cmd\lua
if ($LASTEXITCODE -ne 0) { Write-Host 'BUILD FAILED' -ForegroundColor Red; exit 1 }
& $go build -o bin\luac.exe .\cmd\luac
if ($LASTEXITCODE -ne 0) { Write-Host 'LUAC BUILD FAILED' -ForegroundColor Red; exit 1 }

Write-Host '=== tests ===' -ForegroundColor Cyan
$pass = 0; $fail = 0; $failed = @()
foreach ($t in Get-ChildItem testdata\*.lua | Sort-Object Name) {
    $expected = "$($t.FullName -replace '\.lua$', '.expected')"
    $out = & .\bin\lua.exe $t.FullName 2>&1 | Out-String
    $code = $LASTEXITCODE
    $out = $out -replace "`r`n", "`n"
    if ($code -ne 0) {
        Write-Host ("FAIL (exit {0}) {1}" -f $code, $t.Name) -ForegroundColor Red
        Write-Host $out -ForegroundColor DarkGray
        $fail++; $failed += $t.Name; continue
    }
    if (-not (Test-Path $expected)) {
        Set-Content -Path $expected -Value $out -NoNewline
        Write-Host ("GOLD  {0} (recorded)" -f $t.Name) -ForegroundColor Yellow
        $pass++
        continue
    }
    $want = (Get-Content $expected -Raw) -replace "`r`n", "`n"
    if ($want -ceq $out) {
        Write-Host ("PASS  {0}" -f $t.Name) -ForegroundColor Green
        $pass++
    } else {
        Write-Host ("FAIL  {0}" -f $t.Name) -ForegroundColor Red
        $fail++; $failed += $t.Name
        if ($Verbose) {
            $d = Compare-Object ($want -split "`n") ($out -split "`n") -SyncWindow 3
            $d | Format-Table -AutoSize | Out-String | Write-Host -ForegroundColor DarkGray
        }
    }
}
Write-Host ("`n{0} passed, {1} failed" -f $pass, $fail) -ForegroundColor $(if ($fail) { 'Red' } else { 'Green' })
if ($failed) { Write-Host ("failed: " + ($failed -join ', ')) -ForegroundColor Red; exit 1 }
