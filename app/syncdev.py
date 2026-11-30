"""Dispositivos que sincronizan carpetas con DrivePanel (programa de Windows y app de Android).

Cada dispositivo avisa cada poco de qué carpetas sincroniza; la web lo enseña en
«Sincronizar carpetas» para saber qué se sube desde cada PC, tablet o móvil.
Se guarda en CONFIG/sync/<usuario>.json (fuera de «Mi unidad»)."""
import base64, json, os, re, threading, time

from .config import CONFIG

_DIR = CONFIG / "sync"
_DIR.mkdir(parents=True, exist_ok=True)
_lock = threading.Lock()
KINDS = ("desktop", "laptop", "tablet", "phone")


def _file(username: str):
    return _DIR / (re.sub(r"[^A-Za-z0-9_.-]", "_", username.lower()) + ".json")


def _load(username: str) -> dict:
    try:
        return json.loads(_file(username).read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return {}


def _save(username: str, data: dict):
    p = _file(username)
    tmp = p.with_suffix(".tmp")
    tmp.write_text(json.dumps(data, ensure_ascii=False), encoding="utf-8")
    os.replace(tmp, p)


def _s(v, n=200) -> str:
    return str(v or "").strip()[:n]


def report(username: str, b: dict):
    dev_id = _s(b.get("id"), 64)
    if not re.fullmatch(r"[A-Za-z0-9_-]{4,64}", dev_id):
        return False
    folders = []
    for f in (b.get("folders") or [])[:50]:
        if isinstance(f, dict):
            folders.append({"local": _s(f.get("local"), 500), "remote": _s(f.get("remote"), 500),
                            "state": _s(f.get("state"), 20), "files": int(f.get("files") or 0)})
    kind = _s(b.get("kind"), 20)
    with _lock:
        data = _load(username)
        data[dev_id] = {"name": _s(b.get("name"), 80) or "?", "kind": kind if kind in KINDS else "desktop",
                        "app": _s(b.get("app"), 20), "version": _s(b.get("version"), 20),
                        "folders": folders, "seen": int(time.time())}
        _save(username, data)
    return True


def devices(username: str) -> list:
    data = _load(username)
    out = [dict(v, id=k) for k, v in data.items()]
    out.sort(key=lambda d: -d.get("seen", 0))
    return out


def forget(username: str, dev_id: str):
    with _lock:
        data = _load(username)
        if data.pop(dev_id, None) is not None:
            _save(username, data)


def basic_auth(header: str):
    """Usuario y contraseña de una cabecera «Authorization: Basic ...» (programa de Windows)."""
    if not header.lower().startswith("basic "):
        return None
    try:
        user, _, pw = base64.b64decode(header[6:]).decode("utf-8").partition(":")
        return user, pw
    except Exception:
        return None


def server_id() -> str:
    """Identificador fijo y al azar de este DrivePanel. El programa de Windows lo pide por
    internet y luego busca en la red de casa quién contesta lo mismo: así sube directo a la
    Pi (mucho más rápido) sin que nadie tenga que escribir su IP."""
    p = _DIR / "server-id"
    try:
        v = p.read_text(encoding="utf-8").strip()
        if re.fullmatch(r"[0-9a-f]{32}", v):
            return v
    except OSError:
        pass
    v = os.urandom(16).hex()
    with _lock:
        p.write_text(v, encoding="utf-8")
    return v
