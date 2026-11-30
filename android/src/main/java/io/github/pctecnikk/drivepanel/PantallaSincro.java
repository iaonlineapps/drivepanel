package io.github.pctecnikk.drivepanel;

import android.app.AlertDialog;
import android.content.DialogInterface;
import android.graphics.Color;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.os.Handler;
import android.os.Looper;
import android.text.InputType;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.Switch;
import android.widget.TextView;

import java.text.SimpleDateFormat;
import java.util.Date;
import java.util.List;
import java.util.Locale;

/**
 * Pantalla "Sincronizar carpetas": las carpetas de la tablet o del móvil que se suben solas a
 * DrivePanel, con su estado, y el botón para añadir otra.
 */
final class PantallaSincro {

    private static final int BLUE = 0xFF1A73E8, GREEN = 0xFF188038, ORANGE = 0xFFE37400, RED = 0xFFC5221F,
            TEXT = 0xFF1F1F1F, GREY = 0xFF5F6368, LINE = 0xFFE3E3E3, BG = 0xFFF8FAFD;

    private final MainActivity a;
    private final Handler ui = new Handler(Looper.getMainLooper());
    private View root;
    private LinearLayout list;
    private TextView device;
    private boolean alive;
    private String lastPaint = "";

    PantallaSincro(MainActivity a) { this.a = a; }

    View view() {
        if (root != null) return root;
        LinearLayout page = new LinearLayout(a);
        page.setOrientation(LinearLayout.VERTICAL);
        page.setBackgroundColor(BG);
        page.setClickable(true);

        LinearLayout bar = new LinearLayout(a);
        bar.setBackgroundColor(BLUE);
        bar.setGravity(Gravity.CENTER_VERTICAL);
        bar.setPadding(a.dp(4), 0, a.dp(16), 0);
        TextView back = new TextView(a);
        back.setText("←");
        back.setTextColor(Color.WHITE);
        back.setTextSize(24);
        back.setGravity(Gravity.CENTER);
        back.setOnClickListener(new View.OnClickListener() { @Override public void onClick(View v) { a.closeSincro(); } });
        bar.addView(back, new LinearLayout.LayoutParams(a.dp(48), a.dp(56)));
        TextView title = new TextView(a);
        title.setText(Tr.t("Sincronizar carpetas"));
        title.setTextColor(Color.WHITE);
        title.setTextSize(20);
        title.setTypeface(Typeface.DEFAULT_BOLD);
        bar.addView(title);
        page.addView(bar, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, a.dp(56)));

        ScrollView scroll = new ScrollView(a);
        LinearLayout col = new LinearLayout(a);
        col.setOrientation(LinearLayout.VERTICAL);
        col.setPadding(a.dp(16), a.dp(16), a.dp(16), a.dp(24));
        scroll.addView(col);
        page.addView(scroll, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, 0, 1));

        TextView intro = text(Tr.t("Elige carpetas de este dispositivo: todo lo que pongas o cambies en ellas se sube solo a DrivePanel. Si borras algo, va a la papelera de DrivePanel. Lo que hagas en la web no cambia nada aquí."), 14, GREY);
        col.addView(intro);
        device = text("", 14, TEXT);
        device.setPadding(0, a.dp(12), 0, 0);
        col.addView(device);

        list = new LinearLayout(a);
        list.setOrientation(LinearLayout.VERTICAL);
        col.addView(list);

        Button add = button(Tr.t("+ Añadir una carpeta"), true);
        add.setOnClickListener(new View.OnClickListener() { @Override public void onClick(View v) { a.pickSyncFolder(); } });
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, a.dp(48));
        lp.topMargin = a.dp(16);
        col.addView(add, lp);
        Button now = button(Tr.t("Sincronizar ahora"), false);
        now.setOnClickListener(new View.OnClickListener() { @Override public void onClick(View v) {
            SincroCarpetas.runNow(a);
            a.toast(Tr.t("Sincronizando…"));
        } });
        LinearLayout.LayoutParams lp2 = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, a.dp(48));
        lp2.topMargin = a.dp(10);
        col.addView(now, lp2);

        TextView note = text(Tr.t("Con la app cerrada, Android deja repasar las carpetas cada 15 minutos. Con «Sincronizar ahora» se sube al momento."), 12, GREY);
        note.setPadding(0, a.dp(16), 0, 0);
        col.addView(note);

        root = page;
        alive = true;
        tick.run();
        return root;
    }

    void stop() {
        alive = false;
        ui.removeCallbacks(tick);
    }

    void refresh() {
        lastPaint = "";
        paint();
    }

    private final Runnable tick = new Runnable() { @Override public void run() {
        if (!alive) return;
        paint();
        ui.postDelayed(this, 1500);
    } };

    private void paint() {
        String kind = SincroCarpetas.isTablet(a) ? Tr.t("Tablet") : Tr.t("Móvil");
        device.setText(kind + ": " + SincroCarpetas.deviceName(a));
        List<SincroCarpetas.Pair> pairs = SincroCarpetas.pairs(a);
        StringBuilder key = new StringBuilder(SincroCarpetas.current);
        for (SincroCarpetas.Pair p : pairs) key.append(p.id).append(p.state).append(p.detail).append(p.pending).append(p.files).append(p.deletes).append(p.last).append(p.remote);
        if (key.toString().equals(lastPaint)) return;
        lastPaint = key.toString();
        list.removeAllViews();
        if (pairs.isEmpty()) {
            TextView none = text(Tr.t("Todavía no has elegido ninguna carpeta."), 14, GREY);
            none.setPadding(0, a.dp(16), 0, 0);
            list.addView(none);
            return;
        }
        for (final SincroCarpetas.Pair p : pairs) list.addView(card(p));
    }

    private View card(final SincroCarpetas.Pair p) {
        LinearLayout c = new LinearLayout(a);
        c.setOrientation(LinearLayout.VERTICAL);
        GradientDrawable bg = new GradientDrawable();
        bg.setColor(Color.WHITE);
        bg.setCornerRadius(a.dp(16));
        bg.setStroke(a.dp(1), LINE);
        c.setBackground(bg);
        c.setPadding(a.dp(16), a.dp(14), a.dp(16), a.dp(10));
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lp.topMargin = a.dp(12);
        c.setLayoutParams(lp);

        TextView name = text("📁 " + p.name, 16, TEXT);
        name.setTypeface(Typeface.DEFAULT_BOLD);
        c.addView(name);
        TextView dest = text("→ " + Tr.t("Mi unidad") + " / " + p.remote, 13, GREY);
        c.addView(dest);

        int color = GREY;
        String line;
        switch (p.state) {
            case "ok":
                color = GREEN;
                line = Tr.t("Al día") + " · " + p.files + Tr.t(" archivos") + (p.last > 0 ? " · " + new SimpleDateFormat("HH:mm", Locale.getDefault()).format(new Date(p.last)) : "");
                break;
            case "busy":
                color = BLUE;
                line = p.detail.isEmpty() ? Tr.t("Sincronizando…") : (p.pending > 0 && SincroCarpetas.running ? Tr.t("Subiendo ") + p.detail + " · " + p.pending + Tr.t(" pendientes") : p.detail);
                break;
            case "confirm":
                color = ORANGE;
                line = Tr.t("Has borrado muchos archivos de una vez (") + p.confirm + Tr.t("). ¿Los mando también a la papelera de DrivePanel?");
                break;
            case "offline":
                color = ORANGE;
                line = p.detail;
                break;
            case "waiting":
                line = Tr.t("Esperando a la primera sincronización…");
                break;
            default:
                color = RED;
                line = p.detail;
        }
        TextView st = text("● " + line, 14, color);
        st.setPadding(0, a.dp(8), 0, 0);
        c.addView(st);

        if ("confirm".equals(p.state)) {
            LinearLayout row = new LinearLayout(a);
            Button yes = button(Tr.t("Sí, a la papelera"), true), no = button(Tr.t("No, dejarlos"), false);
            yes.setOnClickListener(new View.OnClickListener() { @Override public void onClick(View v) { answer(p.id, "yes"); } });
            no.setOnClickListener(new View.OnClickListener() { @Override public void onClick(View v) { answer(p.id, "no"); } });
            LinearLayout.LayoutParams bl = new LinearLayout.LayoutParams(0, a.dp(42), 1);
            bl.rightMargin = a.dp(8);
            row.addView(yes, bl);
            row.addView(no, new LinearLayout.LayoutParams(0, a.dp(42), 1));
            row.setPadding(0, a.dp(8), 0, 0);
            c.addView(row);
        }

        Switch del = new Switch(a);
        del.setText(Tr.t("Mandar a la papelera lo que borro"));
        del.setTextSize(14);
        del.setTextColor(TEXT);
        del.setChecked(p.deletes);
        del.setPadding(0, a.dp(8), 0, a.dp(4));
        del.setOnCheckedChangeListener(new android.widget.CompoundButton.OnCheckedChangeListener() {
            @Override public void onCheckedChanged(android.widget.CompoundButton b, boolean on) { SincroCarpetas.setDeletes(a, p.id, on); }
        });
        c.addView(del);

        LinearLayout row = new LinearLayout(a);
        Button rename = button(Tr.t("Cambiar destino"), false), remove = button(Tr.t("Quitar"), false);
        remove.setTextColor(RED);
        rename.setOnClickListener(new View.OnClickListener() { @Override public void onClick(View v) { changeRemote(p); } });
        remove.setOnClickListener(new View.OnClickListener() { @Override public void onClick(View v) {
            new AlertDialog.Builder(a)
                    .setMessage(Tr.t("¿Dejar de sincronizar esta carpeta? No se borra nada, ni aquí ni en DrivePanel."))
                    .setPositiveButton(Tr.t("Quitar"), new DialogInterface.OnClickListener() { @Override public void onClick(DialogInterface d, int w) {
                        SincroCarpetas.remove(a, p.id);
                        SincroCarpetas.runNow(a); // para que la web lo sepa
                        refresh();
                    } })
                    .setNegativeButton(Tr.t("Cancelar"), null)
                    .show();
        } });
        LinearLayout.LayoutParams bl = new LinearLayout.LayoutParams(0, a.dp(40), 1);
        bl.rightMargin = a.dp(8);
        row.addView(rename, bl);
        row.addView(remove, new LinearLayout.LayoutParams(0, a.dp(40), 1));
        row.setPadding(0, a.dp(4), 0, 0);
        c.addView(row);
        return c;
    }

    private void answer(String id, String ans) {
        SincroCarpetas.CONFIRM.put(id, ans);
        SincroCarpetas.runNow(a);
        refresh();
    }

    private void changeRemote(final SincroCarpetas.Pair p) {
        final EditText in = new EditText(a);
        in.setInputType(InputType.TYPE_CLASS_TEXT);
        in.setText(p.remote);
        in.setSelection(p.remote.length());
        LinearLayout box = new LinearLayout(a);
        box.setPadding(a.dp(20), a.dp(8), a.dp(20), 0);
        box.addView(in, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        new AlertDialog.Builder(a)
                .setTitle(Tr.t("Dónde se guarda en DrivePanel (dentro de «Mi unidad»)"))
                .setView(box)
                .setPositiveButton(Tr.t("Guardar"), new DialogInterface.OnClickListener() { @Override public void onClick(DialogInterface d, int w) {
                    StringBuilder r = new StringBuilder();
                    for (String part : in.getText().toString().replace('\\', '/').split("/")) {
                        String s = part.trim();
                        if (s.isEmpty() || s.equals(".") || s.equals("..")) continue;
                        if (r.length() > 0) r.append('/');
                        r.append(SincroCarpetas.clean(s));
                    }
                    if (r.length() == 0) return;
                    List<SincroCarpetas.Pair> all = SincroCarpetas.pairs(a);
                    for (SincroCarpetas.Pair x : all) if (x.id.equals(p.id)) x.remote = r.toString();
                    SincroCarpetas.savePairs(a, all);
                    SincroCarpetas.reportSoon = true;
                    SincroCarpetas.runNow(a);
                    refresh();
                } })
                .setNegativeButton(Tr.t("Cancelar"), null)
                .show();
    }

    private TextView text(String s, int size, int color) {
        TextView t = new TextView(a);
        t.setText(s);
        t.setTextSize(size);
        t.setTextColor(color);
        return t;
    }

    private Button button(String s, boolean primary) {
        Button b = new Button(a);
        b.setText(s);
        b.setAllCaps(false);
        b.setTextSize(15);
        GradientDrawable bg = new GradientDrawable();
        bg.setCornerRadius(a.dp(24));
        if (primary) {
            bg.setColor(BLUE);
            b.setTextColor(Color.WHITE);
        } else {
            bg.setColor(Color.WHITE);
            bg.setStroke(a.dp(1), LINE);
            b.setTextColor(BLUE);
        }
        b.setBackground(bg);
        return b;
    }
}
