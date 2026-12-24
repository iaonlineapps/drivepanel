package io.github.pctecnikk.drivepanel;

import java.io.IOException;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.ByteBuffer;
import java.util.ArrayList;
import java.util.BitSet;
import java.util.List;

/**
 * Motor de descargas rapidas: baja cada archivo por trozos con varias conexiones a la vez.
 * Por internet (5G, tunel de Pangolin...) una sola conexion se queda muy por debajo de lo que
 * da la linea, porque cada paquete perdido la frena; con varias se suma la velocidad de todas.
 * Si una se corta, sigue por el byte donde iba, sin empezar el archivo de nuevo.
 *
 * Usa HttpURLConnection a proposito: en Android habla HTTP/1.1, asi que cada peticion a la vez
 * es una conexion distinta (con HTTP/2 irian todas por la misma y no se ganaria nada).
 *
 * No depende de Android: guardar el archivo y los avisos los pone DescargaServicio (Host).
 */
final class Rapida {

    static final int CONNECTIONS = 6;
    static final int PIECE = 8 * 1024 * 1024;

    static final int WAITING = 0, RUNNING = 1, DONE = 2, FAILED = 3, CANCELLED = 4;
    // Mismos numeros que DownloadManager.ERROR_*, para reutilizar sus textos
    static final int E_FILE = 1001, E_DATA = 1004, E_SPACE = 1006, E_CHANGED = 1008;

    /** Tiempo sin recibir nada antes de darla por fallida (mientras tanto reintenta sola). */
    static long giveUpMs = 10 * 60_000L;
    static int readTimeoutMs = 30_000;

    interface Out {
        void write(ByteBuffer b, long pos) throws IOException;
        void close();
    }

    interface Host {
        /** Abre (o crea) el archivo de destino. */
        Out open(Job j) throws IOException;
        /** Ha terminado un trozo o han cambiado los datos: guardar para poder seguir otro dia. */
        void save(Job j);
        /** Todo bajado: dejar el archivo visible. */
        void complete(Job j) throws IOException;
        /** Ha terminado, bien, mal o cancelada (y ya nadie escribe en el archivo). */
        void ended(Job j);
    }

    static final class Job {
        final long id;
        volatile String url;
        String cookie, userAgent;
        // Datos de quien guarda el archivo (nombre, tipo, donde esta)
        String name, rel, mime, target;
        boolean folder;

        volatile long total = -1;
        String tag;                 // ETag: para no mezclar dos versiones del archivo
        BitSet ready = new BitSet(); // trozos bajados
        volatile int state = WAITING;
        volatile int error;
        volatile long lastData;     // cuando llegaron los ultimos bytes (System.nanoTime en ms)
        volatile boolean retrying;
        /** Ya cerrado y guardado del todo (hasta entonces sigue "en marcha" para el panel). */
        volatile boolean closed;

        private final BitSet taken = new BitSet();
        private long[] got;         // bytes de cada trozo
        private boolean probing, single;
        private int redirects, active;
        private Out out;

        Job(long id, String url) { this.id = id; this.url = url; }

        int pieces() { return (int) ((total + PIECE - 1) / PIECE); }
        long length(int i) { return Math.min(PIECE, total - (long) i * PIECE); }

        synchronized long done() {
            if (got == null) {
                long n = 0;
                if (total > 0) for (int i = ready.nextSetBit(0); i >= 0; i = ready.nextSetBit(i + 1)) n += length(i);
                return n;
            }
            long n = 0;
            for (long g : got) n += g;
            return n;
        }

        boolean ended() { return state >= DONE; }
    }

    private static final class Http extends IOException {
        final int code;
        Http(int code) { super("HTTP " + code); this.code = code; }
    }
    private static final class Changed extends IOException { }
    /** Error al guardar en el dispositivo (no de la red): no vale la pena reintentar. */
    private static final class Disk extends IOException {
        Disk(Throwable t) { super(String.valueOf(t.getMessage()), t); }
    }

    private final Host host;
    private final List<Job> jobs = new ArrayList<>();
    private int next, threads;

    Rapida(Host host) { this.host = host; }

    private static long now() { return System.nanoTime() / 1_000_000L; }

    synchronized void add(Job j) {
        j.state = WAITING;
        j.error = 0;
        j.retrying = false;
        j.closed = false;
        j.lastData = now();
        j.probing = false;
        j.redirects = 0;
        j.taken.clear();
        j.taken.or(j.ready);
        if (j.total > 0) prepare(j);
        jobs.add(j);
        while (threads < CONNECTIONS) {
            threads++;
            new Thread(new Runnable() { @Override public void run() { work(); } }, "descarga-rapida").start();
        }
        notifyAll();
    }

    private static void prepare(Job j) {
        long[] g = new long[j.pieces()];
        for (int i = 0; i < g.length; i++) if (j.ready.get(i)) g[i] = j.length(i);
        synchronized (j) { j.got = g; }
    }

    synchronized void cancel(Job j) {
        if (j.ended()) return;
        end(j, CANCELLED, 0);
    }

    synchronized boolean owns(Job j) { return jobs.contains(j); }

    synchronized boolean idle() { return jobs.isEmpty(); }

    /** Marca el final. El archivo se cierra cuando la ultima conexion lo suelta. */
    private void end(Job j, int state, int error) {
        if (j.ended()) return;
        j.error = error;
        j.state = state;
        if (j.active == 0) release(j);
        notifyAll();
    }

    private void release(Job j) {
        if (!jobs.remove(j)) return;
        if (j.out != null) {
            try { j.out.close(); } catch (RuntimeException ignored) { }
            j.out = null;
        }
        if (j.state == DONE) {
            try { host.complete(j); } catch (IOException e) { j.error = E_FILE; j.state = FAILED; }
        }
        j.closed = true;
        host.ended(j);
    }

    // ------------------------------------------------------------------ Conexiones

    private void work() {
        byte[] buf = new byte[128 * 1024];
        while (true) {
            Job j = null;
            int piece = -1;
            synchronized (this) {
                while (true) {
                    if (jobs.isEmpty()) { threads--; return; }
                    // por turnos entre los archivos que se estan bajando
                    for (int k = 0; k < jobs.size() && j == null; k++) {
                        Job c = jobs.get((next + k) % jobs.size());
                        int p = pick(c);
                        if (p >= 0) { j = c; piece = p; next = (next + k + 1) % jobs.size(); }
                    }
                    if (j != null) break;
                    try { wait(); } catch (InterruptedException ignored) { }
                }
                j.active++;
                j.state = RUNNING;
            }
            try {
                download(j, piece, buf);
            } finally {
                synchronized (this) {
                    j.active--;
                    if (j.ended() && j.active == 0) release(j);
                    notifyAll();
                }
            }
        }
    }

    /** Siguiente trozo libre, o -1. Hasta saber el tamano solo hay una conexion (la del trozo 0). */
    private static int pick(Job j) {
        if (j.ended() || j.single) return -1;
        if (j.total < 0) {
            if (j.probing) return -1;
            j.probing = true;
            return 0;
        }
        int p = j.taken.nextClearBit(0);
        if (p >= j.pieces()) return -1;
        j.taken.set(p);
        return p;
    }

    private void download(Job j, int piece, byte[] buf) {
        int fails = 0;
        while (!j.ended()) {
            long before = j.lastData;
            try {
                fetch(j, piece, buf);
                return;
            } catch (Http e) {
                // 408/429 y 5xx: el tunel o el servidor estan reiniciandose; lo demas no se arregla solo
                if (e.code < 500 && e.code != 408 && e.code != 429) { fail(j, e.code); return; }
            } catch (Changed e) {
                synchronized (this) {
                    if (!j.ended()) {
                        synchronized (j) { j.got = null; }
                        j.ready.clear();
                        j.total = -1;
                        j.tag = null;
                        end(j, FAILED, E_CHANGED);
                    }
                }
                return;
            } catch (Disk e) {
                String m = String.valueOf(e.getMessage());
                fail(j, m.contains("ENOSPC") || m.contains("No space") ? E_SPACE : E_FILE);
                return;
            } catch (IOException e) {
                // conexion cortada: se sigue abajo
            } catch (RuntimeException e) {
                fail(j, E_DATA);
                return;
            }
            fails = j.lastData != before ? 1 : fails + 1;
            j.retrying = true;
            if (now() - j.lastData > giveUpMs) { fail(j, E_DATA); return; }
            long until = now() + Math.min(15_000L, 500L << Math.min(fails, 5));
            synchronized (this) {
                while (!j.ended() && now() < until) {
                    try { wait(Math.max(1, until - now())); } catch (InterruptedException ignored) { }
                }
            }
        }
    }

    private synchronized void fail(Job j, int error) { end(j, FAILED, error); }

    /** Pide lo que falta del trozo y lo guarda. Vuelve al terminarlo; si se corta, IOException. */
    private void fetch(Job j, int piece, byte[] buf) throws IOException {
        long start = (long) piece * PIECE;
        boolean known = j.total >= 0;
        long have = known ? j.got[piece] : 0;
        long last = known ? start + j.length(piece) - 1 : PIECE - 1;
        HttpURLConnection h = (HttpURLConnection) new URL(j.url).openConnection();
        boolean clean = false;
        try {
            h.setInstanceFollowRedirects(false);
            h.setUseCaches(false);
            h.setConnectTimeout(15_000);
            h.setReadTimeout(readTimeoutMs);
            h.setRequestProperty("Accept-Encoding", "identity");
            h.setRequestProperty("Range", "bytes=" + (start + have) + "-" + last);
            if (known && j.tag != null) h.setRequestProperty("If-Range", j.tag);
            if (j.cookie != null) h.setRequestProperty("Cookie", j.cookie);
            if (j.userAgent != null && !j.userAgent.isEmpty()) h.setRequestProperty("User-Agent", j.userAgent);
            int code = h.getResponseCode();
            if (code >= 300 && code < 400) { redirect(j, h.getHeaderField("Location")); throw new IOException("redirect"); }
            if (code == 416 && !known) { begin(j, 0, null, false); clean = true; return; } // archivo vacio
            if (code == 416) throw new Changed();
            if (code == 200 && known) throw new Changed();
            if (code != 200 && code != 206) throw new Http(code);

            if (!known) {
                long total;
                if (code == 206) {
                    String cr = h.getHeaderField("Content-Range"); // bytes 0-8388607/123456789
                    try { total = Long.parseLong(cr.substring(cr.lastIndexOf('/') + 1).trim()); }
                    catch (RuntimeException e) { throw new Http(501); }
                } else {
                    total = h.getHeaderFieldLong("Content-Length", -1); // servidor sin trozos: una sola conexion
                }
                begin(j, total, h.getHeaderField("ETag"), code == 200);
            }
            InputStream in = h.getInputStream();
            if (j.single) { readAll(j, in, buf); clean = true; return; }

            long len = j.length(piece);
            while (have < len) {
                if (j.ended()) return;
                int n = in.read(buf, 0, (int) Math.min(buf.length, len - have));
                if (n < 0) throw new IOException("cortado");
                write(j, buf, n, start + have);
                have += n;
                synchronized (j) { j.got[piece] = have; }
                j.lastData = now();
                j.retrying = false;
            }
            clean = in.read() < 0; // leido entero: la conexion se reutiliza para el siguiente trozo
            finished(j, piece);
        } finally {
            if (!clean) h.disconnect();
        }
    }

    /** Ya se sabe el tamano: se abre el archivo y entran las demas conexiones. */
    private synchronized void begin(Job j, long total, String tag, boolean single) throws IOException {
        if (j.ended()) throw new IOException("cancelada");
        j.tag = tag != null && !tag.startsWith("W/") ? tag : null;
        j.single = single;
        if (total == 0) { open(j); j.total = 0; end(j, DONE, 0); return; }
        if (single) {
            synchronized (j) { j.got = new long[1]; }
            j.total = total;
        } else {
            j.total = total;
            j.taken.set(0);
            prepare(j);
        }
        host.save(j);
        notifyAll();
    }

    private void readAll(Job j, InputStream in, byte[] buf) throws IOException {
        long pos = 0;
        int n;
        try {
            while ((n = in.read(buf)) >= 0) {
                if (j.ended()) return;
                write(j, buf, n, pos);
                pos += n;
                synchronized (j) { j.got[0] = pos; }
                j.lastData = now();
                j.retrying = false;
            }
            if (j.total >= 0 && pos != j.total) throw new IOException("cortado");
        } catch (Disk e) {
            throw e;
        } catch (IOException e) {
            // sin trozos no se puede seguir por donde iba: vuelta a empezar
            synchronized (this) { j.total = -1; j.single = false; j.probing = true; synchronized (j) { j.got = null; } }
            throw e;
        }
        synchronized (this) { j.total = pos; end(j, DONE, 0); }
    }

    private void write(Job j, byte[] buf, int n, long pos) throws IOException {
        Out o;
        synchronized (this) {
            if (j.ended()) return;
            o = open(j);
        }
        try { o.write(ByteBuffer.wrap(buf, 0, n), pos); }
        catch (IOException | RuntimeException e) { throw new Disk(e); }
    }

    private Out open(Job j) throws IOException {
        if (j.out == null) {
            try { j.out = host.open(j); }
            catch (IOException | RuntimeException e) { throw new Disk(e); }
        }
        return j.out;
    }

    private synchronized void finished(Job j, int piece) {
        if (j.ended()) return;
        j.ready.set(piece);
        if (j.ready.cardinality() == j.pieces()) end(j, DONE, 0);
        else host.save(j);
    }

    /** http -> https en el mismo servidor. A otro sitio no se va: se mandaria la sesion. */
    private synchronized void redirect(Job j, String location) throws IOException {
        URL from = new URL(j.url);
        URL to = location == null ? from : new URL(from, location);
        if (++j.redirects > CONNECTIONS + 4) throw new Http(400);
        if (!to.getHost().equalsIgnoreCase(from.getHost()) || (from.getProtocol().equals("https") && !to.getProtocol().equals("https"))) throw new Http(401);
        j.url = to.toString();
    }
}
