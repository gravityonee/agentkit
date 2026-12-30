param([string]$Output = "dist")
$ErrorActionPreference = "Stop"
New-Item -ItemType Directory -Force -Path $Output | Out-Null
$targets = @(
  @{ OS = "windows"; Arch = "amd64"; Ext = ".exe" },
  @{ OS = "windows"; Arch = "arm64"; Ext = ".exe" },
  @{ OS = "linux"; Arch = "amd64"; Ext = "" },
  @{ OS = "linux"; Arch = "arm64"; Ext = "" },
  @{ OS = "darwin"; Arch = "amd64"; Ext = "" },
  @{ OS = "darwin"; Arch = "arm64"; Ext = "" }
)
foreach ($target in $targets) {
  $name = "agentkit-$($target.OS)-$($target.Arch)$($target.Ext)"
  Write-Host "Building $name"
  $env:GOOS = $target.OS
  $env:GOARCH = $target.Arch
  $env:CGO_ENABLED = "0"
  go build -trimpath -ldflags="-s -w" -o (Join-Path $Output $name) .
  if ($LASTEXITCODE -ne 0) { throw "Build failed: $name" }
}
Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue
