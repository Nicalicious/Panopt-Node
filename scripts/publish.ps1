param([switch]$PushTags)
$ErrorActionPreference = 'Stop'
git push origin main
if ($LASTEXITCODE -ne 0) { throw 'Forgejo push failed; mirror was not updated' }
git push github main
if ($LASTEXITCODE -ne 0) { throw 'GitHub mirror push failed' }
if ($PushTags) {
    git push origin --tags
    if ($LASTEXITCODE -ne 0) { throw 'Forgejo tag push failed' }
    git push github --tags
    if ($LASTEXITCODE -ne 0) { throw 'GitHub tag mirror failed' }
}
