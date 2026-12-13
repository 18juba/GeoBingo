$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    $unformatted = @(gofmt -l .)
    if ($LASTEXITCODE -ne 0 -or $unformatted.Count -gt 0) {
        throw "Execute gofmt -w . antes de continuar: $($unformatted -join ', ')"
    }
    go vet ./...
    if ($LASTEXITCODE -ne 0) { throw 'go vet falhou' }
    go test -count=1 ./...
    if ($LASTEXITCODE -ne 0) { throw 'go test falhou' }
} finally {
    Pop-Location
}
