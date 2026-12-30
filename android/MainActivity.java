package io.github.akruglikov.m40local;

import android.app.Activity;
import android.content.SharedPreferences;
import android.net.*;
import android.os.Bundle;
import android.os.Handler;
import android.security.keystore.KeyGenParameterSpec;
import android.security.keystore.KeyProperties;
import android.util.Base64;
import android.view.Gravity;
import android.webkit.*;
import android.widget.FrameLayout;
import android.widget.TextView;
import java.io.*;
import java.net.Inet4Address;
import java.nio.charset.StandardCharsets;
import java.security.KeyStore;
import java.security.SecureRandom;
import java.util.Arrays;
import java.util.concurrent.*;
import javax.crypto.*;
import javax.crypto.spec.GCMParameterSpec;

public class MainActivity extends Activity {
    private static final String ALIAS = "m40-local";
    private static final ExecutorService worker = Executors.newSingleThreadExecutor();
    private final Handler ui = new Handler(android.os.Looper.getMainLooper());
    private ConnectivityManager networks;
    private FrameLayout frame;
    private WebView page;
    private Process process;
    private boolean started;
    private String wifi;
    private int generation;

    private final Runnable refresh = () -> {
        if (!started) return;
        String current = wifiAddress();
        if (current.equals(wifi)) return;
        wifi = current;
        stopEngine();
        int id = generation;
        message("Открываю M40 Local…");
        worker.execute(() -> launch(current, id));
    };
    private final ConnectivityManager.NetworkCallback callback = new ConnectivityManager.NetworkCallback() {
        private void changed() {
            ui.removeCallbacks(refresh);
            ui.postDelayed(refresh, 500);
        }
        @Override public void onAvailable(Network n) { changed(); }
        @Override public void onLinkPropertiesChanged(Network n, LinkProperties p) { changed(); }
        @Override public void onLost(Network n) { changed(); }
    };

    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        networks = getSystemService(ConnectivityManager.class);
        frame = new FrameLayout(this);
        frame.setOnApplyWindowInsetsListener((v, i) -> {
            v.setPadding(i.getSystemWindowInsetLeft(), i.getSystemWindowInsetTop(),
                         i.getSystemWindowInsetRight(), i.getSystemWindowInsetBottom());
            return i.consumeSystemWindowInsets();
        });
        setContentView(frame);
    }
    @Override public void onStart() {
        super.onStart();
        started = true;
        networks.registerNetworkCallback(new NetworkRequest.Builder()
             .addTransportType(NetworkCapabilities.TRANSPORT_WIFI).build(), callback);
        refresh.run();
    }
    @Override public void onStop() {
        started = false;
        networks.unregisterNetworkCallback(callback);
        ui.removeCallbacks(refresh);
        wifi = null;
        stopEngine();
        super.onStop();
    }
    private String wifiAddress() {
        for (Network n : networks.getAllNetworks()) {
            NetworkCapabilities caps = networks.getNetworkCapabilities(n);
            if (caps == null || !caps.hasTransport(NetworkCapabilities.TRANSPORT_WIFI)
                    || !caps.hasCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN)) continue;
            LinkProperties lp = networks.getLinkProperties(n);
            if (lp == null) continue;
            for (LinkAddress a : lp.getLinkAddresses()) {
                if (a.getAddress() instanceof Inet4Address && a.getAddress().isSiteLocalAddress()
                        && a.getPrefixLength() >= 8 && a.getPrefixLength() <= 30)
                    return a.getAddress().getHostAddress()+"/"+a.getPrefixLength();
            }
        }
        return "";
    }
    private byte[] dataKey() throws Exception {
        SharedPreferences prefs = getSharedPreferences(ALIAS, MODE_PRIVATE);
        KeyStore ks = KeyStore.getInstance("AndroidKeyStore");
        ks.load(null);
        String saved = prefs.getString("wrapped", null);
        Cipher cipher = Cipher.getInstance("AES/GCM/NoPadding");
        if (saved != null) {
            byte[] data = Base64.decode(saved, Base64.NO_WRAP);
            cipher.init(Cipher.DECRYPT_MODE, ks.getKey(ALIAS, null),
                    new GCMParameterSpec(128, Arrays.copyOf(data, 12)));
            return cipher.doFinal(data, 12, data.length - 12);
        }
        KeyGenerator gen = KeyGenerator.getInstance("AES", "AndroidKeyStore");
        gen.init(new KeyGenParameterSpec.Builder(ALIAS, KeyProperties.PURPOSE_ENCRYPT | KeyProperties.PURPOSE_DECRYPT)
                .setKeySize(256).setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE).build());
        cipher.init(Cipher.ENCRYPT_MODE, gen.generateKey());
        byte[] key = new byte[32];
        new SecureRandom().nextBytes(key);
        ByteArrayOutputStream data = new ByteArrayOutputStream();
        data.write(cipher.getIV());
        data.write(cipher.doFinal(key));
        if (!prefs.edit().putString("wrapped", Base64.encodeToString(data.toByteArray(), Base64.NO_WRAP)).commit())
            throw new IOException();
        return key;
    }
    private void launch(String cidr, int id) {
        try {
            byte[] key = dataKey();
            File exe = new File(getApplicationInfo().nativeLibraryDir, "libm40.so");
            ProcessBuilder builder = new ProcessBuilder(exe.getAbsolutePath(), "-phone",
                    "-listen", "127.0.0.1:0", "-data", getNoBackupFilesDir().getAbsolutePath(), "-wifi", cidr);
            builder.environment().put("TMPDIR", getCacheDir().getAbsolutePath());
            Process p = builder.redirectErrorStream(true).start();
            process = p;
            OutputStream pipe = p.getOutputStream();
            pipe.write(Base64.encode(key, Base64.URL_SAFE | Base64.NO_PADDING | Base64.NO_WRAP));
            pipe.write(10);
            pipe.flush();
            Arrays.fill(key, (byte)0);
            BufferedReader lines = new BufferedReader(new InputStreamReader(p.getInputStream(), StandardCharsets.UTF_8));
            String line;
            while ((line = lines.readLine()) != null) {
                if (line.startsWith("M40_URL http://127.0.0.1:")) {
                    String url = line.substring(8);
                    ui.post(() -> { if (id == generation) open(url); });
                    return;
                }
            }
            throw new IOException();
        } catch (Exception e) {
            ui.post(() -> {
                if (id == generation) message("Не удалось запустить M40 Local. Нажмите, чтобы повторить.");
            });
        }
    }
    private void stopEngine() {
        generation++;
        frame.removeAllViews();
        if (page != null) {
            page.stopLoading();
            page.destroy();
            page = null;
        }
        worker.execute(() -> {
            Process p = process;
            process = null;
            if (p == null) return;
            try {
                p.getOutputStream().close();
                if (!p.waitFor(12, TimeUnit.SECONDS)) p.destroyForcibly();
            } catch (Exception e) { p.destroyForcibly(); }
        });
    }
    private void message(String s) {
        frame.removeAllViews();
        TextView text = new TextView(this);
        text.setGravity(Gravity.CENTER);
        text.setText(s);
        text.setPadding(48, 48, 48, 48);
        text.setOnClickListener(v -> { wifi = null; refresh.run(); });
        frame.addView(text);
    }
    private void open(String url) {
        final String authority = Uri.parse(url).getEncodedAuthority();
        frame.removeAllViews();
        page = new WebView(this);
        WebSettings prefs = page.getSettings();
        prefs.setJavaScriptEnabled(true);
        prefs.setDomStorageEnabled(true);
        prefs.setAllowFileAccess(false);
        prefs.setAllowContentAccess(false);
        prefs.setGeolocationEnabled(false);
        page.setImportantForAutofill(WebView.IMPORTANT_FOR_AUTOFILL_NO_EXCLUDE_DESCENDANTS);
        page.setWebChromeClient(new WebChromeClient());
        page.setWebViewClient(new WebViewClient() {
            private boolean local(Uri u) {
                return "http".equals(u.getScheme()) && authority.equals(u.getEncodedAuthority());
            }
            @Override public boolean shouldOverrideUrlLoading(WebView v, WebResourceRequest r) {
                return !local(r.getUrl());
            }
            @Override public WebResourceResponse shouldInterceptRequest(WebView v, WebResourceRequest r) {
                if (local(r.getUrl())) return null;
                return new WebResourceResponse("text/plain", "UTF-8", new ByteArrayInputStream(new byte[0]));
            }
        });
        frame.addView(page);
        page.loadUrl(url);
    }
}
