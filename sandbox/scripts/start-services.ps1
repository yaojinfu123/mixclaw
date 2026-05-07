#!/usr/bin/env pwsh

Write-Host "=====================================" -ForegroundColor Cyan
Write-Host "  MixClaw Sandbox 服务启动脚本" -ForegroundColor Cyan
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host ""

$ErrorActionPreference = "Stop"

$ProjectRoot = Split-Path -Parent $PSScriptRoot
$ConfigPath = Join-Path $ProjectRoot "config.yaml"

if (-not (Test-Path $ConfigPath)) {
    Write-Host "错误: 配置文件不存在: $ConfigPath" -ForegroundColor Red
    exit 1
}

Write-Host "[1/3] 启动 Sandbox 核心服务 (gRPC: 50051)..." -ForegroundColor Yellow
Start-Process -FilePath "go" -ArgumentList "run", "./cmd/sandbox", $ConfigPath -WorkingDirectory $ProjectRoot -NoNewWindow

Start-Sleep -Seconds 2

Write-Host "[2/3] 启动 Agent 服务 (HTTP: 8081)..." -ForegroundColor Yellow
Start-Process -FilePath "go" -ArgumentList "run", "./cmd/agent", $ConfigPath -WorkingDirectory $ProjectRoot -NoNewWindow

Start-Sleep -Seconds 2

Write-Host "[3/3] 启动 UI 服务 (HTTP: 3000)..." -ForegroundColor Yellow
Start-Process -FilePath "go" -ArgumentList "run", "./cmd/ui", "3000" -WorkingDirectory $ProjectRoot -NoNewWindow

Start-Sleep -Seconds 3

Write-Host ""
Write-Host "=====================================" -ForegroundColor Green
Write-Host "  所有服务启动成功！" -ForegroundColor Green
Write-Host "=====================================" -ForegroundColor Green
Write-Host ""
Write-Host "服务地址:" -ForegroundColor Cyan
Write-Host "  - UI 界面:  http://localhost:3000" -ForegroundColor White
Write-Host "  - Agent API: http://localhost:8081" -ForegroundColor White
Write-Host "  - Sandbox gRPC: localhost:50051" -ForegroundColor White
Write-Host ""
Write-Host "按 Ctrl+C 停止所有服务..." -ForegroundColor Yellow
Write-Host ""

$null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown")
