# Novedades de DrivePanel (web y servidor)

<!-- La versión más nueva va arriba. El número está en app/VERSION.
     Lo que pongas aquí es lo que ve cada usuario en el aviso «DrivePanel se ha actualizado».
     La traducción al inglés está en NOVEDADES.en.md (mismas versiones, mismo orden).
     La app de Android tiene sus propias novedades en android/src/main/res/raw/novedades.md. -->

## 1.0.35

- **Cálculo del disco más real:** al decir en cuántos días se llena el disco, ya no se cuentan las copias que se limpian solas, porque según entra una se borra otra.

## 1.0.34

- **Guardar solo las últimas copias:** si en una carpeta te llega cada noche una copia de seguridad con la fecha, DrivePanel puede guardar solo las últimas (por ejemplo, 7) y borrar las viejas él solo, para que no llenen el disco. Está en el menú de la carpeta (⋮), en «Limpiar copias viejas». Si no lo activas, no borra nada.
- **Arreglado en el móvil:** al seleccionar algo, la página se ensanchaba y algunos cuadros salían cortados.

## 1.0.33

- **El panel de actividad se abre al momento**, aunque tengas cientos de miles de archivos. Antes, cada vez que lo abrías, el servidor recorría todo el disco y podía tardar más de medio minuto. Ahora enseña el último recuento y lo pone al día solo.
- **Carpetas que más ocupan:** el panel te dice qué carpetas se llevan el espacio. Pulsa una para abrirla.
- **Cuándo se llenará el disco:** si eres administrador, ves cuánto entra al día y cuántos días quedan a ese ritmo.
- Los datos de espacio del menú y de Usuarios tampoco hacen esperar.

## 1.0.32

- **Se ve cualquier imagen:** ahora salen con su vista previa, y se abren en grande, las WebP, AVIF, HEIC (iPhone), TIFF, SVG, JPEG XL, PSD de Photoshop, iconos y las fotos RAW de las cámaras. Antes algunas solo salían con un icono.
- **Da igual cómo se llame el archivo:** muchas imágenes bajadas de internet dicen ser .webp y por dentro son otra cosa, o no llevan extensión. DrivePanel mira el contenido y las enseña igual.
- **Los PDF enseñan su primera página** en la cuadrícula, para reconocerlos sin abrirlos.
- **Los PDF se abren en el visor de DrivePanel** (con zoom, imprimir, escribir y firmar) en vez de en el del navegador, que en algunos aparatos se quedaba en blanco. Lo mismo con Word, Excel y los demás documentos.

## 1.0.31

- **Descargas aún más rápidas fuera de casa:** el navegador juntaba todas las conexiones en una sola, y por el 5G una sola va lenta. Ahora los archivos grandes se bajan por 8 conexiones separadas de verdad, para acercarse a lo máximo que da tu línea.
- Si alguna se corta o se queda colgada, se repite sola por donde iba.

## 1.0.30

- **Arreglado:** las descargas rápidas podían quedarse paradas tras los primeros trozos (por ejemplo, en el 1 %). Ahora, si una conexión se queda colgada más de 15 segundos, se corta sola y se repite por donde iba.
- El archivo se guarda en orden, de principio a fin, y el panel dice cuántas conexiones están bajando a la vez.

## 1.0.29

- **Descargas mucho más rápidas fuera de casa:** en Chrome y Edge, los archivos grandes se bajan con varias conexiones a la vez, para aprovechar mejor el 5G, el 4G o la wifi. La primera vez te pregunta dónde guardarlo.
- **Si se corta la conexión, sigue sola por donde iba**, sin empezar el archivo desde cero. Lo ves en el panel de descargas, con la velocidad y el tiempo que queda.
- Al bajar carpetas tal cual, los archivos grandes también van con varias conexiones.

## 1.0.28

- **Ya no se queda en blanco al abrir:** mientras el servidor contesta sale el logo con «Cargando…». Si tarda, lo dice; y si no hay conexión o el servidor se está reiniciando, sale un aviso con el botón **Reintentar**.
- **Abre más rápido:** al entrar ya no espera a sumar todo lo que ocupan tus archivos (con muchas fotos podía tardar bastantes segundos). Ese número se calcula aparte.

## 1.0.27

- **Ordenar y agrupar archivos:** nuevo botón arriba a la derecha, junto a cuadrícula y lista. Ordena por nombre, más nuevos, más antiguos, subidos hace poco o tamaño.
- Agrupa por día (Hoy, Ayer…), por mes, por año o por tipo (fotos, vídeos, documentos…), con cuántos hay en cada grupo.
- Funciona en Mi unidad, Recientes, Compartido, Papelera y en las búsquedas, y se queda guardado para la próxima vez.

## 1.0.26

- **Programa para Windows 1.0.6, mucho más rápido:** si el PC está en la misma red que tu servidor (Raspberry Pi, mini PC…), lo encuentra solo y sube directo por la red de casa, a toda la velocidad de tu red. Fuera de casa vuelve solo a subir por internet.
- Por internet sube 3 archivos a la vez para aprovechar mejor la línea.
- La ventana del programa dice por dónde está subiendo: ⚡ red de casa o 🌐 internet.

## 1.0.25

- **Programa para Windows 1.0.5:** la ventana del programa enseña el progreso como la web: porcentaje, gráfico de velocidad, tiempo que queda y cuánto lleva subido.
- Si abres una carpeta que no está en tu cuenta (por ejemplo, con otro usuario abierto), ahora lo explica en vez de dar solo un error.

## 1.0.24

- **Sincronizar desde el navegador, más rápido:** lo que metes en la carpeta se sube en unos segundos. Los archivos grandes se suben cuando terminan de copiarse.
- Arriba, junto a «Actualizar la página», un indicador dice siempre cómo va: Sincronizado, Subiendo, Copiando o «Pulsa para sincronizar».
- Si Chrome quita el permiso de la carpeta tras un rato en segundo plano, basta un clic en DrivePanel para seguir. Elige «Permitir en cada visita» para que no vuelva a preguntar.

## 1.0.23

- **Sincronizar desde el navegador:** ahora se ve lo que se está subiendo en el mismo panel que las subidas normales, con porcentaje, velocidad y gráfico.

## 1.0.22

- **Sincronizar carpetas sin instalar nada:** en «Sincronizar carpetas», con Chrome o Edge en el ordenador, pulsa «Elegir carpeta de este ordenador». Todo lo nuevo o cambiado se sube solo mientras DrivePanel esté abierto (vale minimizado). Sin programas, así que el antivirus no tiene nada que bloquear.
- El programa para Windows sigue como opción para quien quiera que suba con el navegador cerrado. Versión 1.0.4: ahora lleva dentro su nombre, versión y empresa, para que los antivirus lo confundan menos.

## 1.0.21

- **Programa para Windows 1.0.3:** el instalador ya cierra solo la versión anterior aunque siga abierta, y no sale el error «Error abriendo archivo para escritura».

## 1.0.20
- **Arreglado Ajustes:** al entrar en Ajustes, el navegador rellenaba solo el buscador de arriba con
  un usuario guardado (por ejemplo «admin») y te sacaba de Ajustes. Ya no pasa.

## 1.0.19
- **DrivePanel para Windows con instalador normal:** ahora se descarga un instalador
  («DrivePanel-Windows-Instalador.exe») que lo pone en el PC, crea los accesos directos y se puede
  quitar desde Configuración de Windows → Aplicaciones. El programa ya no usa PowerShell ni se copia
  a sí mismo, que era lo que hacía que algunos antivirus (como Bitdefender) lo confundieran con un virus.

## 1.0.18
- **Sincronizar carpetas (como MEGA):** en el menú (tu foto o «Acciones») → «Sincronizar carpetas».
  Eliges carpetas de tu PC, tablet o móvil y todo lo que pongas o cambies en ellas se sube solo a
  DrivePanel. Si borras algo, va a la papelera de DrivePanel.
- **En el PC:** nuevo programa **DrivePanel para Windows**, que se descarga desde esa misma ventana.
  Se queda con un icono junto al reloj y arranca con Windows.
- **En la tablet o el móvil:** con la app de Android 1.6.10 o más nueva.
- **Tus dispositivos:** en esa ventana ves cada PC, tablet o móvil con su nombre y las carpetas que
  sincroniza. Cada uno guarda en su propia carpeta (por ejemplo «PC / Salón / Documentos»).
- **Botón «Actualizar la página»:** arriba, junto al botón del tema (↻), y el primero en «Acciones».
  Si la web o la app se quedan con una versión vieja, recarga con lo último del servidor.
- **Ajustes:** al cambiar un ajuste de administración la página ya no salta arriba del todo.

## 1.0.17
- **Sincronizar carpetas del PC (como MEGA):** nuevo programa **DrivePanel para Windows**. Lo
  descargas desde el menú (tu foto o el rayo) → «Sincronizar carpetas del PC», eliges carpetas de tu
  ordenador y todo lo que pongas o cambies en ellas se sube solo a DrivePanel. Si borras algo en el
  PC, va a la papelera de DrivePanel. Se queda con un icono junto al reloj y arranca con Windows.

## 1.0.16
- **Pie de página nuevo:** en la barra lateral, debajo de la versión, sale ahora «Proyecto sin ánimo de lucro, gratis y sin anuncios · App creada con ayuda de inteligencia artificial (IA) · © 2026 IA Online Apps · Uso personal no comercial».

## 1.0.15
- **¿Has olvidado tu usuario o tu contraseña?** Ahora cada cuenta tiene un **código de
  recuperación**. Te lo enseñamos una vez al crear la cuenta (si tu cuenta ya existía, la próxima
  vez que entres). Puedes copiarlo, mandártelo por WhatsApp, Telegram o correo, o bajarlo como archivo.
- Si olvidas el usuario o la contraseña, en la pantalla de entrada toca «¿Has olvidado tu usuario
  o contraseña?», pon el código y una contraseña nueva, y verás también tu usuario.
- Si lo pierdes, en el menú de tu foto → «Código de recuperación» puedes sacar uno nuevo.
- El administrador sigue pudiendo poner una contraseña nueva a cualquiera.

## 1.0.14
- **Aviso de novedades:** después de actualizar DrivePanel, la primera vez que entras te sale una
  ventana con lo que ha cambiado. Puedes volver a leerla cuando quieras en el menú de tu foto →
  «Novedades», o tocando la versión abajo del menú lateral.

## 1.0.13
- **Cambio rápido de usuario:** toca tu foto arriba a la derecha y verás las otras cuentas abiertas
  en este dispositivo; tocas una y pasas a ella sin escribir la contraseña. Con «Añadir otra cuenta»
  entras en otra (esa vez sí con su contraseña). Al salir, la pantalla de entrada te ofrece las
  cuentas recordadas, y la ✕ quita una del dispositivo.

## 1.0.12
- **Acceso directo de la web distinto del de la app:** si instalas DrivePanel desde el navegador,
  se llama «DrivePanel Web» y tiene el icono verde con un globo, para no confundirlo con la app.
- Descargar una carpeta tal cual funciona en Chrome y Edge aunque entres por `http://` y la IP.

## 1.0.11
- **Más documentos:** abre y edita también `.xls`, `.ods` y `.odt`; y puedes ver `.doc`, `.rtf`,
  `.pptx`, `.odp` y bases de datos de Access.
- **Buscador en la carpeta:** busca dentro de la carpeta que tienes abierta, y con «Buscar en todo»
  buscas en toda tu unidad.
- **Descargar carpetas sin .zip:** elige «Tal cual, con sus subcarpetas» y se bajan los archivos
  uno a uno con sus carpetas.
- Tras actualizar, el navegador y la app cargan siempre la versión nueva de la web.

## 1.0.10
- **Documentos dentro de DrivePanel:** ver y editar PDF (también firmar), Word y Excel sin
  descargarlos. Desde «Acciones» puedes crear un documento de Word o una hoja de cálculo nueva.

## 1.0.9
- **Español o inglés:** elige el idioma en Ajustes o en la pantalla de entrada. La primera vez usa
  el del navegador. La app de Android sigue el mismo idioma.

## 1.0.8
- **Aviso de disco lleno:** cuando el disco se está llenando sale un aviso arriba en la web (y en el
  móvil con la app). Los porcentajes se eligen en Ajustes, y también puede avisar por Telegram.

## 1.0.7
- **Fotos:** elige de qué carpetas salen, míralas por fecha o por álbumes, y se cargan poco a poco
  para que vaya rápido aunque tengas miles.

## 1.0.6
- **Ver vídeos y escuchar música sin descargarlos.** Los vídeos siguen donde los dejaste.

## 1.0.5
- **Compartir por WhatsApp y Telegram** el enlace de un archivo o carpeta, con su vista previa.

## 1.0.4
- El menú de tu foto tiene una entrada para ir a **Ajustes**.

## 1.0.3
- **Ajustes generales:** perfil de la máquina (Raspberry Pi o PC) y color del panel.
- **Gráfica de subida** como la de Windows 11, con la velocidad en directo.
- En el móvil, al abrir un enlace compartido puedes elegir «Abrir en la app DrivePanel» o
  «Descargar aquí».

## 1.0.2
- Al entrar se abre el **Panel de actividad**. Si prefieres Mi unidad, cámbialo en el menú de tu
  foto → «Pantalla de inicio».
