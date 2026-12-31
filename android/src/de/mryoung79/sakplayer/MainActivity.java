package de.mryoung79.sakplayer;

import android.app.Activity;
import android.content.Intent;
import android.content.res.Configuration;
import android.os.Build;
import android.net.Uri;
import android.os.Bundle;
import android.util.Log;
import android.view.View;
import android.view.ViewGroup;
import android.view.WindowInsets;
import android.view.WindowManager;
import android.webkit.ConsoleMessage;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;

import java.io.ByteArrayInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.util.HashMap;
import java.util.Locale;
import java.util.Map;

/**
 * SAKplayer — Swiss Army Knife player, Android shell.
 *
 * The whole app (index.html, music/, plugins/) is embedded under assets/web and
 * served to the WebView from a synthetic http://127.0.0.1:47821 origin through
 * shouldInterceptRequest(). No socket is bound and no data leaves the device.
 * The synthetic origin is used (instead of file:// or a data: URL) so that
 * IndexedDB, WebAssembly, AudioWorklet and module workers all get a real origin.
 * Responses carry COOP/COEP/CORP so window.crossOriginIsolated can be true and
 * the threaded libopenmpt core keeps SharedArrayBuffer; if the WebView ignores
 * those headers the app falls back to the single-threaded WASM path on its own.
 */
public class MainActivity extends Activity {

    private static final String TAG = "SAKplayer";
    private static final String SCHEME = "http";
    private static final String HOST = "127.0.0.1";
    private static final int PORT = 47821;
    private static final String ORIGIN = SCHEME + "://" + HOST + ":" + PORT;
    private static final int PICK_FILES = 1001;

    private WebView web;
    private ValueCallback<Uri[]> pendingFiles;

    @Override
    protected void onCreate(Bundle state) {
        super.onCreate(state);
        WebView.setWebContentsDebuggingEnabled(true);

        web = new WebView(this);
        WebSettings s = web.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setDatabaseEnabled(true);
        s.setAllowFileAccess(false);
        s.setAllowContentAccess(true);
        s.setMediaPlaybackRequiresUserGesture(false);
        s.setSupportZoom(false);
        s.setBuiltInZoomControls(false);
        s.setDisplayZoomControls(false);
        s.setUseWideViewPort(true);
        s.setLoadWithOverviewMode(false);
        s.setTextZoom(100);
        s.setCacheMode(WebSettings.LOAD_DEFAULT);
        s.setMixedContentMode(WebSettings.MIXED_CONTENT_ALWAYS_ALLOW);

        web.setBackgroundColor(0xFF0A0C16);
        web.setOverScrollMode(WebView.OVER_SCROLL_NEVER);
        web.setLayoutParams(new ViewGroup.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
        web.setWebViewClient(new LocalClient());
        web.setWebChromeClient(new Chrome());

        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        setContentView(web);

        // targetSdk 35 means Android 15 draws edge-to-edge, so the WebView has to
        // be inset by the status/navigation bars itself or the top bar hides
        // behind the clock. The app's own env(safe-area-inset-*) rules then stay
        // at 0 and nothing is padded twice.
        if (Build.VERSION.SDK_INT >= 21) {
            web.setOnApplyWindowInsetsListener(new View.OnApplyWindowInsetsListener() {
                @Override
                public WindowInsets onApplyWindowInsets(View v, WindowInsets insets) {
                    v.setPadding(insets.getSystemWindowInsetLeft(),
                            insets.getSystemWindowInsetTop(),
                            insets.getSystemWindowInsetRight(),
                            insets.getSystemWindowInsetBottom());
                    return insets;
                }
            });
        }

        if (state != null) {
            web.restoreState(state);
        } else {
            web.loadUrl(ORIGIN + "/");
        }
    }

    @Override
    protected void onSaveInstanceState(Bundle out) {
        super.onSaveInstanceState(out);
        web.saveState(out);
    }

    // ---------------------------------------------------------------- serving

    private class LocalClient extends WebViewClient {

        @Override
        public WebResourceResponse shouldInterceptRequest(WebView view, WebResourceRequest req) {
            Uri u = req.getUrl();
            if (u == null || !SCHEME.equals(u.getScheme())
                    || !HOST.equals(u.getHost()) || u.getPort() != PORT) {
                return null;
            }
            String path = u.getEncodedPath();
            if (path == null || path.isEmpty() || "/".equals(path)) {
                path = "/index.html";
            } else if (path.endsWith("/")) {
                path = path + "index.html";
            }
            path = Uri.decode(path);

            InputStream in;
            try {
                in = getAssets().open("web" + path);
            } catch (IOException e) {
                Log.w(TAG, "missing asset: " + path);
                return new WebResourceResponse("text/plain", "utf-8", 404, "Not Found",
                        null, new ByteArrayInputStream(new byte[0]));
            }
            Map<String, String> h = new HashMap<>();
            h.put("Cross-Origin-Opener-Policy", "same-origin");
            h.put("Cross-Origin-Embedder-Policy", "require-corp");
            h.put("Cross-Origin-Resource-Policy", "cross-origin");
            h.put("Access-Control-Allow-Origin", "*");
            h.put("Cache-Control", "no-cache");
            return new WebResourceResponse(mimeFor(path), null, 200, "OK", h, in);
        }

        @Override
        public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest req) {
            Uri u = req.getUrl();
            if (u == null) return false;
            if (SCHEME.equals(u.getScheme()) && HOST.equals(u.getHost()) && u.getPort() == PORT) {
                return false;
            }
            // Anything that is not ours opens outside the player.
            try {
                startActivity(new Intent(Intent.ACTION_VIEW, u));
            } catch (Exception ignored) {
                Log.w(TAG, "cannot open externally: " + u);
            }
            return true;
        }

        @Override
        public void onPageFinished(WebView view, String url) {
            Log.i(TAG, "page finished: " + url);
            view.evaluateJavascript(
                    "(function(){try{return JSON.stringify({title:document.title," +
                    "chips:document.querySelectorAll('#demoChips .demo-chip').length," +
                    "coi:!!window.crossOriginIsolated,sab:typeof SharedArrayBuffer," +
                    "sw:document.documentElement.scrollWidth,iw:window.innerWidth});}" +
                    "catch(e){return 'ERR '+e;}})()",
                    new ValueCallback<String>() {
                        @Override
                        public void onReceiveValue(String value) {
                            Log.i(TAG, "STATE " + value);
                        }
                    });
        }
    }

    private static String mimeFor(String path) {
        String p = path.toLowerCase(Locale.ROOT);
        if (p.endsWith(".html") || p.endsWith(".htm")) return "text/html";
        if (p.endsWith(".js") || p.endsWith(".mjs")) return "text/javascript";
        if (p.endsWith(".css")) return "text/css";
        if (p.endsWith(".json") || p.endsWith(".webmanifest")) return "application/json";
        if (p.endsWith(".wasm")) return "application/wasm";
        if (p.endsWith(".png")) return "image/png";
        if (p.endsWith(".jpg") || p.endsWith(".jpeg")) return "image/jpeg";
        if (p.endsWith(".svg")) return "image/svg+xml";
        if (p.endsWith(".ico")) return "image/x-icon";
        if (p.endsWith(".woff2")) return "font/woff2";
        if (p.endsWith(".txt") || p.endsWith(".md")) return "text/plain";
        return "application/octet-stream";
    }

    // ------------------------------------------------------- file / folder pick

    private class Chrome extends WebChromeClient {

        @Override
        public boolean onShowFileChooser(WebView view, ValueCallback<Uri[]> cb,
                                         FileChooserParams params) {
            if (pendingFiles != null) {
                pendingFiles.onReceiveValue(null);
            }
            pendingFiles = cb;

            // Deliberately no accept filter: mobile pickers hide .mod/.sid/.vtx/.s98
            // when a MIME list is supplied.
            Intent pick = new Intent(Intent.ACTION_GET_CONTENT);
            pick.addCategory(Intent.CATEGORY_OPENABLE);
            pick.setType("*/*");
            pick.putExtra(Intent.EXTRA_ALLOW_MULTIPLE,
                    params.getMode() == FileChooserParams.MODE_OPEN_MULTIPLE);
            try {
                startActivityForResult(Intent.createChooser(pick, "Select modules"), PICK_FILES);
            } catch (Exception e) {
                Log.w(TAG, "no file picker", e);
                pendingFiles = null;
                cb.onReceiveValue(null);
                return false;
            }
            return true;
        }

        @Override
        public boolean onConsoleMessage(ConsoleMessage m) {
            Log.i(TAG, "console " + m.messageLevel() + ": " + m.message()
                    + " @" + m.lineNumber());
            return true;
        }
    }

    @Override
    protected void onActivityResult(int req, int res, Intent data) {
        if (req != PICK_FILES) {
            super.onActivityResult(req, res, data);
            return;
        }
        Uri[] result = null;
        if (res == RESULT_OK && data != null) {
            if (data.getClipData() != null) {
                int n = data.getClipData().getItemCount();
                result = new Uri[n];
                for (int i = 0; i < n; i++) {
                    result[i] = data.getClipData().getItemAt(i).getUri();
                }
            } else if (data.getData() != null) {
                result = new Uri[]{data.getData()};
            }
        }
        if (pendingFiles != null) {
            pendingFiles.onReceiveValue(result);
            pendingFiles = null;
        }
    }

    @Override
    public void onConfigurationChanged(Configuration cfg) {
        super.onConfigurationChanged(cfg);
    }

    @Override
    public void onBackPressed() {
        if (web != null && web.canGoBack()) {
            web.goBack();
        } else {
            super.onBackPressed();
        }
    }

    @Override
    protected void onDestroy() {
        if (web != null) {
            web.loadUrl("about:blank");
            web.destroy();
            web = null;
        }
        super.onDestroy();
    }
}
