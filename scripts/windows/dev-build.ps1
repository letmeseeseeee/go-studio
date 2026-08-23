# go-studio Windows Dev Build Script
# Usage: .\dev-build.ps1

Write-Host "===================================" -ForegroundColor Cyan
Write-Host " go-studio Dev Build (with debug)" -ForegroundColor Cyan
Write-Host "===================================" -ForegroundColor Cyan
Write-Host ""

# Get project root
$ProjectRoot = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
Set-Location $ProjectRoot

Write-Host "[INFO] Project root: $PWD" -ForegroundColor Gray

# Check for uncommitted changes
$Status = git status --porcelain
if ($Status) {
    Write-Host "[WARN] You have uncommitted changes:" -ForegroundColor Yellow
    Write-Host $Status -ForegroundColor Gray
    Write-Host ""
}

# Build with debug symbols and no optimization
Write-Host "[INFO] Building for development..." -ForegroundColor Yellow
go build -gcflags="all=-N -l" -o gostudio-dev.exe ./cmd/gostudio

if ($LASTEXITCODE -eq 0) {
    $Size = (Get-Item "gostudio-dev.exe").Length / 1MB
    Write-Host "[OK] Dev build complete: gostudio-dev.exe ($([math]::Round($Size, 1)) MB)" -ForegroundColor Green
    Write-Host ""
    Write-Host "Run with: .\gostudio-dev.exe" -ForegroundColor Cyan
    Write-Host "For debugging, use: dlv debug ./cmd/gostudio" -ForegroundColor Gray
} else {
    Write-Host "[ERROR] Build failed" -ForegroundColor Red
    exit 1
}