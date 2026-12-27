#!/usr/bin/env bash
# STP 牵引网关 Linux 交叉编译脚本（产出 Windows EXE 与 Linux 测试版）
# 作者: kongbai  版本: 2.0
set -e
cd "$(dirname "$0")"

echo "[1/3] 生成多尺寸图标..."
python3 gen_icon.py

echo "[2/3] 生成 Windows 资源 rsrc.syso..."
go run github.com/akavel/rsrc@v0.10.2 -ico icon.ico -o rsrc.syso -arch amd64

echo "[3/3] 交叉编译 Windows GUI 版 STP.exe..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -a -tags production -trimpath -ldflags="-w -s -H windowsgui" -o STP.exe .
echo "完成: $(pwd)/STP.exe"

echo "可选：编译 Linux 版用于自测（不嵌入 Windows syso）..."
rm -f rsrc.syso
CGO_ENABLED=0 go build -trimpath -o stp-linux .
echo "完成: $(pwd)/stp-linux"
