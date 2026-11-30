'use strict';
/* DrivePanel - sincronizar carpetas desde el navegador (sin instalar nada)
   Chrome y Edge en el ordenador dejan que una web lea una carpeta que elige la persona
   (File System Access API). Aquí se usa para hacer lo mismo que «DrivePanel para Windows»,
   pero sin programa: todo lo nuevo o cambiado de la carpeta se sube a DrivePanel, y lo que se
   borra va a la papelera. Solo del ordenador a DrivePanel.
   - Funciona mientras DrivePanel esté abierto en el navegador (vale minimizado o en otra pestaña).
   - El navegador recuerda las carpetas (se guardan en IndexedDB). Al volver a abrir DrivePanel,
     Chrome puede pedir con un clic que se siga permitiendo («Permitir en cada visita»).
   - Si hay varias pestañas abiertas, sincroniza solo una (Web Locks).
   - Lo que ya se subió se apunta (tamaño y fecha) para no volver a subirlo.
   - Si de golpe desaparece más de la mitad de los archivos (y más de 20), no se borra nada en
     DrivePanel hasta que la persona lo confirme. */

const WS = {
  ok: typeof window.showDirectoryPicker === 'function' && window.isSecureContext !== false
      && !/Android|iPhone|iPad|Mobile/i.test(navigator.userAgent) && !(window.DPAndroid),
  pairs: [], state: {}, running: false, timer: null, lastReport: 0, reportKey: '',
  EVERY: 10 * 1000, obs: null, MASS: 20, prev: {}, install: null,
};
const WS_SKIP = /^(~\$|\.~lock|desktop\.ini$|thumbs\.db$|\.ds_store$)|\.(tmp|crdownload|part|partial)$/i;

/* ---------- guardado en el navegador (IndexedDB) ---------- */
function wsDb() {
  if (WS._db) return WS._db;
  return WS._db = new Promise((ok, ko) => {
    const r = indexedDB.open('dp-websync', 1);
    r.onupgradeneeded = () => r.result.createObjectStore('kv');
    r.onsuccess = () => ok(r.result); r.onerror = () => ko(r.error);
  });
}
async function wsGet(k) {
  const db = await wsDb();
  return new Promise((ok, ko) => { const r = db.transaction('kv').objectStore('kv').get(k); r.onsuccess = () => ok(r.result); r.onerror = () => ko(r.error); });
}
async function wsSet(k, v) {
  const db = await wsDb();
  return new Promise((ok, ko) => { const tx = db.transaction('kv', 'readwrite'); v === undefined ? tx.objectStore('kv').delete(k) : tx.objectStore('kv').put(v, k); tx.oncomplete = ok; tx.onerror = () => ko(tx.error); });
}
const wsKey = () => 'pairs:' + (S.me && S.me.username || '');
async function wsLoad() { WS.pairs = (await wsGet(wsKey()).catch(() => null)) || []; }
async function wsSave() { await wsSet(wsKey(), WS.pairs.map(p => ({id: p.id, name: p.name, remote: p.remote, handle: p.handle, paused: !!p.paused}))); }

/* ---------- este dispositivo ---------- */
function wsDevice() {
  let id = '', name = '';
  try { id = localStorage.getItem('dp-websync-id') || ''; name = localStorage.getItem('dp-websync-name') || ''; } catch (e) {}
  if (!id) { id = 'web-' + Math.random().toString(36).slice(2, 12); try { localStorage.setItem('dp-websync-id', id); } catch (e) {} }
  if (!name) {
    const ua = navigator.userAgent, os = /Windows/.test(ua) ? 'Windows' : /Mac OS/.test(ua) ? 'Mac' : /Linux|CrOS/.test(ua) ? 'Linux' : '';
    name = os ? t('PC con {os}', {os}) : t('Este ordenador');
  }
  return {id, name};
}
function wsSetName(name) { try { localStorage.setItem('dp-websync-name', name); } catch (e) {} }
const wsClean = s => String(s).replace(/[\\/:*?"<>|]+/g, ' ').replace(/\s+/g, ' ').trim().slice(0, 80);

/* ---------- elegir y quitar carpetas ---------- */
async function wsAddFolder() {
  let h;
  try { h = await window.showDirectoryPicker({id: 'dp-websync', mode: 'read'}); }
  catch (e) { if (e.name !== 'AbortError') toast(e.message); return false; }
  if (await h.requestPermission({mode: 'read'}) !== 'granted') { toast(t('Sin permiso para leer esa carpeta')); return false; }
  for (const p of WS.pairs) if (await p.handle.isSameEntry(h).catch(() => false)) { toast(t('Esa carpeta ya se está sincronizando')); return false; }
  const dev = wsDevice();
  const def = `PC/${wsClean(dev.name) || 'PC'}/${wsClean(h.name) || 'Carpeta'}`;
  const p = dialog(`<h3>${t('Sincronizar «{name}»', {name: esc(h.name)})}</h3>
    <form id="wsf"><label>${t('Nombre de este ordenador')}</label><input id="wsDev" value="${esc(dev.name)}" maxlength="60">
    <label>${t('Se sube a esta carpeta de Mi unidad')}</label><input id="wsRemote" value="${esc(def)}">
    <p class="pcsync-note">${t('Se sube todo lo que haya ahora y, mientras DrivePanel esté abierto en este navegador, cada cosa nueva o cambiada. Si borras algo de la carpeta, va a la papelera de DrivePanel.')}</p>
    <div class="actions"><button type="button" class="btn" data-close>${t('Cancelar')}</button><button class="btn primary">${t('Empezar')}</button></div></form>`);
  const devIn = $('#wsDev'), remIn = $('#wsRemote');
  devIn.oninput = () => { if (remIn.dataset.touched) return; remIn.value = `PC/${wsClean(devIn.value) || 'PC'}/${wsClean(h.name) || 'Carpeta'}`; };
  remIn.oninput = () => remIn.dataset.touched = '1';
  $('#wsf').onsubmit = e => { e.preventDefault(); closeDialog({dev: wsClean(devIn.value), remote: remIn.value}); };
  const r = await p; if (!r) return false;
  const remote = r.remote.split('/').map(wsClean).filter(Boolean).join('/');
  if (!remote) { toast(t('Elige una carpeta de destino')); return false; }
  if (r.dev) wsSetName(r.dev);
  WS.pairs.push({id: Math.random().toString(36).slice(2, 10), name: h.name, remote, handle: h});
  await wsSave(); wsChipInit(); toast(t('Carpeta añadida: empieza a subir')); wsSoon(500); return true;
}
async function wsRemove(id) {
  WS.pairs = WS.pairs.filter(p => p.id !== id); delete WS.state[id];
  await wsSave(); await wsSet('man:' + id, undefined).catch(() => {}); wsReport(true); wsPaint();
}

/* ---------- permisos al volver a abrir DrivePanel ---------- */
async function wsPerm(p) { try { return await p.handle.queryPermission({mode: 'read'}); } catch (e) { return 'denied'; } }
async function wsAskAll() {
  for (const p of WS.pairs) {
    if (await wsPerm(p) === 'granted') continue;
    try { await p.handle.requestPermission({mode: 'read'}); } catch (e) {}
  }
  wsBanner(); wsSoon(200);
}
async function wsBanner() {
  let need = 0; for (const p of WS.pairs) if (!p.paused && await wsPerm(p) !== 'granted') need++;
  let b = $('#wsBanner');
  if (!need) { b && b.remove(); return; }
  if (!b) {
    b = document.createElement('div'); b.id = 'wsBanner'; b.className = 'ws-banner';
    document.body.appendChild(b);
  }
  b.innerHTML = `<span>${ic('upload')} ${need === 1 ? t('Para seguir sincronizando tu carpeta del ordenador, pulsa «Continuar» y luego «Permitir en cada visita».')
    : t('Para seguir sincronizando tus {n} carpetas del ordenador, pulsa «Continuar» y luego «Permitir en cada visita».', {n: need})}</span>
    <button class="btn primary" id="wsGo">${t('Continuar')}</button><button class="icon-btn" id="wsLater" title="${t('Ahora no')}">${ic('close')}</button>`;
  $('#wsGo').onclick = wsAskAll; $('#wsLater').onclick = () => b.remove();
}

/* ---------- la sincronización ---------- */
async function wsScan(dir, prefix, out) {
  for await (const [name, h] of dir.entries()) {
    if (WS_SKIP.test(name)) continue;
    if (h.kind === 'directory') await wsScan(h, prefix + name + '/', out);
    else { try { out.set(prefix + name, await h.getFile()); } catch (e) { /* en uso o sin permiso: la próxima vez */ } }
  }
  return out;
}
async function wsTrash(paths) {
  for (let i = 0; i < paths.length; i += 50) {
    const part = paths.slice(i, i + 50);
    try { await api('/api/delete', {json: {paths: part}}); }
    catch (e) { for (const p of part) await api('/api/delete', {json: {paths: [p]}}).catch(() => {}); }
  }
}
async function wsPair(p) {
  const st = WS.state[p.id] = WS.state[p.id] || {};
  if (p.paused) { st.state = 'paused'; return; }
  if (await wsPerm(p) !== 'granted') { st.state = 'permission'; return; }
  let cur;
  try { cur = await wsScan(p.handle, '', new Map()); }
  catch (e) { st.state = e.name === 'NotFoundError' ? 'nofolder' : 'error'; st.error = e.message; return; }
  const man = (await wsGet('man:' + p.id).catch(() => null)) || {};
  const sig = f => f.size + '|' + f.lastModified;
  let todo = [...cur].filter(([rel, f]) => man[rel] !== sig(f));
  // un archivo que se está copiando a la carpeta (por ejemplo uno de 3 GB) va creciendo:
  // solo se sube cuando tiene el mismo tamaño y fecha que en la comprobación anterior
  const prev = WS.prev[p.id] || {}, now = {};
  todo.forEach(([rel, f]) => now[rel] = sig(f));
  WS.prev[p.id] = now;
  const growing = todo.filter(([rel, f]) => prev[rel] !== sig(f));
  todo = todo.filter(([rel, f]) => prev[rel] === sig(f));
  st.waiting = growing.length;
  if (growing.length) WS.again = true;
  // archivos que aún no constan como subidos: si en DrivePanel ya hay uno igual, no se repite
  const unknown = todo.filter(([rel]) => !(rel in man));
  for (let i = 0; i < unknown.length; i += 2000) {
    const part = unknown.slice(i, i + 2000);
    try {
      const r = await api('/api/upload/check', {json: {path: p.remote, files: part.map(([rel, f]) => [rel, f.size])}});
      const same = new Set(r.exists.filter(x => x.same).map(x => x.rel));
      part.forEach(([rel, f]) => { if (same.has(rel)) man[rel] = sig(f); });
    } catch (e) {}
  }
  todo = todo.filter(([rel, f]) => man[rel] !== sig(f));
  const gone = Object.keys(man).filter(rel => !cur.has(rel));
  st.files = cur.size; st.pending = todo.length; st.state = todo.length ? 'busy' : growing.length ? 'waiting' : 'ok'; st.error = ''; wsPaint();
  // se suben con el mismo panel que las subidas normales: porcentaje, velocidad y gráfico
  let n = 0;
  if (todo.length) {
    const saveSome = () => { if (++n % 20 === 0) wsSet('man:' + p.id, man).catch(() => {}); };
    const waits = todo.map(([rel, f]) => new Promise(done => {
      queue.push({file: f, rel, base: p.remote, conflict: 'overwrite', uid: null, offset: 0, onDone: res => {
        if (res.ok) { man[rel] = sig(f); st.uploaded = (st.uploaded || 0) + 1; }
        else st.error = rel + ': ' + res.error;
        st.pending--; saveSome(); wsPaint(); done();
      }});
      UP.total++; UP.bytesTotal += f.size;
    }));
    $('#uploads').classList.remove('hidden', 'min'); updUpTitle(); pump();
    toast(t('Sincronizando «{name}»: {n} archivos para subir', {name: p.name, n: todo.length}));
    await Promise.all(waits);
  }
  st.current = '';
  if (gone.length) {
    if (gone.length > WS.MASS && gone.length > Object.keys(man).length / 2 && !st.allowMass) { st.state = 'confirm'; st.gone = gone.length; }
    else { await wsTrash(gone.map(rel => p.remote + '/' + rel)); gone.forEach(rel => delete man[rel]); st.allowMass = false; st.gone = 0; }
  }
  await wsSet('man:' + p.id, man).catch(() => {});
  if (st.state === 'busy' || st.state === 'waiting') st.state = st.error ? 'error' : st.waiting ? 'waiting' : 'ok';
  st.last = Date.now();
  if (n && typeof load === 'function' && S.view === 'drive' && (S.path === p.remote || S.path.startsWith(p.remote + '/') || p.remote.startsWith(S.path))) load();
}
async function wsRound() {
  if (WS.running || !S.me || !WS.pairs.length) return;
  const run = async () => {
    WS.running = true; WS.again = false; const t0 = Date.now();
    try { for (const p of [...WS.pairs]) if (WS.pairs.includes(p)) await wsPair(p); }
    finally { WS.running = false; WS.took = Date.now() - t0; }
    wsWatch();
    wsBanner(); wsReport(); wsPaint();
  };
  // con varias pestañas de DrivePanel abiertas, solo sincroniza una
  if (navigator.locks) await navigator.locks.request('dp-websync', {ifAvailable: true}, l => l ? run() : null);
  else await run();
}
function wsSoon(ms = WS.EVERY) {
  clearTimeout(WS.timer);
  WS.timer = setTimeout(async () => {
    await wsRound().catch(() => {});
    // si el navegador avisa de los cambios al momento, la revisión periódica es solo de respaldo
    const base = WS.obs ? 60 * 1000 : WS.EVERY;
    wsSoon(WS.again ? 3000 : Math.max(base, (WS.took || 0) * 5));
  }, ms);
}
/* Aviso al momento: con FileSystemObserver (Chrome nuevo) el navegador dice en cuanto algo
   cambia en la carpeta y se revisa enseguida. Si no lo tiene, se revisa cada 10 segundos. */
function wsWatch() {
  if (typeof window.FileSystemObserver !== 'function') return;
  if (!WS.obs) {
    try { WS.obs = new FileSystemObserver(() => { clearTimeout(WS.obsT); WS.obsT = setTimeout(() => WS.running ? (WS.again = true) : wsSoon(0), 1500); }); }
    catch (e) { WS.obs = null; return; }
    WS.watched = new Set();
  }
  WS.pairs.forEach(async p => {
    if (WS.watched.has(p.id) || p.paused || await wsPerm(p) !== 'granted') return;
    try { await WS.obs.observe(p.handle, {recursive: true}); WS.watched.add(p.id); } catch (e) {}
  });
}

/* avisa al servidor de qué carpetas se sincronizan desde aquí (sale en «Tus dispositivos») */
function wsReport(force) {
  const dev = wsDevice();
  const folders = WS.pairs.map(p => ({local: p.name, remote: p.remote, state: (WS.state[p.id] || {}).state || '', files: (WS.state[p.id] || {}).files || 0}));
  const key = JSON.stringify([dev.name, folders.map(f => [f.local, f.remote, f.state])]);
  if (!force && key === WS.reportKey && Date.now() - WS.lastReport < 5 * 60 * 1000) return;
  if (!WS.pairs.length && !force) return;
  WS.reportKey = key; WS.lastReport = Date.now();
  api('/api/sync/report', {json: {id: dev.id, name: dev.name, kind: 'desktop', app: 'web', version: S.me.version || '', folders}}).catch(() => {});
}

/* ---------- lo que se ve en «Sincronizar carpetas» ---------- */
function wsStateText(p) {
  const s = WS.state[p.id] || {};
  switch (s.state) {
    case 'busy': return `⏫ ${t('Subiendo… {n} pendientes', {n: s.pending})}`;
    case 'waiting': return `⏳ ${t('Esperando a que termine de copiarse: {n} archivos', {n: s.waiting})}`;
    case 'ok': return `✅ ${t('Todo al día')} · ${t('{n} archivos', {n: s.files})}${s.last ? ' · ' + t('comprobado {when}', {when: ago(s.last / 1000)}) : ''}`;
    case 'paused': return `⏸️ ${t('En pausa')}`;
    case 'permission': return `🔒 ${t('Falta dar permiso: pulsa «Continuar»')}`;
    case 'nofolder': return `⚠️ ${t('No encuentro la carpeta en el ordenador')}`;
    case 'confirm': return `⚠️ ${t('Han desaparecido {n} archivos de golpe: no borro nada sin preguntarte', {n: s.gone})}`;
    case 'error': return `⚠️ ${esc(s.error || t('Error'))}`;
    default: return `⏳ ${t('Preparando…')}`;
  }
}
function wsHtml() {
  if (!WS.ok) {
    if (typeof FS_FLAG !== 'undefined' && FS_FLAG) return `<p class="pcsync-note">${t('Para sincronizar desde el navegador hace falta abrir DrivePanel con https (por ejemplo con tu dominio).')}</p>`;
    if (/Android|iPhone|iPad|Mobile/i.test(navigator.userAgent) || window.DPAndroid) return '';
    return `<p class="pcsync-note">${t('Para sincronizar sin instalar nada, abre DrivePanel con <b>Chrome</b> o <b>Edge</b> en el ordenador.')}</p>`;
  }
  const rows = WS.pairs.map(p => {
    const s = WS.state[p.id] || {};
    return `<div class="ws-pair"><div class="ws-info"><b>📁 ${esc(p.name)}</b> → <a href="#/drive/${p.remote.split('/').map(enc).join('/')}" data-close>${esc(t('Mi unidad'))} / ${esc(p.remote)}</a>
      <small>${wsStateText(p)}${s.current ? ' · ' + esc(s.current) : ''}</small></div>
      <div class="ws-btns">
        ${s.state === 'permission' ? `<button class="btn primary" data-ws="perm">${t('Continuar')}</button>` : ''}
        ${s.state === 'confirm' ? `<button class="btn" data-ws="mass" data-id="${p.id}">${t('Borrarlos también en DrivePanel')}</button>` : ''}
        <button class="btn" data-ws="pause" data-id="${p.id}">${p.paused ? t('Reanudar') : t('Pausar')}</button>
        <button class="icon-btn" data-ws="del" data-id="${p.id}" title="${t('Dejar de sincronizar')}">${ic('close')}</button></div></div>`;
  }).join('');
  return `${rows}<p><button class="btn primary" data-ws="add">${ic('folderAdd')} ${t('Elegir carpeta de este ordenador')}</button></p>
    <p class="pcsync-note">${t('Sube mientras DrivePanel esté abierto en este navegador (puede estar minimizado). No hace falta instalar nada.')}</p>
    ${WS.install ? `<p><button class="btn" data-ws="install">${ic('download')} ${t('Abrir DrivePanel como aplicación (recomendado)')}</button></p>
      <p class="pcsync-note">${t('Así tiene su propia ventana y Chrome no vuelve a pedir permiso para la carpeta.')}</p>` : ''}`;
}
function wsPaint() {
  wsChip();
  const box = $('#wsBox'); if (!box) return;
  box.innerHTML = wsHtml(); paintIcons(box);
}
async function wsClick(e) {
  const b = e.target.closest('[data-ws]'); if (!b) return;
  const id = b.dataset.id, p = WS.pairs.find(x => x.id === id);
  switch (b.dataset.ws) {
    case 'add': await wsAddFolder(); pcSyncDialog(); break;
    case 'perm': await wsAskAll(); wsPaint(); break;
    case 'install': if (WS.install) { WS.install.prompt(); WS.install = null; wsPaint(); } break;
    case 'pause': if (p) { p.paused = !p.paused; await wsSave(); (WS.state[p.id] = WS.state[p.id] || {}).state = p.paused ? 'paused' : ''; wsPaint(); wsSoon(300); } break;
    case 'mass': if (p) { (WS.state[p.id] = WS.state[p.id] || {}).allowMass = true; wsSoon(100); } break;
    case 'del':
      if (p && confirm(t('¿Dejar de sincronizar «{name}»? No se borra nada, ni en el ordenador ni en DrivePanel.', {name: p.name}))) await wsRemove(id);
      break;
  }
}

/* indicador arriba (junto a «Actualizar la página»): siempre se ve qué hace la sincronización */
async function wsChip() {
  const b = $('#wsChip'); if (!b) return;
  if (!WS.ok || !WS.pairs.length) { b.classList.add('hidden'); return; }
  const sts = WS.pairs.map(p => WS.state[p.id] || {});
  let need = false; for (const p of WS.pairs) if (!p.paused && await wsPerm(p) !== 'granted') need = true;
  const pending = sts.reduce((a, s) => a + (s.state === 'busy' ? s.pending || 0 : 0), 0);
  const [icon, txt, cls] = need ? ['🔒', t('Pulsa para sincronizar'), 'warn']
    : pending ? ['⏫', t('Subiendo {n}', {n: pending}), 'busy']
    : sts.some(s => s.state === 'waiting') ? ['⏳', t('Copiando…'), 'busy']
    : sts.some(s => ['error', 'nofolder', 'confirm'].includes(s.state)) ? ['⚠️', t('Revisar'), 'warn']
    : WS.pairs.every(p => p.paused) ? ['⏸️', t('En pausa'), ''] : ['✅', t('Sincronizado'), 'ok'];
  b.className = 'ws-chip ' + cls; b.innerHTML = `<span>${icon}</span><span class="ws-chip-t">${esc(txt)}</span>`;
  b.title = t('Sincronizar carpetas');
  b.dataset.need = need ? '1' : '';
}
function wsChipInit() {
  if ($('#wsChip')) return;
  const b = document.createElement('button'); b.id = 'wsChip'; b.className = 'ws-chip hidden';
  const ref = $('#reloadPageBtn'); ref && ref.parentNode.insertBefore(b, ref);
  b.onclick = () => b.dataset.need ? wsAskAll() : pcSyncDialog();
}
// Chrome quita el permiso de la carpeta si la pestaña pasa un rato en segundo plano.
// Al volver, el primer clic en DrivePanel lo vuelve a pedir (sale «Permitir en cada visita»).
document.addEventListener('pointerdown', async () => {
  if (!WS.ok || !WS.pairs.length || WS.asking) return;
  let need = false; for (const p of WS.pairs) if (!p.paused && await wsPerm(p) === 'prompt') need = true;
  if (!need) return;
  WS.asking = true; try { await wsAskAll(); } finally { WS.asking = false; }
}, true);
document.addEventListener('visibilitychange', () => { if (!document.hidden && WS.pairs.length) { wsBanner(); wsChip(); wsSoon(1000); } });
window.addEventListener('beforeinstallprompt', e => { e.preventDefault(); WS.install = e; });

/* al entrar en DrivePanel: carga las carpetas y empieza */
async function wsStart() {
  if (!WS.ok || !S.me) return;
  await wsLoad().catch(() => {});
  if (!WS.pairs.length) return;
  wsChipInit(); wsChip(); wsBanner(); wsSoon(2000);
}
window.addEventListener('beforeunload', e => {
  if (WS.running && Object.values(WS.state).some(s => s.state === 'busy' && s.pending > 0)) { e.preventDefault(); e.returnValue = ''; }
});
(function waitMe() { if (typeof S !== 'undefined' && S.me) wsStart(); else setTimeout(waitMe, 1000); })();
