#!/usr/bin/env bash
# Compila «DrivePanel para Windows» y su instalador desde Linux (o Mac) con Go 1.26+ y NSIS (makensis).
# En Ubuntu/Debian: sudo apt install nsis
# Deja el instalador en app/static/descargas/ para que la web de DrivePanel lo ofrezca para descargar.
# Sin PowerShell, sin empaquetadores raros y con un instalador normal: así los antivirus no lo confunden.
set -euo pipefail
cd "$(dirname "$0")"
VERSION=$(grep -o 'const Version = "[^"]*"' main.go | cut -d'"' -f2)
mkdir -p build ../app/static/descargas
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui" -o build/DrivePanelWindows.exe .
makensis -V2 -DVERSION="$VERSION" instalador.nsi
cp build/DrivePanel-Windows-Instalador.exe ../app/static/descargas/
rm -f ../app/static/descargas/DrivePanel-Windows.exe
ls -l ../app/static/descargas/
