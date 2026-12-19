param([string]$Version = 'dev', [string[]]$Targets = @('windows/amd64','linux/amd64','linux/arm64'))
$ErrorActionPreference='Stop'
if ($Version -notmatch '^[a-zA-Z0-9._-]+$') { throw 'Invalid version' }
Set-Location (Split-Path $PSScriptRoot -Parent)
function Assert-Exit { if ($LASTEXITCODE -ne 0) { throw "Failed: $LASTEXITCODE" } }
$commit = git rev-parse --short HEAD
Assert-Exit
$built = [DateTime]::UtcNow.ToString('yyyy-MM-ddTHH:mm:ssZ')
foreach ($app in @('web','web-admin')) {
  npm.cmd ci --prefix $app
  Assert-Exit
  npm.cmd run build --prefix $app
  Assert-Exit
  if (!(Test-Path "$app/dist/index.html")) { throw "Missing $app/dist" }
}
$env:CGO_ENABLED='0'
foreach ($target in $Targets) {
  if ($target -notin @('windows/amd64','linux/amd64','linux/arm64')) { throw 'Unknown target' }
  $env:GOOS,$env:GOARCH = $target.Split('/')
  $out = "release/$Version/" + $target.Replace('/','-')
  if (Test-Path $out) { throw "Choose a new release directory: $out" }
  New-Item -ItemType Directory -Path "$out/configs" -Force | Out-Null
  $name = if ($env:GOOS -eq 'windows') {'examgo.exe'} else {'examgo'}
  go build -trimpath -tags nomsgpack -ldflags "-X examgo/internal/app.Version=$Version -X examgo/internal/app.Commit=$commit -X examgo/internal/app.Built=$built" -o "$out/$name" ./cmd/server
  Assert-Exit
  foreach ($f in @('application.yaml','application-dev.yaml','application-pro.yaml')) {
    git show "HEAD:configs/$f" | Set-Content -Encoding UTF8 "$out/configs/$f"
    Assert-Exit
  }
  Copy-Item README.md,migrations $out -Recurse
  if ($env:GOOS -eq 'linux') { Copy-Item scripts/examgo.sh,scripts/install-linux.sh $out }
  Push-Location $out
  try {
    "$Version $commit $built" | Set-Content -Encoding ascii VERSION
    $base = (Get-Location).Path
    $lines = Get-ChildItem -Recurse -File | ForEach-Object {
      (Get-FileHash $_.FullName -Algorithm SHA256).Hash + '  ' + $_.FullName.Substring($base.Length+1).Replace('\','/')
    }
    ($lines -join "`n") | Set-Content -NoNewline -Encoding ascii SHA256SUMS
  } finally { Pop-Location }
  Compress-Archive -Path "$out/*" -DestinationPath "$out.zip"
}
