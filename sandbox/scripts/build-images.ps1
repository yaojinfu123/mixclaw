# 构建所有镜像
$ErrorActionPreference = "Stop"

$images = @(
    @{ Name = "mixclaw/sandbox-all-in-one"; Tag = "latest"; Dockerfile = "Dockerfile.all-in-one" },
    @{ Name = "mixclaw/sandbox-rust"; Tag = "latest"; Dockerfile = "Dockerfile.rust" },
    @{ Name = "mixclaw/sandbox-php"; Tag = "latest"; Dockerfile = "Dockerfile.php" },
    @{ Name = "mixclaw/sandbox-cpp"; Tag = "latest"; Dockerfile = "Dockerfile.cpp" }
)

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$dockerDir = Join-Path $scriptDir "docker"

Write-Host "========== MixClaw Sandbox 镜像构建 ==========" -ForegroundColor Cyan
Write-Host ""

foreach ($image in $images) {
    $dockerfilePath = Join-Path $dockerDir $image.Dockerfile
    $fullImageName = "$($image.Name):$($image.Tag)"
    
    Write-Host "构建镜像: $fullImageName" -ForegroundColor Yellow
    Write-Host "Dockerfile: $dockerfilePath" -ForegroundColor Gray
    
    if (Test-Path $dockerfilePath) {
        Push-Location $dockerDir
        try {
            docker build -f $image.Dockerfile -t $fullImageName .
            if ($LASTEXITCODE -eq 0) {
                Write-Host "✓ 构建成功: $fullImageName" -ForegroundColor Green
            } else {
                Write-Host "✗ 构建失败: $fullImageName" -ForegroundColor Red
            }
        } finally {
            Pop-Location
        }
    } else {
        Write-Host "✗ Dockerfile 不存在: $dockerfilePath" -ForegroundColor Red
    }
    Write-Host ""
}

Write-Host "========== 构建完成 ==========" -ForegroundColor Cyan
Write-Host ""
Write-Host "查看镜像列表:" -ForegroundColor Yellow
docker images | Select-String "mixclaw/sandbox"
