#!/usr/bin/env bash
# Compila «DrivePanel para Windows» y su instalador desde Linux (o Mac) con Go 1.26+ y NSIS (makensis).
# En Ubuntu/Debian: sudo apt install nsis binutils-mingw-w64-x86-64
# Deja el instalador en app/static/descargas/ para que la web de DrivePanel lo ofrezca para descargar.
# Sin PowerShell, sin empaquetadores raros y con un instalador normal: así los antivirus no lo confunden.
set -euo pipefail
cd "$(dirname "$0")"
VERSION=$(grep -o 'const Version = "[^"]*"' main.go | cut -d'"' -f2)
mkdir -p build ../app/static/descargas
# Datos del programa (versión, empresa, descripción, icono y manifiesto) dentro del .exe:
# un programa «con nombre y apellidos» da muchos menos falsos avisos en los antivirus.
V4=$(echo "$VERSION" | tr '.' ',' ),0
cat > build/app.rc <<RC
1 ICON "icon.ico"
1 24 "app.manifest"
1 VERSIONINFO
FILEVERSION $V4
PRODUCTVERSION $V4
FILEOS 0x40004
FILETYPE 0x1
BEGIN
  BLOCK "StringFileInfo"
  BEGIN
    BLOCK "0C0A04B0"
    BEGIN
      VALUE "CompanyName", "IA Online Apps"
      VALUE "FileDescription", "DrivePanel para Windows: sincroniza carpetas con tu DrivePanel"
      VALUE "FileVersion", "$VERSION"
      VALUE "InternalName", "DrivePanelWindows"
      VALUE "LegalCopyright", "(c) 2026 IA Online Apps"
      VALUE "OriginalFilename", "DrivePanelWindows.exe"
      VALUE "ProductName", "DrivePanel"
      VALUE "ProductVersion", "$VERSION"
    END
  END
  BLOCK "VarFileInfo"
  BEGIN
    VALUE "Translation", 0x0C0A, 1200
  END
END
RC
x86_64-w64-mingw32-windres --preprocessor=cpp --preprocessor-arg=-xc-header -O coff -i build/app.rc -o rsrc_windows_amd64.syso
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui" -o build/DrivePanelWindows.exe .
makensis -V2 -DVERSION="$VERSION" instalador.nsi
cp build/DrivePanel-Windows-Instalador.exe ../app/static/descargas/
rm -f ../app/static/descargas/DrivePanel-Windows.exe
ls -l ../app/static/descargas/
