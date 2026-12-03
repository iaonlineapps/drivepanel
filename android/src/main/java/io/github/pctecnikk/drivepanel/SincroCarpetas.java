package io.github.pctecnikk.drivepanel;

import android.app.job.JobInfo;
import android.app.job.JobParameters;
import android.app.job.JobScheduler;
import android.app.job.JobService;
import android.content.ComponentName;
import android.content.ContentResolver;
import android.content.Context;
import android.content.SharedPreferences;
import android.database.Cursor;
import android.net.Uri;
import android.os.Build;
import android.provider.DocumentsContract;
import android.provider.Settings;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.security.SecureRandom;
import java.util.ArrayList;
import java.util.Collections;
import java.util.HashMap;
import java.util.HashSet;
import java.util.Iterator;
import java.util.List;
import java.util.Map;
import java.util.Set;

/**
 * Sincronizar carpetas de la tablet o del móvil con DrivePanel (como el programa de Windows):
 * lo que se pone o cambia en las carpetas elegidas se sube solo; lo que se borra va a la
 * papelera de DrivePanel. Un solo sentido: de este dispositivo a DrivePanel.
 * Android solo deja repasar en segundo plano cada 15 minutos; con la app abierta, al momento.
 */
public class SincroCarpetas extends JobService {

    static final String K_PAIRS = "sync_pairs", K_DEVICE = "sync_device", K_PAUSED = "sync_paused";
    private static final int JOB_PERIODIC = 51, JOB_NOW = 52;

    // ------------------------------------------------------------------ Carpetas elegidas

    static final class Pair {
        String id, uri, name, remote, state = "waiting", detail = "";
        boolean deletes = true;
        int files, pending, confirm;
        long last;
    }

    static final Map<String, Pair> LIVE = new HashMap<>(); // estado en directo (lo lee la pantalla)
    static volatile boolean running;
    static volatile String current = "";

    static SharedPreferences prefs(Context c) { return CopiaFotos.prefs(c); }

    static List<Pair> pairs(Context c) {
        List<Pair> out = new ArrayList<>();
        try {
            JSONArray a = new JSONArray(prefs(c).getString(K_PAIRS, "[]"));
            for (int i = 0; i < a.length(); i++) {
                JSONObject o = a.getJSONObject(i);
                Pair p = new Pair();
                p.id = o.getString("id");
                p.uri = o.getString("uri");
                p.name = o.optString("name");
                p.remote = o.optString("remote");
                p.deletes = o.optBoolean("deletes", true);
                synchronized (LIVE) {
                    Pair l = LIVE.get(p.id);
                    if (l != null) {
                        p.state = l.state; p.detail = l.detail; p.files = l.files; p.pending = l.pending;
                        p.confirm = l.confirm; p.last = l.last;
                    }
                }
                out.add(p);
            }
        } catch (Exception ignored) { }
        return out;
    }

    static void savePairs(Context c, List<Pair> list) {
        JSONArray a = new JSONArray();
        try {
            for (Pair p : list) a.put(new JSONObject().put("id", p.id).put("uri", p.uri).put("name", p.name)
                    .put("remote", p.remote).put("deletes", p.deletes));
        } catch (Exception ignored) { }
        prefs(c).edit().putString(K_PAIRS, a.toString()).apply();
    }

    static Pair add(Context c, Uri tree, String name) {
        try {
            c.getContentResolver().takePersistableUriPermission(tree, android.content.Intent.FLAG_GRANT_READ_URI_PERMISSION);
        } catch (Exception ignored) { }
        List<Pair> list = pairs(c);
        for (Pair p : list) if (p.uri.equals(tree.toString())) return null;
        // la primera carpeta (sin copia de fotos activa) se sincroniza con la cuenta abierta ahora
        if (list.isEmpty() && !prefs(c).getBoolean(CopiaFotos.K_ON, false)) CopiaFotos.useWebAccount(c);
        Pair p = new Pair();
        p.id = randomId(6);
        p.uri = tree.toString();
        p.name = name;
        p.remote = defaultRemote(c, name);
        list.add(p);
        savePairs(c, list);
        schedule(c);
        return p;
    }

    static void remove(Context c, String id) {
        List<Pair> list = pairs(c);
        for (Iterator<Pair> it = list.iterator(); it.hasNext(); ) {
            Pair p = it.next();
            if (p.id.equals(id)) {
                it.remove();
                try {
                    c.getContentResolver().releasePersistableUriPermission(Uri.parse(p.uri), android.content.Intent.FLAG_GRANT_READ_URI_PERMISSION);
                } catch (Exception ignored) { }
            }
        }
        savePairs(c, list);
        stateFile(c, id).delete();
        synchronized (LIVE) { LIVE.remove(id); }
        CONFIRM.remove(id);
        if (list.isEmpty()) cancel(c);
        reportSoon = true;
    }

    static void setDeletes(Context c, String id, boolean on) {
        List<Pair> list = pairs(c);
        for (Pair p : list) if (p.id.equals(id)) p.deletes = on;
        savePairs(c, list);
    }

    /** "Tablet/Galaxy Tab S9/Documentos" o "Móvil/Pixel 8/Descargas". */
    static String defaultRemote(Context c, String folder) {
        return (isTablet(c) ? "Tablet" : Tr.t("Móvil")) + "/" + clean(deviceName(c)) + "/" + clean(folder);
    }

    static boolean isTablet(Context c) {
        return c.getResources().getConfiguration().smallestScreenWidthDp >= 600;
    }

    static String deviceName(Context c) {
        String n = null;
        try { n = Settings.Global.getString(c.getContentResolver(), "device_name"); } catch (Exception ignored) { }
        if (n == null || n.trim().isEmpty()) {
            try { n = Settings.Secure.getString(c.getContentResolver(), "bluetooth_name"); } catch (Exception ignored) { }
        }
        if (n == null || n.trim().isEmpty()) {
            String m = Build.MODEL == null ? "" : Build.MODEL, f = Build.MANUFACTURER == null ? "" : Build.MANUFACTURER;
            n = m.toLowerCase().startsWith(f.toLowerCase()) ? m : (cap(f) + " " + m);
        }
        return n.trim();
    }

    private static String cap(String s) {
        return s.isEmpty() ? s : Character.toUpperCase(s.charAt(0)) + s.substring(1);
    }

    static String deviceId(Context c) {
        String id = prefs(c).getString(K_DEVICE, null);
        if (id == null) {
            id = randomId(12);
            prefs(c).edit().putString(K_DEVICE, id).apply();
        }
        return id;
    }

    // ------------------------------------------------------------------ Programar

    static void schedule(Context c) {
        JobScheduler js = (JobScheduler) c.getSystemService(Context.JOB_SCHEDULER_SERVICE);
        if (pairs(c).isEmpty()) { cancel(c); return; }
        js.schedule(new JobInfo.Builder(JOB_PERIODIC, new ComponentName(c, SincroCarpetas.class))
                .setRequiredNetworkType(JobInfo.NETWORK_TYPE_ANY)
                .setPeriodic(15 * 60 * 1000L)
                .setPersisted(false)
                .build());
    }

    static void ensureScheduled(Context c) {
        if (pairs(c).isEmpty()) return;
        JobScheduler js = (JobScheduler) c.getSystemService(Context.JOB_SCHEDULER_SERVICE);
        if (js.getPendingJob(JOB_PERIODIC) == null) schedule(c);
    }

    static void runNow(Context c) {
        JobScheduler js = (JobScheduler) c.getSystemService(Context.JOB_SCHEDULER_SERVICE);
        js.schedule(new JobInfo.Builder(JOB_NOW, new ComponentName(c, SincroCarpetas.class))
                .setRequiredNetworkType(JobInfo.NETWORK_TYPE_ANY)
                .setOverrideDeadline(500)
                .build());
    }

    static void cancel(Context c) {
        JobScheduler js = (JobScheduler) c.getSystemService(Context.JOB_SCHEDULER_SERVICE);
        js.cancel(JOB_PERIODIC);
        js.cancel(JOB_NOW);
    }

    private volatile boolean stop;

    @Override
    public boolean onStartJob(final JobParameters params) {
        stop = false;
        Tr.init(this);
        new Thread(new Runnable() { @Override public void run() {
            boolean again = false;
            try {
                again = sync(SincroCarpetas.this, new CopiaFotos.Stop() { @Override public boolean stop() { return stop; } });
            } catch (Throwable ignored) { }
            jobFinished(params, again && params.getJobId() == JOB_NOW);
        } }).start();
        return true;
    }

    @Override
    public boolean onStopJob(JobParameters params) {
        stop = true;
        return true;
    }

    // ------------------------------------------------------------------ Sincronizar

    static final Map<String, String> CONFIRM = new HashMap<>(); // id -> "yes" / "no"
    static volatile boolean reportSoon = true;
    private static long lastReport;

    private static void live(Pair p, String state, String detail) {
        p.state = state;
        p.detail = detail == null ? "" : detail;
        synchronized (LIVE) { LIVE.put(p.id, p); }
    }

    static final class Doc {
        Uri uri;
        long size, mtime;
    }

    /** Devuelve true si se ha cortado a medias (para que Android lo vuelva a intentar). */
    static boolean sync(Context c, CopiaFotos.Stop stop) throws Exception {
        synchronized (CopiaFotos.class) { // nunca a la vez que la copia de fotos
            SharedPreferences sp = prefs(c);
            List<Pair> list = pairs(c);
            if (list.isEmpty() || sp.getBoolean(K_PAUSED, false)) return false;
            String base = sp.getString("server_url", null);
            String cookie = sp.getString(CopiaFotos.K_COOKIE, null);
            if (base == null) return false;
            if (cookie == null || cookie.isEmpty()) {
                for (Pair p : list) live(p, "error", Tr.t("Abre DrivePanel y entra con tu usuario"));
                return false;
            }
            base = CopiaFotos.followRedirect(c, base);
            String ua = "DrivePanelAndroid/" + CopiaFotos.version(c) + " (sincronizar carpetas)";
            running = true;
            boolean cut = false;
            try {
                for (Pair p : list) {
                    if (stop.stop()) { cut = true; break; }
                    try {
                        if (syncPair(c, p, base, cookie, ua, stop)) cut = true;
                    } catch (java.io.IOException e) {
                        live(p, "offline", Tr.t("Sin conexión con DrivePanel; se reintentará"));
                    } catch (SecurityException e) {
                        live(p, "nofolder", Tr.t("Sin permiso para leer esta carpeta: quítala y vuelve a añadirla"));
                    }
                }
                report(c, base, cookie, ua);
            } finally {
                running = false;
                current = "";
            }
            return cut;
        }
    }

    private static boolean syncPair(Context c, Pair p, String base, String cookie, String ua, CopiaFotos.Stop stop) throws Exception {
        ContentResolver cr = c.getContentResolver();
        Uri tree = Uri.parse(p.uri);
        Map<String, Doc> files = new HashMap<>();
        Set<String> dirs = new HashSet<>();
        live(p, "busy", Tr.t("Mirando la carpeta…"));
        if (!walk(cr, tree, DocumentsContract.getTreeDocumentId(tree), "", files, dirs)) {
            live(p, "nofolder", Tr.t("No se puede leer esta carpeta. ¿La has borrado o es una tarjeta que no está puesta?"));
            return false;
        }
        String remote = p.remote;
        JSONObject st = loadState(c, p.id);
        JSONObject known = st.optJSONObject("files");
        boolean fresh = known == null || !remote.equals(st.optString("remote"));
        if (fresh) known = new JSONObject();
        JSONArray kd = fresh ? new JSONArray() : st.optJSONArray("dirs");
        Set<String> knownDirs = new HashSet<>();
        if (kd != null) for (int i = 0; i < kd.length(); i++) knownDirs.add(kd.getString(i));

        // Primera vez: lo que ya está igual en DrivePanel no se vuelve a subir
        if (fresh && !files.isEmpty()) {
            Set<String> have = check(base, cookie, ua, remote, files);
            if (have == null) throw new java.io.IOException("check");
            for (Map.Entry<String, Doc> e : files.entrySet()) {
                if (have.contains(e.getKey())) known.put(e.getKey(), new JSONArray().put(e.getValue().size).put(e.getValue().mtime));
            }
        }

        // Nuevos o cambiados (y que no se estén copiando ahora mismo: sin tocar en 30 s)
        long now = System.currentTimeMillis();
        List<String> todo = new ArrayList<>();
        int waiting = 0;
        for (Map.Entry<String, Doc> e : files.entrySet()) {
            JSONArray k = known.optJSONArray(e.getKey());
            Doc d = e.getValue();
            if (k != null && k.optLong(0) == d.size && k.optLong(1) == d.mtime) continue;
            if (now - d.mtime < 30_000) { waiting++; continue; }
            todo.add(e.getKey());
        }
        Collections.sort(todo);
        p.files = files.size();
        p.pending = todo.size() + waiting;
        int failed = 0;
        long lastSave = now;
        for (int i = 0; i < todo.size(); i++) {
            if (stop.stop()) { saveState(c, p.id, remote, known, dirs); live(p, "busy", ""); return true; }
            String rel = todo.get(i);
            final Doc d = files.get(rel);
            current = rel;
            p.pending = todo.size() - i + waiting;
            live(p, "busy", rel);
            CopiaFotos.Media m = new CopiaFotos.Media();
            m.name = rel.substring(rel.lastIndexOf('/') + 1);
            m.album = "";
            m.size = d.size;
            m.modified = d.mtime / 1000;
            m.uri = d.uri;
            final ContentResolver fcr = cr;
            int r = CopiaFotos.upload(new CopiaFotos.Opener() { @Override public InputStream open(CopiaFotos.Media x) throws Exception {
                return fcr.openInputStream(x.uri);
            } }, base, cookie, ua, remote, rel, m, stop, "overwrite");
            if (r == 200 || r == -1) {
                known.put(rel, new JSONArray().put(d.size).put(d.mtime));
            } else if (r == -2) {
                saveState(c, p.id, remote, known, dirs);
                if (stop.stop()) { live(p, "busy", ""); return true; }
                throw new java.io.IOException("cortado");
            } else if (r == 401) {
                saveState(c, p.id, remote, known, dirs);
                live(p, "error", Tr.t("Abre DrivePanel y entra con tu usuario"));
                return false;
            } else if (r == 507) {
                saveState(c, p.id, remote, known, dirs);
                live(p, "error", Tr.t("Tu espacio en DrivePanel está lleno"));
                return false;
            } else if (r != -3) {
                failed++;
            }
            if (System.currentTimeMillis() - lastSave > 10_000) { saveState(c, p.id, remote, known, dirs); lastSave = System.currentTimeMillis(); }
        }
        current = "";

        // Lo que ya no está en el dispositivo
        List<String> goneDirs = new ArrayList<>();
        for (String dd : knownDirs) if (!dirs.contains(dd)) goneDirs.add(dd);
        Collections.sort(goneDirs);
        List<String> top = new ArrayList<>();
        for (String dd : goneDirs) if (top.isEmpty() || !dd.startsWith(top.get(top.size() - 1) + "/")) top.add(dd);
        List<String> goneFiles = new ArrayList<>();
        int count = 0;
        for (Iterator<String> it = known.keys(); it.hasNext(); ) {
            String rel = it.next();
            if (files.containsKey(rel)) continue;
            count++;
            boolean under = false;
            for (String t : top) if (rel.startsWith(t + "/")) { under = true; break; }
            if (!under) goneFiles.add(rel);
        }
        if (count > 0 || !top.isEmpty()) {
            String answer = CONFIRM.get(p.id);
            boolean big = count > 20 && count * 2 > known.length();
            if (p.deletes && big && answer == null) {
                p.confirm = count;
                saveState(c, p.id, remote, known, knownDirs);
                live(p, "confirm", "");
                return false;
            }
            if (p.deletes && !"no".equals(answer)) {
                List<String> paths = new ArrayList<>();
                for (String t : top) paths.add(remote + "/" + t);
                for (String f : goneFiles) paths.add(remote + "/" + f);
                for (int i = 0; i < paths.size(); i += 200) {
                    if (!delete(base, cookie, ua, paths.subList(i, Math.min(paths.size(), i + 200)))) throw new java.io.IOException("delete");
                }
            }
            for (Iterator<String> it = known.keys(); it.hasNext(); ) if (!files.containsKey(it.next())) it.remove();
            CONFIRM.remove(p.id);
        }
        p.confirm = 0;
        saveState(c, p.id, remote, known, dirs);
        p.pending = waiting;
        p.last = System.currentTimeMillis();
        if (failed > 0) live(p, "error", failed + Tr.t(" archivos no se han podido subir; se reintentará"));
        else live(p, waiting > 0 ? "busy" : "ok", waiting > 0 ? Tr.t("Esperando a que se termine de copiar") : "");
        return false;
    }

    /** Recorre la carpeta. false si no se puede leer la carpeta de arriba. */
    private static boolean walk(ContentResolver cr, Uri tree, String docId, String prefix, Map<String, Doc> files, Set<String> dirs) {
        Uri kids = DocumentsContract.buildChildDocumentsUriUsingTree(tree, docId);
        Cursor cur = null;
        try {
            cur = cr.query(kids, new String[]{DocumentsContract.Document.COLUMN_DOCUMENT_ID, DocumentsContract.Document.COLUMN_DISPLAY_NAME,
                    DocumentsContract.Document.COLUMN_MIME_TYPE, DocumentsContract.Document.COLUMN_SIZE,
                    DocumentsContract.Document.COLUMN_LAST_MODIFIED}, null, null, null);
            if (cur == null) return prefix.length() > 0;
            List<String[]> sub = new ArrayList<>();
            while (cur.moveToNext()) {
                String id = cur.getString(0), name = cur.getString(1), mime = cur.getString(2);
                if (name == null || junk(name)) continue;
                String rel = prefix + clean(name);
                if (DocumentsContract.Document.MIME_TYPE_DIR.equals(mime)) {
                    dirs.add(rel);
                    sub.add(new String[]{id, rel});
                } else {
                    Doc d = new Doc();
                    d.uri = DocumentsContract.buildDocumentUriUsingTree(tree, id);
                    d.size = cur.isNull(3) ? 0 : cur.getLong(3);
                    d.mtime = cur.isNull(4) ? 0 : cur.getLong(4);
                    files.put(rel, d);
                }
            }
            cur.close();
            cur = null;
            for (String[] s : sub) walk(cr, tree, s[0], s[1] + "/", files, dirs);
            return true;
        } catch (SecurityException e) {
            throw e;
        } catch (Exception e) {
            return prefix.length() > 0;
        } finally {
            if (cur != null) cur.close();
        }
    }

    static boolean junk(String name) {
        String n = name.toLowerCase();
        return n.startsWith(".") || n.startsWith("~$") || n.endsWith(".tmp") || n.endsWith(".part")
                || n.endsWith(".crdownload") || n.endsWith(".pending") || n.equals("thumbs.db") || n.equals("desktop.ini");
    }

    static String clean(String s) {
        String r = s.replaceAll("[\\\\/:*?\"<>|\\u0000-\\u001f]", "_").trim();
        return r.isEmpty() ? "_" : r;
    }

    // ------------------------------------------------------------------ Servidor

    /** Rutas que ya están iguales (mismo tamaño) en DrivePanel. null = sin conexión. */
    private static Set<String> check(String base, String cookie, String ua, String folder, Map<String, Doc> files) {
        Set<String> out = new HashSet<>();
        List<String> rels = new ArrayList<>(files.keySet());
        for (int from = 0; from < rels.size(); from += 500) {
            try {
                JSONArray a = new JSONArray();
                for (int i = from; i < Math.min(rels.size(), from + 500); i++) a.put(new JSONArray().put(rels.get(i)).put(files.get(rels.get(i)).size));
                JSONObject r = post(base + "/api/upload/check", cookie, ua, new JSONObject().put("path", folder).put("files", a));
                if (r == null) return null;
                JSONArray ex = r.optJSONArray("exists");
                if (ex == null) continue;
                for (int i = 0; i < ex.length(); i++) {
                    JSONObject e = ex.getJSONObject(i);
                    if (e.optBoolean("same")) out.add(e.optString("rel"));
                }
            } catch (Exception e) {
                return null;
            }
        }
        return out;
    }

    private static boolean delete(String base, String cookie, String ua, List<String> paths) {
        try {
            return post(base + "/api/delete", cookie, ua, new JSONObject().put("paths", new JSONArray(paths))) != null;
        } catch (Exception e) {
            return false;
        }
    }

    /** Avisa a DrivePanel de qué carpetas sincroniza este dispositivo (sale en la web). */
    private static void report(Context c, String base, String cookie, String ua) {
        if (!reportSoon && System.currentTimeMillis() - lastReport < 30 * 60_000) return;
        try {
            JSONArray f = new JSONArray();
            for (Pair p : pairs(c)) f.put(new JSONObject().put("local", p.name).put("remote", p.remote).put("state", p.state).put("files", p.files));
            JSONObject body = new JSONObject().put("id", deviceId(c)).put("name", deviceName(c)).put("kind", isTablet(c) ? "tablet" : "phone")
                    .put("app", "android").put("version", CopiaFotos.version(c)).put("folders", f);
            if (post(base + "/api/sync/report", cookie, ua, body) != null) {
                lastReport = System.currentTimeMillis();
                reportSoon = false;
            }
        } catch (Exception ignored) { }
    }

    private static JSONObject post(String url, String cookie, String ua, JSONObject json) throws Exception {
        HttpURLConnection h = (HttpURLConnection) new URL(url).openConnection();
        try {
            byte[] body = json.toString().getBytes(StandardCharsets.UTF_8);
            h.setRequestMethod("POST");
            h.setDoOutput(true);
            h.setConnectTimeout(15000);
            h.setReadTimeout(60000);
            h.setFixedLengthStreamingMode(body.length);
            h.setRequestProperty("Cookie", cookie);
            h.setRequestProperty("User-Agent", ua);
            h.setRequestProperty("Content-Type", "application/json");
            OutputStream o = h.getOutputStream();
            o.write(body);
            o.close();
            if (h.getResponseCode() != 200) return null;
            String s = CopiaFotos.read(h.getInputStream());
            return s.isEmpty() ? new JSONObject() : new JSONObject(s);
        } finally {
            h.disconnect();
        }
    }

    // ------------------------------------------------------------------ Estado guardado

    private static File stateFile(Context c, String id) {
        return new File(c.getFilesDir(), "sync-" + id + ".json");
    }

    private static JSONObject loadState(Context c, String id) {
        try (InputStream in = new java.io.FileInputStream(stateFile(c, id))) {
            return new JSONObject(CopiaFotos.read(in));
        } catch (Exception e) {
            return new JSONObject();
        }
    }

    private static void saveState(Context c, String id, String remote, JSONObject known, Set<String> dirs) {
        try {
            JSONObject o = new JSONObject().put("remote", remote).put("files", known).put("dirs", new JSONArray(dirs));
            File f = stateFile(c, id), tmp = new File(f.getPath() + ".tmp");
            try (FileOutputStream out = new FileOutputStream(tmp)) { out.write(o.toString().getBytes(StandardCharsets.UTF_8)); }
            tmp.renameTo(f);
        } catch (Exception ignored) { }
    }

    private static String randomId(int bytes) {
        byte[] b = new byte[bytes];
        new SecureRandom().nextBytes(b);
        StringBuilder s = new StringBuilder();
        for (byte x : b) s.append(String.format("%02x", x));
        return s.toString();
    }
}
