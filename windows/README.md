# DrivePanel para Windows

Programa pequeño para Windows 10 y 11 que **sincroniza carpetas del PC con DrivePanel**, como MEGA
o Google Drive: todo lo que pongas o cambies en esas carpetas se sube solo a «Mi unidad».

- Un solo sentido: del PC a DrivePanel. Lo que hagas en la web no toca tu PC.
- Si borras algo en el PC, va a la **papelera** de DrivePanel (se puede desactivar por carpeta).
  Si borras muchos archivos de golpe, pregunta antes.
- Icono junto al reloj, arranca con Windows, en español e inglés.
- La contraseña se guarda cifrada con tu cuenta de Windows.
- Usa el WebDAV de DrivePanel (`/dav/`), así que no hace falta nada más en el servidor.

## Cómo se usa
1. En DrivePanel: menú → **Sincronizar carpetas del PC** → **Descargar para Windows**.
2. Abre `DrivePanel-Windows-Instalador.exe` y pulsa «Instalar». Se instala en
   `%LOCALAPPDATA%\Programs\DrivePanel` (sin permisos de administrador) y crea los accesos directos.
   Si Windows avisa, pulsa «Más información» → «Ejecutar de todas formas».
3. Pulsa **Vincular este PC** en la web, escribe tu contraseña y elige la carpeta.

Para actualizarlo, descarga el instalador nuevo y ábrelo: sustituye a la versión anterior sin perder los ajustes.
Para quitarlo: en sus ajustes → «Desinstalar», o en Configuración de Windows → Aplicaciones.

## Compilar
Con Go 1.26 o más nuevo y NSIS (`sudo apt install nsis`): `./build.sh`. Deja el instalador en `app/static/descargas/`.
