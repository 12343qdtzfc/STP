@echo off
REM STP 牵引网关 Windows 一键编译脚本
REM 作者: kongbai  版本: 2.0
setlocal
cd /d "%~dp0"

where go >nul 2>nul
if errorlevel 1 (
    echo [错误] 未检测到 Go，请先安装 Go 1.23 或更高版本: https://go.dev/dl/
    pause
    exit /b 1
)

echo [1/3] 生成多尺寸图标 icon.ico ...
if not exist icon.ico (
    where python >nul 2>nul
    if errorlevel 1 (
        echo [提示] 未找到 Python，跳过 EXE 文件资源图标生成（托盘图标已内嵌）。
    ) else (
        python gen_icon.py
    )
)

echo [2/3] 生成 Windows 资源文件 rsrc_windows_amd64.syso ...
del /q rsrc_windows_amd64.syso 2>nul
go run github.com/akavel/rsrc@v0.10.2 -ico icon.ico -o rsrc_windows_amd64.syso -arch amd64
if errorlevel 1 (
    del /q rsrc_windows_amd64.syso 2>nul
    echo [警告] 图标资源生成失败，将继续编译（托盘图标已内嵌，不受影响）。
)

echo [3/3] 编译 STP.exe (Windows amd64 GUI 子系统，无控制台黑框) ...
set CGO_ENABLED=0
go build -a -tags production -trimpath -ldflags="-w -s -H windowsgui" -o STP.exe .
if errorlevel 1 (
    echo [错误] 编译失败，请检查网络能否访问 Go 模块代理 proxy.golang.org。
    pause
    exit /b 1
)

echo 编译成功: %cd%\STP.exe
echo 提示：如需内置现成可执行工具，将 upx.exe、ConfuserEx 等放入同级 builtin_tools\ 目录即可自动识别。
pause
