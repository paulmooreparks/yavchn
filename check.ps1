#!/usr/bin/env pwsh
# Check that nothing private is in this public repository before a push:
# the removal register's identifiers, requesters' details and the hosting
# values. DESIGN.md, "Forbidden terms", says what each step is for.
#
#   ./check.ps1                      scans origin/main..HEAD
#   ./check.ps1 <range> [<range>...] scans the ranges given (the pre-push hook does this)
#
# The private list is rebuilt on every run, so it is never stale.
param(
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$Range
)
$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath $PSScriptRoot

if (-not $env:YAVCHN_FORBIDDEN_TERMS) {
    [Console]::Error.WriteLine('check: YAVCHN_FORBIDDEN_TERMS is not set, so nothing was checked. Set it to the private list''s path, such as ~/.yavchn/forbidden-terms.txt.')
    exit 2
}
if (-not $Range) { $Range = @('origin/main..HEAD') }

Write-Host '== Building the private list'
go run ./tools/termlist
if ($LASTEXITCODE -ne 0) { exit 2 }

Write-Host '== Tracked files'
$guard = 'TestNoForbiddenTermsInTrackedFiles'
$output = go test -count=1 -v -run "^$guard`$" ./src 2>&1 | ForEach-Object { "$_" }
$testExit = $LASTEXITCODE
$output | Where-Object { $_ -match '^\s*(--- |ok\s|FAIL)|term \d+ of the list' } | ForEach-Object { Write-Host $_ }
if ($testExit -ne 0) {
    [Console]::Error.WriteLine('check: the tracked files hold a forbidden term, or the guard could not run.')
    exit 1
}
# go test prints "ok" for a skipped test, so a pass counts only when the
# guard's own PASS line is there and no SKIP line is.
if (($output -match '--- SKIP') -or -not ($output -match "--- PASS: $guard")) {
    [Console]::Error.WriteLine('check: the guard did not run, so nothing was checked.')
    exit 2
}

Write-Host "== Commits in $($Range -join ', ')"
go run ./tools/termscan @Range
if ($LASTEXITCODE -ne 0) {
    [Console]::Error.WriteLine('check: a commit that is not yet public holds a forbidden term, or the scan could not run. Rewrite the commit before pushing.')
    exit 1
}
Write-Host 'check: clean'
