# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (c) 2026 Arina, for original material owned by Arina.
# Made by Arina with love <3
# Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

param(
    [ValidateRange(1024, 65535)] [int] $WebPort = 5174,
    [ValidateRange(1024, 65535)] [int] $ApiPort = 8082,
    [ValidateRange(1024, 65535)] [int] $DatabasePort = 55433
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$backend = Join-Path $root 'backend'
$frontend = Join-Path $root 'web'
$env:QQG_LOCAL_DB_PORT = "$DatabasePort"
$env:QQG_DATABASE_URL = "postgresql://qqg:qqg-local@127.0.0.1:${DatabasePort}/queerqueergo?sslmode=disable"
$env:QQG_WEB_ORIGIN = "http://localhost:$WebPort"
$env:QQG_API_URL = "http://127.0.0.1:$ApiPort"
$env:QQG_ADDR = "127.0.0.1:$ApiPort"
$env:QQG_AUTH_BRIDGE_KEY = [guid]::NewGuid().ToString('N') + [guid]::NewGuid().ToString('N')
$env:QQG_OIDC_ISSUER = 'http://127.0.0.1:5199'
$env:QQG_OIDC_CLIENT_ID = 'qqg-local-review'
$env:QQG_REVIEW_EDITOR_SIGN_IN = '1'
$env:QQG_OIDC_CLIENT_SECRET = [guid]::NewGuid().ToString('N') + [guid]::NewGuid().ToString('N')
Remove-Item Env:QQG_PUBLIC_DEPLOYMENT, Env:QQG_OIDC_EDITOR_ACR, Env:QQG_SMTP_ADDRESS,
    Env:QQG_DEMO_AUTHOR_TOKEN, Env:QQG_DEMO_EDITOR_TOKEN, Env:QQG_REVIEW_WITHOUT_MFA -ErrorAction SilentlyContinue

foreach ($port in @($WebPort, $ApiPort, 5199)) {
    if (Get-NetTCPConnection -State Listen -LocalPort $port -ErrorAction SilentlyContinue) {
        throw "Port $port is in use. Close the previous review window or select free web and API ports."
    }
}

Push-Location $root
try {
    docker compose -p qqg-review up -d --wait postgres
    if ($LASTEXITCODE -ne 0) { throw 'Review database failed to start.' }
} finally {
    Pop-Location
}

Push-Location $backend
try {
    go run ./cmd/setup -demo
    if ($LASTEXITCODE -ne 0) { throw 'Review data setup failed.' }
    go run ./cmd/access -subject local-review-editor -role founder
    if ($LASTEXITCODE -ne 0) { throw 'Review editor setup failed.' }
} finally {
    Pop-Location
}

Start-Process powershell.exe -WorkingDirectory $root -ArgumentList '-NoProfile', '-NoExit', '-Command', 'node scripts/review-editor.mjs'
$ready = $false
for ($i = 0; $i -lt 24; $i++) {
    try {
        $issuer = Invoke-RestMethod "$env:QQG_OIDC_ISSUER/.well-known/openid-configuration" -TimeoutSec 1
        if ($issuer.issuer -eq $env:QQG_OIDC_ISSUER) {
            $ready = $true
            break
        }
    } catch {
        Start-Sleep -Milliseconds 250
    }
}
if (-not $ready) { throw 'The local review identity provider did not start.' }

Start-Process powershell.exe -WorkingDirectory $backend -ArgumentList '-NoProfile', '-NoExit', '-Command', 'go run ./cmd/api'
$webCommand = "npm ci; if" + ' ($LASTEXITCODE -eq 0) { npm run dev -- --host 127.0.0.1 --port ' + $WebPort + ' --strictPort }'
Start-Process powershell.exe -WorkingDirectory $frontend -ArgumentList '-NoProfile', '-NoExit', '-Command', $webCommand
Write-Host "After the API and frontend windows are ready:"
Write-Host "Site:   $env:QQG_WEB_ORIGIN"
Write-Host "Editor: ${env:QQG_WEB_ORIGIN}/staff/sign-in"
