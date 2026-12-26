"""Recuento de archivos de cada usuario, para el panel de actividad y las cuotas.

Con cientos de miles de archivos, recorrer el disco puede tardar medio minuto. Por eso el
recuento se hace siempre en segundo plano, de uno en uno, y el ultimo resultado se guarda en
CONFIG/scan/<usuario>.json: el panel se abre al momento con el (tambien tras reiniciar el
servidor) y se pone al dia solo cuando termina el recuento nuevo."""
import json, os, re, threading, time

from . import db, retention
from .config import CONFIG, STORAGE, TRASH
from .fsutil import dir_size, kind

DAYS = 30
FORMAT = 2       # si cambia lo que se guarda, los recuentos viejos se descartan
MIN_TTL = 120    # segundos que vale un recuento si no ha cambiado nada
REST = 20        # tras un recuento de N segundos se descansa al menos N x REST
DEPTH = 3        # niveles de carpetas de los que se guarda el tamano
TOP_FOLDERS = 8
_DIR = CONFIG / "scan"

_lock = threading.Lock()
_walk_lock = threading.Lock()  # un solo recorrido del disco a la vez
_data: dict[str, dict] = {}    # ultimo recuento de cada usuario
_loaded: set[str] = set()      # usuarios cuyo archivo guardado ya se ha leido
_dirty: set[str] = set()       # su total no es de fiar hasta el proximo recuento
_delta: dict[str, int] = {}    # bytes que han entrado o salido desde que empezo el recuento
_jobs: dict[str, threading.Event] = {}


def _file(username: str):
    return _DIR / (re.sub(r"[^A-Za-z0-9_.-]", "_", username.lower()) + ".json")


def _get(username: str) -> dict | None:
    """Ultimo recuento (se llama con _lock cogido)."""
    if username not in _loaded:
        _loaded.add(username)
        try:
            d = json.loads(_file(username).read_text(encoding="utf-8"))
            if d.get("format") == FORMAT and d.get("username") == username:
                _data[username] = d
                _dirty.add(username)  # pudo cambiar algo con el servidor apagado
        except (OSError, ValueError, AttributeError):
            pass
    return _data.get(username)


def _save(username: str, d: dict):
    try:
        _DIR.mkdir(parents=True, exist_ok=True)
        f = _file(username)
        tmp = f.with_suffix(".tmp")
        tmp.write_text(json.dumps(d, ensure_ascii=False), encoding="utf-8")
        os.replace(tmp, f)
    except OSError:
        pass  # disco lleno: el recuento sigue valiendo en memoria


def top_folders(sizes: dict[str, list], n: int = TOP_FOLDERS) -> list[dict]:
    """Las carpetas que mas ocupan. Una carpeta que casi solo contiene otras (como
    «PC / Salon») se cambia por las de dentro, que es lo que ayuda a saber que sobra."""
    children: dict[str, list[str]] = {}
    for rel in sizes:
        children.setdefault(rel.rpartition("/")[0], []).append(rel)
    picked, todo = [], list(children.get("", []))
    while todo:
        rel = todo.pop()
        kids = children.get(rel, [])
        if kids and sum(sizes[k][1] for k in kids) >= sizes[rel][1] * 0.9:
            todo += kids
        else:
            picked.append(rel)
    picked.sort(key=lambda r: -sizes[r][1])
    return [{"path": r, "count": sizes[r][0], "size": sizes[r][1]} for r in picked[:n] if sizes[r][1]]


def _walk(username: str) -> dict:
    t0 = time.time()
    root = str(STORAGE / username)
    kinds, days, growth, folders_size, largest = {}, {}, {}, {}, []
    # las copias que se limpian solas no llenan el disco: segun entra una, sale otra
    cleaned = retention.rules(username)
    files = folders = total = 0
    start = t0 - DAYS * 86400
    # (carpeta, ruta relativa, antecesoras a las que sumar, dentro de una oculta, cuenta para el ritmo)
    stack = [(root, "", (), False, True)]
    while stack:
        d, rel, up, hidden, grows = stack.pop()
        n = size = 0
        try:
            with os.scandir(d) as it:
                for e in it:
                    hid = hidden or e.name.startswith(".")
                    try:
                        if e.is_dir(follow_symlinks=False):
                            r = f"{rel}/{e.name}" if rel else e.name
                            if hid:
                                stack.append((e.path, r, up, True, False))
                                continue
                            folders += 1
                            g = grows and not (rel in cleaned and retention.is_copy(e.name))
                            if len(up) < DEPTH:
                                folders_size[r] = [0, 0]
                                stack.append((e.path, r, up + (r,), False, g))
                            else:
                                stack.append((e.path, r, up, False, g))
                            continue
                        if not e.is_file(follow_symlinks=False):
                            continue
                        st = e.stat(follow_symlinks=False)
                    except OSError:
                        continue
                    total += st.st_size
                    if hid:
                        continue
                    files += 1
                    n += 1
                    size += st.st_size
                    c = kinds.setdefault(kind(e.name), [0, 0])
                    c[0] += 1
                    c[1] += st.st_size
                    largest.append((st.st_size, f"{rel}/{e.name}" if rel else e.name, st.st_mtime, st.st_ctime))
                    if len(largest) > 64:
                        largest.sort(reverse=True)
                        del largest[8:]
                    # ctime = cuando llego el archivo al disco (la subida conserva la fecha original en mtime)
                    if st.st_ctime >= start:
                        day = time.strftime("%Y-%m-%d", time.localtime(st.st_ctime))
                        c = days.setdefault(day, [0, 0])
                        c[0] += 1
                        c[1] += st.st_size
                        if grows:
                            growth[day] = growth.get(day, 0) + st.st_size
        except OSError:
            continue
        for a in up:
            folders_size[a][0] += n
            folders_size[a][1] += size
    largest.sort(reverse=True)
    total += dir_size(TRASH / username)
    now = time.time()
    return {"format": FORMAT, "username": username, "at": now, "started": t0, "took": round(now - t0, 2),
            "files": files, "folders": folders, "used": total,
            "kinds": [{"kind": k, "count": v[0], "size": v[1]} for k, v in sorted(kinds.items(), key=lambda x: -x[1][1])],
            "largest": [{"name": r.rsplit("/", 1)[-1], "path": r, "dir": False, "size": s, "mtime": m, "ctime": c,
                         "kind": kind(r)} for s, r, m, c in largest[:5]],
            "top_folders": top_folders(folders_size), "days": days, "growth": growth}


def _run(username: str, ev: threading.Event):
    try:
        with _walk_lock:
            with _lock:
                _delta[username] = 0
                _dirty.discard(username)
            d = _walk(username)
            with _lock:
                # Lo que ha entrado mientras se contaba puede haberse contado o no: se suma (para
                # las cuotas es mejor pasarse que quedarse corto) y el proximo recuento lo corrige.
                d["used"] += max(0, _delta.pop(username, 0))
                _data[username] = d
                _loaded.add(username)
            _save(username, d)
    finally:
        with _lock:
            _jobs.pop(username, None)
        ev.set()


def refresh(username: str) -> threading.Event:
    """Empieza un recuento en segundo plano (o devuelve el que ya esta en marcha)."""
    with _lock:
        ev = _jobs.get(username)
        if ev:
            return ev
        ev = _jobs[username] = threading.Event()
    threading.Thread(target=_run, args=(username, ev), daemon=True, name=f"scan-{username}").start()
    return ev


def _stale(username: str, d: dict) -> bool:
    age, rest = time.time() - d["at"], d["took"] * REST
    if age > max(MIN_TTL, rest):
        return True
    if age < rest:
        return False
    if username in _dirty:
        return True
    last = db.q1("SELECT MAX(at) t FROM activity WHERE username=?", username)["t"] or 0
    return last > d["started"]


def get(username: str, wait: float = 0) -> tuple[dict | None, bool]:
    """(ultimo recuento o None, si hay otro en marcha). Si toca recontar, lo empieza y
    espera como mucho `wait` segundos: con pocos archivos da tiempo a tenerlo al dia."""
    with _lock:
        d = _get(username)
        ev = _jobs.get(username)
    if ev is None and (d is None or _stale(username, d)):
        ev = refresh(username)
    if ev and wait:
        ev.wait(wait)
    with _lock:
        return _data.get(username), username in _jobs


def used(username: str, wait: bool) -> int | None:
    with _lock:
        d = _get(username)
        sure = d is not None and username not in _dirty
    if sure:
        return d["used"]
    if not wait:
        d, _ = get(username)
        return d["used"] if d else None
    refresh(username).wait()
    with _lock:
        d = _data.get(username)
    return d["used"] if d else 0


def add(username: str, delta: int):
    with _lock:
        d = _get(username)
        if d:
            d["used"] = max(0, d["used"] + delta)
        if username in _jobs:
            _delta[username] = _delta.get(username, 0) + delta


def invalidate(username: str):
    with _lock:
        _dirty.add(username)


def forget(username: str):
    """La cuenta se ha borrado o sus carpetas se han apartado."""
    with _lock:
        _data.pop(username, None)
        _dirty.discard(username)
        _loaded.add(username)
    _file(username).unlink(missing_ok=True)


def daily_growth(scans: list[dict], days: int = 7) -> int:
    """Bytes que entran al dia de media en los ultimos `days` dias completos (sin contar hoy
    ni las copias que se limpian solas)."""
    now = time.time()
    keys = [time.strftime("%Y-%m-%d", time.localtime(now - i * 86400)) for i in range(1, days + 1)]
    return sum(s["growth"].get(k, 0) for s in scans for k in keys) // days
