# Rewrite HEAD to drop "Co-authored-by: Cursor <cursoragent@cursor.com>" trailers.
# Usage: powershell -File storage/framework/strip-cursor-coauthor.ps1

$ErrorActionPreference = 'Stop'

# git may return String[] for multi-line %B — force a single string.
$raw = @(git log -1 --format='%B') -join "`n"
$text = ($raw -replace "`r`n", "`n" -replace "`r", "`n")
# Match Cursor / Grok Build agent trailers that share cursoragent@cursor.com.
$agentEmail = 'cursoragent@cursor.com'
$hasAgentTrailer = ($text -match '(?im)^Co-authored-by:.*cursoragent@cursor\.com') -or
    ($text.IndexOf($agentEmail, [StringComparison]::OrdinalIgnoreCase) -ge 0)

if (-not $hasAgentTrailer) {
    Write-Output 'No Cursor/agent Co-authored-by trailer on HEAD; nothing to do.'
    exit 0
}

$cleanLines = foreach ($line in ($text -split "`n")) {
    $trimmed = $line.Trim()
    if ($trimmed -match '(?i)^Co-authored-by:.*(Cursor|Grok Build).*cursoragent@cursor\.com') {
        continue
    }
    if ($trimmed -match '(?i)^Co-authored-by:.*cursoragent@cursor\.com') {
        continue
    }
    $line
}

$clean = ($cleanLines -join "`n").TrimEnd() + "`n"

$msgFile = Join-Path $env:TEMP ('tv-rakyat-commit-msg-{0}.txt' -f [guid]::NewGuid().ToString('N'))
[System.IO.File]::WriteAllText($msgFile, $clean)

$tree = (git rev-parse 'HEAD^{tree}').Trim()
$parent = (git rev-parse 'HEAD^').Trim()
$env:GIT_AUTHOR_NAME = (git log -1 --format='%an').Trim()
$env:GIT_AUTHOR_EMAIL = (git log -1 --format='%ae').Trim()
$env:GIT_AUTHOR_DATE = (git log -1 --format='%aI').Trim()
$env:GIT_COMMITTER_NAME = (git log -1 --format='%cn').Trim()
$env:GIT_COMMITTER_EMAIL = (git log -1 --format='%ce').Trim()

$new = (git -c alias.commit-tree= commit-tree $tree -p $parent -F $msgFile).Trim()
if ($new -notmatch '^[0-9a-f]{40}$') {
    Write-Error "commit-tree failed: $new"
    exit 1
}

git reset --soft $new
Remove-Item -Force $msgFile -ErrorAction SilentlyContinue

Write-Output "Rewrote HEAD to $new (Cursor Co-authored-by removed)."
git cat-file -p HEAD
