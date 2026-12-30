param(
  [string]$Output = "dist",
  [string]$Version = "0.0.1"
)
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
$checksums = @()
try {
  foreach ($target in $targets) {
    $name = "agentkit-$($target.OS)-$($target.Arch)$($target.Ext)"
    $outPath = Join-Path $Output $name
    Write-Host "Building $name (version $Version)"
    $env:GOOS = $target.OS
    $env:GOARCH = $target.Arch
    $env:CGO_ENABLED = "0"
    go build -trimpath -ldflags="-s -w -X main.version=$Version" -o $outPath .
    if ($LASTEXITCODE -ne 0) { throw "Build failed: $name" }
    $hash = (Get-FileHash -Path $outPath -Algorithm SHA256).Hash.ToLowerInvariant()
    $checksums += "$hash  $name"
  }
  $checksumPath = Join-Path $Output "checksums.txt"
  $checksums | Set-Content -Path $checksumPath -Encoding ascii
  Write-Host "Wrote $checksumPath"
} finally {
  Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue
}
