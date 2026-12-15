package dev.nexusforge.app;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.Context;
import android.content.res.ColorStateList;
import android.graphics.Bitmap;
import android.net.Uri;
import android.os.Bundle;
import android.view.View;
import android.view.WindowInsets;
import android.view.ViewGroup;
import android.webkit.CookieManager;
import android.webkit.WebResourceError;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.TextView;

public class MainActivity extends Activity {
    private WebView web;
    private TextView status;
    private String server;

    @Override
    public void onCreate(Bundle state) {
        super.onCreate(state);
        server = getPreferences(Context.MODE_PRIVATE).getString("server", "");
        if (server.isEmpty()) configure();
        else launch();
    }

    private static boolean validServer(String value) {
        Uri uri = Uri.parse(value);
        return "https".equalsIgnoreCase(uri.getScheme())
                && uri.getHost() != null && !uri.getHost().isEmpty()
                && uri.getUserInfo() == null
                && (uri.getPath() == null || uri.getPath().isEmpty() || "/".equals(uri.getPath()))
                && uri.getQuery() == null && uri.getFragment() == null
                && (uri.getPort() == -1 || (uri.getPort() > 0 && uri.getPort() <= 65535));
    }

    private void configure() {
        EditText input = new EditText(this);
        input.setSingleLine(true);
        input.setHint("https://nexusforge.example.com");
        input.setText(server);
        new AlertDialog.Builder(this)
                .setTitle("NexusForge Server verbinden")
                .setMessage("Gib die HTTPS-Adresse deines NexusForge-Servers ein.")
                .setView(input)
                .setCancelable(false)
                .setPositiveButton("Verbinden", (dialog, which) -> {
                    String value = input.getText().toString().trim().replaceAll("/+$", "");
                    if (!validServer(value)) {
                        new AlertDialog.Builder(this)
                                .setMessage("Bitte eine HTTPS-Serveradresse ohne Pfad, Zugangsdaten oder Parameter eingeben.")
                                .setPositiveButton("OK", (d, w) -> configure()).show();
                        return;
                    }
                    server = value;
                    getPreferences(Context.MODE_PRIVATE).edit().putString("server", server).apply();
                    launch();
                }).show();
    }

    private boolean isTrusted(Uri uri) {
        Uri trusted = Uri.parse(server);
        return "https".equalsIgnoreCase(uri.getScheme())
                && uri.getHost() != null
                && uri.getHost().equalsIgnoreCase(trusted.getHost())
                && uri.getPort() == trusted.getPort()
                && uri.getUserInfo() == null;
    }

    private int dp(int value) {
        return Math.round(value * getResources().getDisplayMetrics().density);
    }

    private Button atlasButton(String label) {
        Button button = new Button(this);
        button.setText(label);
        button.setAllCaps(false);
        button.setTextColor(getColor(R.color.atlas_ink));
        button.setBackgroundTintList(ColorStateList.valueOf(getColor(R.color.atlas_raised)));
        button.setMinHeight(dp(48));
        return button;
    }

    private void launch() {
        if (web != null) { web.destroy(); web = null; }
        LinearLayout layout = new LinearLayout(this);
        layout.setOrientation(LinearLayout.VERTICAL);
        layout.setBackgroundColor(getColor(R.color.atlas_canvas));
        if (android.os.Build.VERSION.SDK_INT >= 30) {
            layout.setOnApplyWindowInsetsListener((view, insets) -> {
                android.graphics.Insets edges = insets.getInsets(
                        WindowInsets.Type.systemBars() | WindowInsets.Type.displayCutout() | WindowInsets.Type.ime());
                view.setPadding(edges.left, edges.top, edges.right, edges.bottom);
                return insets;
            });
            getWindow().setDecorFitsSystemWindows(false);
        }

        LinearLayout toolbar = new LinearLayout(this);
        toolbar.setBackgroundColor(getColor(R.color.atlas_surface));
        toolbar.setPadding(dp(8), dp(2), dp(8), dp(2));
        Button settings = atlasButton("Server wechseln");
        settings.setOnClickListener(v -> configure());
        toolbar.addView(settings, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));
        Button retry = atlasButton("Neu laden");
        retry.setOnClickListener(v -> { if (web != null) web.reload(); });
        toolbar.addView(retry, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));
        layout.addView(toolbar);

        status = new TextView(this);
        status.setPadding(dp(16), dp(6), dp(16), dp(6));
        status.setTextColor(getColor(R.color.atlas_muted));
        status.setAccessibilityLiveRegion(View.ACCESSIBILITY_LIVE_REGION_POLITE);
        status.setText("Verbinde mit NexusForge …");
        layout.addView(status);

        web = new WebView(this);
        web.setBackgroundColor(getColor(R.color.atlas_canvas));
        WebSettings options = web.getSettings();
        options.setJavaScriptEnabled(true);
        options.setDomStorageEnabled(true);
        options.setAllowFileAccess(false);
        options.setAllowContentAccess(false);
        options.setAllowFileAccessFromFileURLs(false);
        options.setAllowUniversalAccessFromFileURLs(false);
        options.setMixedContentMode(WebSettings.MIXED_CONTENT_NEVER_ALLOW);
        CookieManager.getInstance().setAcceptThirdPartyCookies(web, false);
        final PageLoadState pageLoad = new PageLoadState();
        web.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
                if (isTrusted(request.getUrl())) return false;
                status.setText("Externer Link aus Sicherheitsgründen blockiert.");
                return true;
            }

            @Override
            public void onPageStarted(WebView view, String url, Bitmap favicon) {
                if (view != web || !isTrusted(Uri.parse(url))) return;
                pageLoad.started(url);
                status.setText("Lade " + Uri.parse(server).getHost() + " …");
            }

            @Override
            public void onPageFinished(WebView view, String url) {
                if (view == web && isTrusted(Uri.parse(url)) && pageLoad.finished(url)) {
                    status.setText("Seite geladen: " + Uri.parse(server).getHost());
                }
            }

            @Override
            public void onReceivedError(WebView view, WebResourceRequest request, WebResourceError error) {
                if (view == web && pageLoad.failure(request.getUrl().toString(), request.isForMainFrame())) {
                    status.setText("Server nicht erreichbar. HTTPS-Adresse prüfen oder neu laden.");
                }
            }

            @Override
            public void onReceivedHttpError(WebView view, WebResourceRequest request, WebResourceResponse error) {
                if (view == web && pageLoad.failure(request.getUrl().toString(), request.isForMainFrame())) {
                    status.setText("Server meldet HTTP " + error.getStatusCode() + ". Bitte neu laden.");
                }
            }
        });
        layout.addView(web, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, 0, 1));
        setContentView(layout);
        web.loadUrl(server);
    }

    @Override
    public void onBackPressed() {
        if (web != null && web.canGoBack()) web.goBack();
        else super.onBackPressed();
    }

    @Override
    protected void onDestroy() {
        if (web != null) { web.destroy(); web = null; }
        super.onDestroy();
    }
}
