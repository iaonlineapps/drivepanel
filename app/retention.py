"""Limpieza automatica de carpetas con copias de seguridad.

Un programa de copias suele crear una carpeta nueva cada noche con la fecha (2026-12-25). Si
esa carpeta se sincroniza con DrivePanel, las viejas se van acumulando hasta llenar el disco.
Aqui el usuario elige, para una carpeta suya, cuantas copias guardar: cada hora se borran PARA
SIEMPRE (sin pasar por la papelera, que tambien ocupa) las subcarpetas con fecha mas viejas.

Solo se tocan las carpetas cuyo nombre es una fecha (AAAA-MM-DD, o con la hora detras). Todo lo
demas que haya al lado se queda como esta."""
import json, os, re, shutil, threading
from datetime import date, timedelta
from pathlib import Path

from . import db, settings
from .config import STORAGE
from .fsutil import add_usage, changed, clean_rel, dir_size, safe_path

KEEP_RANGE = (1, 365)
_NAME = re.compile(r"^(\d{4})-(\d{2})-(\d{2})(?:[ _T-]\d{2}[-_.h]?\d{2}(?:[-_.m]?\d{2})?)?$")
_lock = threading.Lock()       # cambios en las reglas
_run_lock = threading.Lock()   # una sola limpieza a la vez


def _key(username: str) -> str:
    return "retention:" + username


def rules(username: str) -> dict[str, int]:
    """{carpeta: cuantas copias se guardan}"""
    try:
        v = json.loads(settings._get(_key(username)) or "{}")
        return {str(k): int(n) for k, n in v.items() if int(n) >= 1}
    except (ValueError, TypeError, AttributeError):
        return {}


def _write(username: str, r: dict[str, int]):
    if r:
        settings._set(_key(username), json.dumps(r, ensure_ascii=False))
    else:
        db.run("DELETE FROM settings WHERE key=?", _key(username))


def set_rule(username: str, rel: str, keep: int):
    """keep=0 quita la limpieza de esa carpeta."""
    rel = clean_rel(rel)
    with _lock:
        r = rules(username)
        r.pop(rel, None)
        if keep:
            r[rel] = keep
        _write(username, r)


def moved(username: str, old: str, new: str | None):
    """La carpeta (o una de encima) ha cambiado de sitio, o se ha borrado (new=None)."""
    with _lock:
        r = rules(username)
        out = {}
        for rel, n in r.items():
            if rel == old or rel.startswith(old + "/"):
                if new is None:
                    continue
                rel = new + rel[len(old):]
            out[rel] = n
        if out != r:
            _write(username, out)


def forget(username: str):
    with _lock:
        _write(username, {})


def _day(name: str) -> date | None:
    m = _NAME.match(name)
    try:
        return date(*map(int, m.groups())) if m else None
    except ValueError:
        return None


def is_copy(name: str) -> bool:
    return _day(name) is not None


def split(folder: Path, keep: int) -> tuple[list[str], list[str]]:
    """(copias que se quedan, copias que sobran), de mas nueva a mas vieja."""
    limit = date.today() + timedelta(days=1)  # una fecha del futuro es un error: ni cuenta ni se borra
    names = []
    with os.scandir(folder) as it:
        for e in it:
            d = _day(e.name)
            if d and d <= limit and e.is_dir(follow_symlinks=False):
                names.append(e.name)
    names.sort(reverse=True)
    return names[:keep], names[keep:]


def _folder(username: str, rel: str) -> Path | None:
    root = STORAGE / username
    p = safe_path(root, rel)
    return p if rel and p.is_dir() and not p.is_symlink() else None


def clean(username: str) -> int:
    """Aplica las reglas de un usuario. Devuelve cuantas carpetas ha borrado."""
    n = 0
    with _run_lock:
        for rel in list(rules(username)):
            p = _folder(username, rel)
            if p is None:
                continue
            for name in split(p, rules(username).get(rel, KEEP_RANGE[1]))[1]:
                keep = rules(username).get(rel)
                if not keep or name not in split(p, keep)[1]:
                    break  # la han cambiado o quitado mientras se borraba
                sub, sub_rel = p / name, f"{rel}/{name}"
                before = dir_size(sub)
                shutil.rmtree(sub, ignore_errors=True)
                left = dir_size(sub) if sub.exists() else 0
                add_usage(username, left - before)
                if not sub.exists():
                    db.run("DELETE FROM shares WHERE owner=? AND (path=? OR substr(path,1,?)=?)",
                           username, sub_rel, len(sub_rel) + 1, sub_rel + "/")
                    db.log(username, "purge", sub_rel, before)
                    n += 1
        if n:
            changed(username)
    return n


def clean_all():
    for r in db.q("SELECT username FROM users WHERE status='approved'"):
        try:
            clean(r["username"])
        except Exception:
            pass  # una carpeta con problemas no impide limpiar las demas
