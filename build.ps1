#requires -Version 7.0
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Push-Location -LiteralPath $PSScriptRoot
$previous = @{}
foreach ($name in 'CGO_ENABLED','GOOS','GOARCH') {
    $previous[$name] = [Environment]::GetEnvironmentVariable($name)
}
try {
    $env:CGO_ENABLED = '0'
    $env:GOOS = $null
    $env:GOARCH = $null
    go test ./...
    if ($LASTEXITCODE) { throw 'Tests failed' }
    go vet ./...
    if ($LASTEXITCODE) { throw 'go vet failed' }
    New-Item -ItemType Directory -Force -Path dist | Out-Null
    $sums = foreach ($target in 'windows-amd64','linux-amd64','linux-arm64') {
        $env:GOOS, $env:GOARCH = $target.Split('-')
        $file = "m40-local-$target"
        if ($env:GOOS -eq 'windows') { $file += '.exe' }
        go build -trimpath -buildvcs=false -ldflags='-s -w' -o "dist/$file" .
        if ($LASTEXITCODE) { throw "Build failed for $target" }
        $hash = (Get-FileHash -LiteralPath "dist/$file" -Algorithm SHA256).Hash.ToLowerInvariant()
        "$hash  $file"
    }
    Set-Content -LiteralPath dist/SHA256SUMS -Value $sums -Encoding ascii
    Write-Host 'Ready in dist/'
} finally {
    foreach ($name in $previous.Keys) {
        [Environment]::SetEnvironmentVariable($name,$previous[$name])
    }
    Pop-Location
}