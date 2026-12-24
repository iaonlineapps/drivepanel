package io.github.pctecnikk.drivepanel;

import android.app.DownloadManager;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.ContentResolver;
import android.content.ContentUris;
import android.content.ContentValues;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.ServiceInfo;
import android.net.Uri;
import android.net.wifi.WifiManager;
import android.os.Build;
import android.os.Environment;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.os.ParcelFileDescriptor;
import android.os.PowerManager;
import android.os.SystemClock;
import android.provider.MediaStore;
import android.webkit.CookieManager;
import android.webkit.MimeTypeMap;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.RandomAccessFile;
import java.nio.ByteBuffer;
import java.nio.channels.FileChannel;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/**
 * Descargas con varias conexiones a la vez (ver Rapida). Este servicio las mantiene en marcha
 * con la app cerrada o la pantalla apagada, guarda los archivos en Descargas y pone los avisos.
 * Lo ya bajado queda apuntado: si Android cierra la app, al abrirla sigue por donde iba.
 */
public class DescargaServicio extends Service {

    /** Las ids empiezan aqui para no confundirlas con las del administrador de descargas. */
    private static final long FIRST_ID = 1L << 40;
    /** Los archivos de una carpeta mas pequenos que esto van por el administrador de Android. */
    static final long MIN_FOLDER_FILE = 8L * 1024 * 1024;

    private static final String PREFS = "rapidas", CHANNEL = "descargas";
    private static final int NOTIF = 7101;

    private static Context app;
    private static Rapida engine;
    /** Descargas vivas y terminadas de este arranque; las demas se leen de PREFS. */
    private static final Map<Long, Rapida.Job> jobs = new HashMap<>();

    static boolean is(long id) { return id >= FIRST_ID; }

    // ------------------------------------------------------------------ Para el panel (Descargas)

    static final class Info {
        int status, reason;
        long done, total;
    }

    /** Empieza una descarga. Devuelve su id, o -1 si no puede (entonces, por la via de siempre). */
    static synchronized long enqueue(Context c, Descargas.Item it) {
        if (!Uri.parse(it.url).getPath().startsWith("/api/file")) return -1;
        if (it.folder && it.size < MIN_FOLDER_FILE) return -1;
        init(c);
        if (!startService(c)) return -1;
        SharedPreferences p = prefs();
        long id = p.getLong("next", FIRST_ID);
        p.edit().putLong("next", id + 1).apply();
        Rapida.Job j = new Rapida.Job(id, it.url);
        j.userAgent = it.userAgent;
        j.name = it.name;
        j.rel = it.rel != null ? it.rel : it.name;
        j.folder = it.folder;
        j.mime = mimeOf(it.name);
        launch(j);
        return id;
    }

    /** Sigue una que fallo o se quedo a medias, sin volver a bajar los trozos que ya estan. */
    static synchronized boolean retry(Context c, long id) {
        init(c);
        Rapida.Job j = read(id);
        if (j == null || !startService(c)) return false;
        launch(j);
        return true;
    }

    /** Al abrir la app: las que estaban en marcha cuando Android la cerro siguen solas. */
    static synchronized void resume(Context c, long id) {
        init(c);
        if (jobs.containsKey(id)) return;
        Rapida.Job j = read(id);
        if (j != null && j.state <= Rapida.RUNNING && startService(c)) launch(j);
    }

    static synchronized Info query(Context c, long id) {
        init(c);
        Rapida.Job j = jobs.get(id);
        boolean live = j != null;
        if (!live) j = read(id);
        if (j == null) return null;
        Info i = new Info();
        if (live && !j.closed && j.state == Rapida.DONE) { i.status = DownloadManager.STATUS_RUNNING; i.done = i.total = j.total; return i; }
        i.done = j.done();
        i.total = j.total;
        i.reason = j.error;
        switch (j.state) {
            case Rapida.DONE: i.status = DownloadManager.STATUS_SUCCESSFUL; break;
            case Rapida.FAILED: i.status = DownloadManager.STATUS_FAILED; break;
            case Rapida.CANCELLED: return null;
            default:
                if (!live) { i.status = DownloadManager.STATUS_FAILED; i.reason = Rapida.E_DATA; }
                else if (j.retrying && System.nanoTime() / 1_000_000L - j.lastData > 5000) {
                    i.status = DownloadManager.STATUS_PAUSED;
                    i.reason = DownloadManager.PAUSED_WAITING_TO_RETRY;
                } else i.status = j.state == Rapida.RUNNING ? DownloadManager.STATUS_RUNNING : DownloadManager.STATUS_PENDING;
        }
        return i;
    }

    /** Cancela, o quita de la lista. Un archivo ya terminado no se borra; uno a medias, si. */
    static void remove(Context c, long id) {
        Rapida.Job j;
        synchronized (DescargaServicio.class) {
            init(c);
            j = jobs.remove(id);
            if (j == null) j = read(id);
            prefs().edit().remove(String.valueOf(id)).apply();
        }
        if (j == null || j.state == Rapida.DONE) return;
        if (j.ended() || !engine.owns(j)) deletePartial(j);
        else engine.cancel(j); // el archivo se borra en ended(), cuando nadie escriba ya
    }

    static Uri uri(Context c, long id) {
        init(c);
        Rapida.Job j = find(id);
        return j == null || j.target == null || !j.target.startsWith("content:") ? null : Uri.parse(j.target);
    }

    static String mime(Context c, long id) {
        init(c);
        Rapida.Job j = find(id);
        return j == null ? null : j.mime;
    }

    // ------------------------------------------------------------------ Datos

    private static synchronized void init(Context c) {
        if (app != null) return;
        app = c.getApplicationContext();
        engine = new Rapida(new Disco());
    }

    private static SharedPreferences prefs() { return app.getSharedPreferences(PREFS, MODE_PRIVATE); }

    private static synchronized Rapida.Job find(long id) {
        Rapida.Job j = jobs.get(id);
        return j != null ? j : read(id);
    }

    private static void launch(Rapida.Job j) {
        j.cookie = CookieManager.getInstance().getCookie(j.url);
        j.state = Rapida.WAITING;
        jobs.put(j.id, j);
        write(j);
        engine.add(j);
    }

    private static void write(Rapida.Job j) {
        try {
            JSONObject o = new JSONObject();
            o.put("url", j.url); o.put("ua", j.userAgent); o.put("name", j.name); o.put("rel", j.rel);
            o.put("mime", j.mime); o.put("target", j.target); o.put("folder", j.folder);
            o.put("total", j.total); o.put("tag", j.tag); o.put("state", j.state); o.put("error", j.error);
            JSONArray r = new JSONArray();
            for (long w : j.ready.toLongArray()) r.put(Long.toHexString(w));
            o.put("ready", r);
            prefs().edit().putString(String.valueOf(j.id), o.toString()).apply();
        } catch (Exception ignored) { }
    }

    private static Rapida.Job read(long id) {
        try {
            String s = prefs().getString(String.valueOf(id), null);
            if (s == null) return null;
            JSONObject o = new JSONObject(s);
            Rapida.Job j = new Rapida.Job(id, o.getString("url"));
            j.userAgent = o.has("ua") ? o.getString("ua") : null;
            j.name = o.getString("name"); j.rel = o.getString("rel"); j.mime = o.getString("mime");
            j.target = o.has("target") ? o.getString("target") : null;
            j.folder = o.optBoolean("folder");
            j.total = o.optLong("total", -1);
            j.tag = o.has("tag") ? o.getString("tag") : null;
            j.state = o.optInt("state"); j.error = o.optInt("error");
            JSONArray r = o.getJSONArray("ready");
            long[] w = new long[r.length()];
            for (int i = 0; i < w.length; i++) w[i] = Long.parseUnsignedLong(r.getString(i), 16);
            j.ready = java.util.BitSet.valueOf(w);
            return j;
        } catch (Exception e) {
            return null;
        }
    }

    private static String mimeOf(String name) {
        int dot = name.lastIndexOf('.');
        String m = dot < 0 ? null : MimeTypeMap.getSingleton().getMimeTypeFromExtension(name.substring(dot + 1).toLowerCase(java.util.Locale.ROOT));
        return m != null ? m : "application/octet-stream"; // con otro tipo, Android anade una extension al nombre
    }

    private static void deletePartial(Rapida.Job j) {
        String t = j.target;
        j.target = null;
        if (t == null) return;
        try {
            if (t.startsWith("content:")) app.getContentResolver().delete(Uri.parse(t), null, null);
            else new File(t).delete();
        } catch (Exception ignored) { }
    }

    /** Guarda los archivos en la carpeta Descargas. */
    private static final class Disco implements Rapida.Host {

        @Override public Rapida.Out open(Rapida.Job j) throws IOException {
            long left = j.total - j.done();
            if (Environment.getExternalStorageDirectory().getUsableSpace() < left) throw new IOException("ENOSPC");
            if (Build.VERSION.SDK_INT < 29) return openFile(j);
            ContentResolver cr = app.getContentResolver();
            if (j.target == null) {
                int slash = j.rel.lastIndexOf('/');
                ContentValues v = new ContentValues();
                v.put(MediaStore.MediaColumns.DISPLAY_NAME, j.rel.substring(slash + 1));
                v.put(MediaStore.MediaColumns.MIME_TYPE, j.mime);
                v.put(MediaStore.MediaColumns.RELATIVE_PATH, Environment.DIRECTORY_DOWNLOADS + (slash > 0 ? "/" + j.rel.substring(0, slash) : ""));
                v.put(MediaStore.MediaColumns.IS_PENDING, 1);
                Uri u = cr.insert(MediaStore.Downloads.EXTERNAL_CONTENT_URI, v);
                if (u == null) throw new IOException("MediaStore");
                j.target = u.toString();
                save(j);
            }
            final ParcelFileDescriptor fd = cr.openFileDescriptor(Uri.parse(j.target), "rw");
            if (fd == null) throw new IOException("MediaStore");
            final FileOutputStream out = new FileOutputStream(fd.getFileDescriptor());
            return new Canal(out.getChannel()) {
                @Override public void close() {
                    super.close();
                    try { out.close(); } catch (Exception ignored) { }
                    try { fd.close(); } catch (Exception ignored) { }
                }
            };
        }

        private Rapida.Out openFile(Rapida.Job j) throws IOException {
            if (j.target == null) {
                File f = new File(Environment.getExternalStoragePublicDirectory(Environment.DIRECTORY_DOWNLOADS), j.rel + ".part");
                f.getParentFile().mkdirs();
                j.target = f.getPath();
                save(j);
            }
            return new Canal(new RandomAccessFile(j.target, "rw").getChannel());
        }

        @Override public void save(Rapida.Job j) {
            synchronized (DescargaServicio.class) { if (jobs.get(j.id) == j) write(j); }
        }

        @Override public void complete(Rapida.Job j) throws IOException {
            if (Build.VERSION.SDK_INT >= 29) {
                ContentValues v = new ContentValues();
                v.put(MediaStore.MediaColumns.IS_PENDING, 0);
                if (app.getContentResolver().update(Uri.parse(j.target), v, null, null) < 1) throw new IOException("MediaStore");
                return;
            }
            File part = new File(j.target);
            String path = j.target.substring(0, j.target.length() - ".part".length());
            int dot = path.lastIndexOf('.');
            if (dot <= path.lastIndexOf('/')) dot = path.length();
            File f = new File(path);
            for (int n = 1; f.exists(); n++) f = new File(path.substring(0, dot) + " (" + n + ")" + path.substring(dot));
            if (!part.renameTo(f)) throw new IOException("renameTo");
            j.target = f.getPath();
            DownloadManager dm = (DownloadManager) app.getSystemService(DOWNLOAD_SERVICE);
            long id = dm.addCompletedDownload(f.getName(), "DrivePanel", true, j.mime, f.getPath(), Math.max(1, f.length()), false);
            Uri u = dm.getUriForDownloadedFile(id);
            if (u != null) j.target = u.toString(); // para poder abrirlo desde el panel
        }

        @Override public void ended(Rapida.Job j) {
            if (j.state == Rapida.CANCELLED || j.error == Rapida.E_CHANGED) deletePartial(j);
            save(j);
            if (j.state == Rapida.DONE && !j.folder) notifyDone(j);
        }
    }

    private static class Canal implements Rapida.Out {
        private final FileChannel ch;
        Canal(FileChannel ch) { this.ch = ch; }
        @Override public void write(ByteBuffer b, long pos) throws IOException {
            while (b.hasRemaining()) pos += ch.write(b, pos);
        }
        @Override public void close() { try { ch.close(); } catch (IOException ignored) { } }
    }

    // ------------------------------------------------------------------ Avisos

    private static NotificationManager notifications() {
        NotificationManager nm = (NotificationManager) app.getSystemService(NOTIFICATION_SERVICE);
        if (Build.VERSION.SDK_INT >= 26 && nm.getNotificationChannel(CHANNEL) == null) {
            NotificationChannel ch = new NotificationChannel(CHANNEL, Tr.t("Descargas"), NotificationManager.IMPORTANCE_LOW);
            ch.setShowBadge(false);
            nm.createNotificationChannel(ch);
        }
        return nm;
    }

    @SuppressWarnings("deprecation")
    private static Notification.Builder builder() {
        return Build.VERSION.SDK_INT >= 26 ? new Notification.Builder(app, CHANNEL) : new Notification.Builder(app);
    }

    private static void notifyDone(Rapida.Job j) {
        try {
            Notification.Builder b = builder().setSmallIcon(android.R.drawable.stat_sys_download_done)
                    .setContentTitle(j.name).setContentText(Tr.t("Descargado · ") + Descargas.size(j.total)).setAutoCancel(true);
            if (j.target.startsWith("content:")) {
                Intent i = new Intent(Intent.ACTION_VIEW).setDataAndType(Uri.parse(j.target), j.mime)
                        .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION | Intent.FLAG_ACTIVITY_NEW_TASK);
                b.setContentIntent(PendingIntent.getActivity(app, (int) (j.id - FIRST_ID), i, PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT));
            }
            notifications().notify(NOTIF + 1 + (int) ((j.id - FIRST_ID) % 500), b.build());
        } catch (Exception ignored) { }
    }

    // ------------------------------------------------------------------ Servicio

    private final Handler handler = new Handler(Looper.getMainLooper());
    private PowerManager.WakeLock wake;
    private WifiManager.WifiLock wifi;
    private int lastStart;
    private long lastDone = -1, lastTime;
    private double speed;

    private static boolean startService(Context c) {
        try {
            Intent i = new Intent(c, DescargaServicio.class);
            if (Build.VERSION.SDK_INT >= 26) c.startForegroundService(i); else c.startService(i);
            return true;
        } catch (Exception e) {
            return false; // Android 12+: con la app en segundo plano no siempre deja
        }
    }

    @Override public IBinder onBind(Intent i) { return null; }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        Tr.init(this);
        init(this);
        lastStart = startId;
        try {
            Notification n = progress();
            if (Build.VERSION.SDK_INT >= 29) startForeground(NOTIF, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC);
            else startForeground(NOTIF, n);
        } catch (Exception ignored) { } // sin aviso fijo, la descarga sigue mientras la app este abierta
        lock();
        handler.removeCallbacks(tick);
        handler.postDelayed(tick, 1000);
        return START_NOT_STICKY;
    }

    private final Runnable tick = new Runnable() {
        @Override public void run() {
            if (engine.idle()) {
                unlock();
                stopForeground(STOP_FOREGROUND_REMOVE);
                stopSelf(lastStart);
                return;
            }
            try { notifications().notify(NOTIF, progress()); } catch (Exception ignored) { }
            handler.postDelayed(this, 1000);
        }
    };

    private Notification progress() {
        List<Rapida.Job> act = new ArrayList<>();
        synchronized (DescargaServicio.class) {
            for (Rapida.Job j : jobs.values()) if (!j.ended()) act.add(j);
        }
        long done = 0, total = 0;
        boolean known = true;
        for (Rapida.Job j : act) {
            done += j.done();
            if (j.total >= 0) total += j.total; else known = false;
        }
        long now = SystemClock.elapsedRealtime();
        if (lastDone >= 0 && now > lastTime) {
            double inst = Math.max(0, done - lastDone) * 1000.0 / (now - lastTime);
            speed = speed <= 0 ? inst : speed * 0.7 + inst * 0.3;
        }
        lastDone = done;
        lastTime = now;
        String text = Descargas.size(done) + (known && total > 0 ? Tr.t(" de ") + Descargas.size(total) : "")
                + (speed >= 1 ? " · " + Descargas.size((long) speed) + "/s" : "");
        notifications();
        Intent open = new Intent(this, MainActivity.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        return builder().setSmallIcon(android.R.drawable.stat_sys_download)
                .setContentTitle(act.size() == 1 ? act.get(0).name : Tr.t("Descargando ") + act.size() + Tr.t(" archivos"))
                .setContentText(text)
                .setProgress(1000, known && total > 0 ? (int) (done * 1000 / total) : 0, !known)
                .setOngoing(true).setOnlyAlertOnce(true)
                .setContentIntent(PendingIntent.getActivity(this, 0, open, PendingIntent.FLAG_IMMUTABLE))
                .build();
    }

    @SuppressWarnings("deprecation")
    private void lock() {
        if (wake != null) return;
        try {
            wake = ((PowerManager) getSystemService(POWER_SERVICE)).newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "DrivePanel:descarga");
            wake.acquire(12 * 3600_000L);
        } catch (Exception ignored) { }
        try {
            wifi = ((WifiManager) getApplicationContext().getSystemService(WIFI_SERVICE)).createWifiLock(WifiManager.WIFI_MODE_FULL_HIGH_PERF, "DrivePanel:descarga");
            wifi.acquire();
        } catch (Exception ignored) { }
    }

    private void unlock() {
        try { if (wake != null && wake.isHeld()) wake.release(); } catch (Exception ignored) { }
        try { if (wifi != null && wifi.isHeld()) wifi.release(); } catch (Exception ignored) { }
        wake = null;
        wifi = null;
    }

    @Override
    public void onDestroy() {
        handler.removeCallbacks(tick);
        unlock();
        super.onDestroy();
    }
}
