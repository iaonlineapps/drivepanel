#!/usr/bin/env bash
# Compila «DrivePanel para Windows» (DrivePanel-Windows.exe) desde Linux, Mac o Windows con Go 1.26+,
# y lo deja en app/static/descargas/ para que la web de DrivePanel lo ofrezca para descargar.
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p ../app/static/descargas
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui -s -w" \
  -o ../app/static/descargas/DrivePanel-Windows.exe .
ls -l ../app/static/descargas/DrivePanel-Windows.exe
