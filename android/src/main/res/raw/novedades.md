# Novedades de la app de DrivePanel para Android

<!-- La versión más nueva va arriba. Numeración de poco en poco: 1.6.1, 1.6.2, 1.6.3... (la etiqueta en GitHub es android-v1.6.1). -->

## Versión 1.6.12
- **Descargas más rápidas fuera de casa:** los archivos grandes se bajan con varias conexiones a la vez, para aprovechar mejor el 5G, el 4G o la wifi.
- **Si se corta, sigue por donde iba:** ya no hay que empezar un archivo grande desde cero. Reintenta sola y, si cierras la app, continúa al volver a abrirla.

## Versión 1.6.11
- **La copia de fotos es de una sola cuenta:** las fotos y las carpetas sincronizadas se suben solo a la cuenta que activó la copia. Si cambias de usuario en la app (por ejemplo, a admin), ya no se copian también ahí.
- En Copia de fotos → «Cuenta de DrivePanel» ves a qué cuenta se copia y puedes cambiarla a la que tengas abierta.

## Versión 1.6.10
- **Sincronizar carpetas (como MEGA):** elige carpetas de la tablet o del móvil y todo lo que pongas o cambies en ellas se sube solo a DrivePanel. Si borras algo, va a la papelera de DrivePanel. Está en el menú de la web → «Sincronizar carpetas», o con el botón Atrás → «Sincronizar carpetas».
- Cada dispositivo guarda en su propia carpeta (por ejemplo «Tablet / Galaxy Tab / Documentos») y en la web ves qué carpetas se sincronizan desde cada PC, tablet o móvil.

## Versión 1.6.9
- Elige qué carpetas del móvil se suben: en Copia de fotos → «Carpetas del móvil» sale la lista de carpetas (Camera, WhatsApp Images, Screenshots…) con cuántas fotos tiene cada una. Quita la marca a las que no quieras subir. Por ejemplo, si quitas Camera, las fotos se suben cuando las mueves a otra carpeta.

## Versión 1.6.8
- Pantalla nueva de **Copia de fotos**, al estilo de Google Fotos. Arriba ves un círculo con el estado (completada, copiando con su %, en pausa, falta permiso...). Debajo, el resumen: fotos y vídeos del móvil, cuántos faltan y cuánto ocupan, y la última copia. Los ajustes van con interruptores.
- La copia reconoce sola lo que ya está en DrivePanel y sigue justo por donde se quedó, aunque se cortara a medias. No vuelve a subir nada ni sobrescribe ninguna foto.
- Las fotos que mueves de carpeta en el móvil también se suben (a la carpeta de su nuevo álbum).
- Si un archivo no se puede leer (por ejemplo uno borrado que Android aún tiene en la lista), la copia se lo salta y sigue con los demás. Antes se quedaba atascada en él.
- «Qué fotos se copian»: todas las del móvil o solo las nuevas desde hoy. Se puede cambiar cuando quieras.

## Versión 1.6.7
- La copia automática de fotos ya no se para en copias largas (muchos gigas): ahora sube como «subida en curso», con su aviso fijo, igual que Google Fotos. Sigue con la pantalla apagada y por la noche, y si se corta la conexión reintenta sola.
- Nuevo botón «Que no se pare con la pantalla apagada»: quita el ahorro de batería a DrivePanel para que Android no la frene.
- Mientras copia y tienes la app delante, la pantalla no se apaga.
- La pantalla de la copia dice cuántas fotos y vídeos ve en el móvil y cuántos faltan por copiar. También avisa si falta el permiso de los vídeos.
- Antes de subir, pregunta a DrivePanel qué tiene ya y lo salta al momento, sin volver a mandarlo.

## Versión 1.6.6
- Arreglada la copia automática de fotos cuando entras por tu dominio con https (por ejemplo detrás de Pangolin). Si la dirección guardada era http:// y el servidor la lleva a https://, la app ahora guarda la https y las fotos se vuelven a subir solas. No tienes que hacer nada: abre la app una vez y listo.
- Copia de fotos más clara: si la app no tiene permiso para ver tus fotos (o solo para algunas), ahora te lo dice en vez de poner «Todo copiado», y «Copiar ahora» te pide el permiso. Si pusiste «Solo las nuevas», el estado dice desde qué día copia, y hay un botón «Copiar también las que ya tenía». El estado se actualiza en directo al pulsar «Copiar ahora».
- Al escribir un dominio sin http:// ni https:// (por ejemplo drive.midominio.com), la app usa https. Con una IP de casa (192.168.1.50:8090) sigue usando http.

## Versión 1.6.5
- Descargar una carpeta tal cual, sin .zip: toca Descargar en una carpeta y elige «Tal cual, con sus subcarpetas». La app baja los archivos uno a uno a Descargas/<carpeta>, con sus subcarpetas, y en el panel de descargas ves cuántos lleva, el porcentaje y el tiempo que queda. Si un archivo ya está con el mismo tamaño, se salta. Necesita el servidor 1.0.11 o más nuevo.

## Versión 1.6.4
- Las pantallas propias de la app (ajustes, descargas, copia de fotos, avisos) también están en inglés. Usan el mismo idioma que elegiste en la web de DrivePanel; si no has elegido ninguno, el del móvil.
- Aviso de disco lleno: si el disco de tu servidor DrivePanel se está llenando, te llega una notificación al móvil aunque la app esté cerrada. Avisa una sola vez al llegar a «casi lleno» y otra al llegar a «lleno» (los porcentajes se eligen en la web, en Ajustes). Necesita el servidor 1.0.8 o más nuevo.

## Versión 1.6.3
- Copia automática de fotos, como Google Fotos: la app sube sola las fotos y vídeos nuevos del móvil a una carpeta de DrivePanel, con una subcarpeta por álbum. Se puede elegir solo con wifi, solo las de la cámara y la carpeta. Actívala pulsando Atrás → «Copia automática de fotos».
- Mientras copia ves el progreso en directo, como en las subidas: cuántas lleva, porcentaje, gráfica de velocidad y tiempo que queda. Puedes pausarla, reanudarla o cancelarla desde la app o desde el aviso.
- Los vídeos se pueden poner a pantalla completa (se gira el móvil solo).

## Versión 1.6.2
- El panel de descargas tiene ahora un resumen como el de Windows 11: porcentaje completado, archivo que se está bajando, gráfica de velocidad en directo, tiempo que queda y cuántos elementos faltan.
- Si abres DrivePanel en el navegador del móvil (por ejemplo desde un enlace de Telegram), al tocar Descargar puedes elegir «Abrir en la app DrivePanel» y se descarga en la app, con su panel de descargas.

## Versión 1.6.1
- DrivePanel sale en el menú «Compartir» de Android: comparte fotos o archivos desde la galería, WhatsApp o cualquier app, elige la carpeta y se suben con el panel de subidas.
- Al abrir la app entras directamente en el Panel de actividad. Si prefieres Mi unidad, pulsa Atrás y elige «Pantalla al abrir».
- La pantalla de inicio avisa de que primero hace falta tener tu propio servidor DrivePanel instalado, con un enlace a cómo instalarlo.

## Versión 1.6
- Panel de descargas, como el de subidas: aparece abajo en cuanto tocas Descargar y muestra cada archivo con su barra, lo que lleva, la velocidad y el tiempo que queda.
- Desde el panel puedes cancelar una descarga, reintentarla si falla o abrir el archivo cuando termina.
- Las descargas siguen aunque cierres la app; al volver, el panel te enseña cómo van.

## Versión 1.5
- La versión de la app se ve abajo del menú lateral y en tu menú de usuario, aunque el servidor todavía no esté actualizado.

## Versión 1.4
- La versión se ve siempre: abajo del menú lateral y en tu menú de usuario aparecen la versión del servidor y la de la app.

## Versión 1.3
- Ya se pueden subir carpetas enteras desde el móvil, con todas sus subcarpetas. En DrivePanel elige «Subir carpeta», busca la carpeta y toca «Usar esta carpeta».

## Versión 1.2
- Ahora puedes ver qué versión tienes y sus novedades: pulsa Atrás en la pantalla principal y elige «Novedades», o mantén pulsado el icono de la app.
- La app avisa cuando hay una versión nueva en GitHub y te deja descargarla.

## Versión 1.1
- El ejemplo de dirección ahora usa el puerto 8090.
- Aviso claro de que la IP de casa solo funciona con la wifi de casa; fuera de casa hay que poner la dirección pública.

## Versión 1.0
- Primera versión: abre tu DrivePanel, sube archivos y fotos, y descarga a la carpeta Descargas.
- Pide la dirección del servidor la primera vez y permite cambiarla.
