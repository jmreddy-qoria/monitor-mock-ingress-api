# PowerShell script to configure Windows registry for testing with mock API server
# Run this script as Administrator

param(
    [string]$ApiKey = "test-api-key-12345",
    [string]$OrgID = "test-org-123",
    [string]$SerialId = "TEST-SERIAL-12345",
    [int]$Port = 8080
)

$regPath = "HKLM:\SOFTWARE\Smoothwall\Safeguarding Client"

Write-Host "Configuring registry for mock API server testing..." -ForegroundColor Green

# Check if running as administrator
$isAdmin = ([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
if (-not $isAdmin) {
    Write-Host "ERROR: This script must be run as Administrator!" -ForegroundColor Red
    Write-Host "Right-click PowerShell and select 'Run as Administrator'" -ForegroundColor Yellow
    exit 1
}

# Create registry key if it doesn't exist
if (-not (Test-Path $regPath)) {
    New-Item -Path $regPath -Force | Out-Null
    Write-Host "Created registry key: $regPath" -ForegroundColor Yellow
}

# Set registry values
try {
    Set-ItemProperty -Path $regPath -Name "ApiKey" -Value $ApiKey -Type String -ErrorAction Stop
    Write-Host "  Set ApiKey: $ApiKey" -ForegroundColor Green
    
    Set-ItemProperty -Path $regPath -Name "OrgID" -Value $OrgID -Type String -ErrorAction Stop
    Write-Host "  Set OrgID: $OrgID" -ForegroundColor Green
    
    Set-ItemProperty -Path $regPath -Name "SerialId" -Value $SerialId -Type String -ErrorAction Stop
    Write-Host "  Set SerialId: $SerialId" -ForegroundColor Green
    
    Write-Host "`nRegistry configured successfully!" -ForegroundColor Green
    Write-Host "`nNext steps:" -ForegroundColor Cyan
    Write-Host "1. Modify ConcentratorClient.cpp to use localhost (see CODE_MODIFICATION_EXAMPLE.cpp)" -ForegroundColor White
    Write-Host "2. Rebuild the client" -ForegroundColor White
    Write-Host "3. Start mock server with:" -ForegroundColor White
    Write-Host "   `$env:API_KEY='$ApiKey'; go run main.go" -ForegroundColor Yellow
    Write-Host "   Or: API_KEY=$ApiKey PORT=$Port go run main.go" -ForegroundColor Yellow
}
catch {
    Write-Host "ERROR: Failed to set registry values: $_" -ForegroundColor Red
    exit 1
}
