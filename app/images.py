"""Convierte casi cualquier imagen (y la primera pagina de un PDF) en un JPEG que el
navegador sepa enseñar. Lo usan las miniaturas y el visor.

El formato se decide por el contenido, no por el nombre: muchas imagenes bajadas de
internet dicen ser .webp o .jpg y por dentro son otra cosa (AVIF, HEIC...).

Se puede llamar como programa: python -m app.images <origen> <destino> <lado maximo>
(asi se hacen los PDF: en un proceso aparte, para que uno roto o enorme no afecte a la web).
"""
import io, os, subprocess, sys, threading
from pathlib import Path

# fotos: salen tambien en la seccion Fotos
PHOTO_EXT = {".jpg", ".jpeg", ".jpe", ".jfif", ".png", ".apng", ".gif", ".webp", ".bmp", ".heic", ".heif", ".hif",
             ".avif", ".jxl", ".tif", ".tiff", ".jp2", ".j2k", ".jpf", ".jpx",
             ".dng", ".cr2", ".cr3", ".nef", ".nrw", ".arw", ".sr2", ".orf", ".rw2", ".raf", ".pef", ".srw"}
RAW_EXT = {".dng", ".cr2", ".cr3", ".nef", ".nrw", ".arw", ".sr2", ".orf", ".rw2", ".raf", ".pef", ".srw"}
SVG_EXT = {".svg", ".svgz"}
# dibujos, iconos y formatos de diseño: se ven, pero no se mezclan con las fotos
IMAGE_EXT = PHOTO_EXT | SVG_EXT | {".ico", ".cur", ".icns", ".psd", ".tga", ".pcx", ".ppm", ".pgm", ".pbm", ".pnm",
                                   ".dds", ".dib", ".xbm", ".xpm", ".sgi", ".qoi"}
PDF_EXT = {".pdf", ".ai"}  # los .ai de Illustrator llevan un PDF dentro

PDF_TIMEOUT = 40           # segundos como mucho para dibujar la primera pagina
MAX_PIXELS = 270_000_000   # cubre las fotos de 200 MP y el maximo de WebP (16383 x 16383)
BIG_PIXELS = 40_000_000    # a partir de aqui, de una en una (memoria)
RAW_MAX = 200 * 1024**2
_big = threading.Lock()
_pdf = threading.Lock()
_ready = False


def _setup():
    """Carga los formatos extra. Si alguno no esta instalado (p. ej. en ARM de 32 bits),
    el resto sigue funcionando."""
    global _ready
    if _ready:
        return
    from PIL import Image, ImageFile
    Image.MAX_IMAGE_PIXELS = MAX_PIXELS // 2  # Pillow da error al doble de este numero
    ImageFile.LOAD_TRUNCATED_IMAGES = True    # una foto a medias se ve hasta donde llegue
    try:
        import pi_heif
        pi_heif.register_heif_opener()
    except Exception:
        pass
    try:
        import pillow_jxl  # noqa: F401  (se registra solo)
    except Exception:
        pass
    _ready = True


def looks_like_image(p: Path) -> bool:
    """Para archivos sin extension o con una que no conocemos: mira los primeros bytes."""
    try:
        with open(p, "rb") as f:
            h = f.read(32)
    except OSError:
        return False
    return (h.startswith((b"\xff\xd8\xff", b"\x89PNG\r\n\x1a\n", b"GIF87a", b"GIF89a", b"II*\0", b"MM\0*", b"8BPS\0\x01",
                          b"\xff\x0a", b"\0\0\0\x0cJXL ", b"\0\0\0\x0cjP  "))
            or (h[:4] == b"RIFF" and h[8:12] == b"WEBP")
            or (h[4:8] == b"ftyp" and h[8:12] in (b"avif", b"avis", b"heic", b"heix", b"hevc", b"heim", b"heis", b"mif1", b"msf1")))


def _raw_preview(p: Path):
    """Las fotos RAW llevan dentro un JPEG ya revelado por la camara: se usa el mas grande."""
    from PIL import Image
    if p.stat().st_size > RAW_MAX:
        return None
    data = p.read_bytes()
    best, area, pos = None, 0, data.find(b"\xff\xd8\xff")
    for _ in range(60):
        if pos < 0:
            break
        try:
            with Image.open(io.BytesIO(data[pos:pos + 262144]), formats=["JPEG"]) as im:
                if im.width * im.height > area:
                    best, area = pos, im.width * im.height
        except Exception:
            pass
        pos = data.find(b"\xff\xd8\xff", pos + 3)
    if best is None or area < 160 * 120:
        return None
    im = Image.open(io.BytesIO(data[best:]), formats=["JPEG"])
    if im.getexif().get(0x0112) is None:  # el giro suele estar en el RAW y no en el JPEG de dentro
        try:
            with Image.open(p) as raw:
                turn = raw.getexif().get(0x0112)
            if turn:
                im.getexif()[0x0112] = turn
        except Exception:
            pass
    return im


def _to_rgb(im):
    """A RGB, con lo transparente sobre blanco y sin quemar las imagenes de 16 bits."""
    from PIL import Image
    if im.mode.startswith("I") or im.mode == "F":
        lo, hi = im.getextrema()
        top = 65535 if im.mode != "F" and lo >= 0 and hi > 255 else max(hi, 1e-6)
        im = im.convert("F").point(lambda v: v * (255 / top) + 0).convert("L")
    if im.mode in ("RGBA", "LA", "PA", "RGBa", "La") or "transparency" in im.info:
        im = im.convert("RGBA")
        bg = Image.new("RGB", im.size, (255, 255, 255))
        bg.paste(im, mask=im.getchannel("A"))
        return bg
    return im if im.mode in ("RGB", "L") else im.convert("RGB")


def _save(im, out: Path, size: int, icc=None):
    tmp = out.with_name(f"{out.stem}.{threading.get_ident()}.tmp")
    try:
        im.save(tmp, "JPEG", quality=78 if size <= 640 else 88, **({"icc_profile": icc} if icc else {}))
        os.replace(tmp, out)
    finally:
        tmp.unlink(missing_ok=True)


def _picture(im, out: Path, size: int):
    from PIL import ImageOps
    im.draft("RGB", (size * 2, size * 2))  # JPEG: decodifica reducido (rapido)
    # el perfil de color solo vale si los colores no cambian de tipo (CMYK -> RGB)
    icc = im.info.get("icc_profile") if im.mode in ("RGB", "RGBA") else None
    if im.mode in ("P", "1"):
        im = im.convert("RGBA" if "transparency" in im.info else "RGB")  # para poder reducir con suavidad
    im.thumbnail((size, size))
    im = ImageOps.exif_transpose(im)
    _save(_to_rgb(im), out, size, icc)


def _pdf_page(p: Path, out: Path, size: int):
    import pypdfium2
    doc = pypdfium2.PdfDocument(str(p))
    page = doc[0]
    w, h = page.get_size()
    im = page.render(scale=size / max(w, h, 1)).to_pil()
    _save(im.convert("RGB"), out, size)


def is_pdf(p: Path) -> bool:
    return p.suffix.lower() in PDF_EXT


def render(p: Path, out: Path, size: int) -> bool:
    """Deja en `out` un JPEG de `p` de `size` pixeles como mucho por lado. False si no se puede."""
    if is_pdf(p):
        with _pdf:
            if out.exists():
                return True
            try:
                subprocess.run([sys.executable, "-m", "app.images", str(p.absolute()), str(out.absolute()), str(size)], check=True, timeout=PDF_TIMEOUT,
                               cwd=Path(__file__).parent.parent, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            except (subprocess.SubprocessError, OSError):
                return False
            return out.exists()
    from PIL import Image
    _setup()
    try:
        im = _raw_preview(p) if p.suffix.lower() in RAW_EXT else None
        with im or Image.open(p) as im:
            if im.width * im.height > BIG_PIXELS and im.format != "JPEG":
                with _big:
                    _picture(im, out, size)
            else:
                _picture(im, out, size)
        return True
    except Exception:
        return False


if __name__ == "__main__":
    _pdf_page(Path(sys.argv[1]), Path(sys.argv[2]), int(sys.argv[3]))
