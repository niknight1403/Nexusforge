package dev.nexusforge.app;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.Context;
import android.content.ClipData;
import android.content.Intent;
import android.content.ActivityNotFoundException;
import android.content.pm.PackageManager;
import android.database.Cursor;
import android.content.res.ColorStateList;
import android.graphics.Bitmap;
import android.net.Uri;
import android.os.Bundle;
import android.os.CancellationSignal;
import android.os.Process;
import android.provider.DocumentsContract;
import android.provider.OpenableColumns;
import android.view.View;
import android.view.WindowInsets;
import android.view.ViewGroup;
import android.webkit.CookieManager;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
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

import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

public class MainActivity extends Activity {
    private static final int CHOOSE_REVIEW = 1843;
    private final ExecutorService documentCheck = Executors.newSingleThreadExecutor();
    private ValueCallback<Uri[]> reviewCallback;
    private CancellationSignal reviewCheck;
    private boolean pickerOpen;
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
        cancelReviewSelection();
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
        cancelReviewSelection();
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
        web.setWebChromeClient(new WebChromeClient() {
            @Override
            public boolean onShowFileChooser(WebView view, ValueCallback<Uri[]> callback,
                                             FileChooserParams params) {
                if (pickerOpen || reviewCallback != null || view != web || !trustedPage(view)
                        || params.getMode() != FileChooserParams.MODE_OPEN || params.isCaptureEnabled()
                        || !ReviewFilePolicy.acceptsJson(params.getAcceptTypes())) return false;
                Intent intent = new Intent(Intent.ACTION_OPEN_DOCUMENT);
                intent.addCategory(Intent.CATEGORY_OPENABLE);
                intent.setType("application/json");
                intent.putExtra(Intent.EXTRA_LOCAL_ONLY, true);
                intent.putExtra(Intent.EXTRA_ALLOW_MULTIPLE, false);
                intent.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
                reviewCallback = callback;
                try {
                    pickerOpen = true;
                    startActivityForResult(intent, CHOOSE_REVIEW);
                } catch (ActivityNotFoundException | SecurityException error) {
                    pickerOpen = false;
                    cancelReviewSelection();
                    status.setText("Keine lokale Dateiauswahl verfügbar.");
                }
                return true;
            }
        });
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
                if (view == web) cancelReviewSelection();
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

    private boolean trustedPage(WebView view) {
        String url = view.getUrl();
        return url != null && isTrusted(Uri.parse(url));
    }

    private void cancelReviewSelection() {
        if (reviewCheck != null) {
            reviewCheck.cancel();
            reviewCheck = null;
        }
        completeReviewSelection(null);
    }

    private void completeReviewSelection(Uri uri) {
        ValueCallback<Uri[]> callback = reviewCallback;
        reviewCallback = null;
        if (callback != null) callback.onReceiveValue(uri == null ? null : new Uri[] {uri});
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent result) {
        super.onActivityResult(requestCode, resultCode, result);
        if (requestCode != CHOOSE_REVIEW) return;
        pickerOpen = false;
        if (reviewCallback == null) return;
        Uri uri = result == null ? null : result.getData();
        ClipData clips = result == null ? null : result.getClipData();
        if (resultCode != RESULT_OK || uri == null || (clips != null &&
                (clips.getItemCount() != 1 || !uri.equals(clips.getItemAt(0).getUri())))
                || !"content".equals(uri.getScheme()) || !ReviewFilePolicy.allowsDocument(uri.getAuthority())
                || checkUriPermission(uri, Process.myPid(), Process.myUid(), Intent.FLAG_GRANT_READ_URI_PERMISSION)
                != PackageManager.PERMISSION_GRANTED || !DocumentsContract.isDocumentUri(this, uri)
                || web == null || !trustedPage(web)) {
            cancelReviewSelection();
            return;
        }

        final ValueCallback<Uri[]> original = reviewCallback;
        final CancellationSignal signal = new CancellationSignal();
        reviewCheck = signal;
        final View anchor = status;
        anchor.postDelayed(() -> {
            if (reviewCallback != original) return;
            cancelReviewSelection();
            status.setText("Datei konnte nicht geprüft werden.");
        }, 5000L);
        documentCheck.execute(() -> {
            boolean valid = false;
            try (Cursor metadata = getContentResolver().query(uri,
                    new String[] {OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE},
                    null, null, null, signal)) {
                valid = metadata != null && metadata.moveToFirst() && !metadata.isNull(1)
                        && ReviewFilePolicy.allowsMetadata(metadata.getString(0), metadata.getLong(1));
            } catch (RuntimeException ignored) {
                // Refuse missing, cancelled or unsupported document metadata.
            }
            final boolean accepted = valid;
            runOnUiThread(() -> {
                if (reviewCallback != original) return;
                reviewCheck = null;
                if (accepted && web != null && trustedPage(web)) {
                    completeReviewSelection(uri);
                } else {
                    completeReviewSelection(null);
                    status.setText("Nur eine lokale JSON-Datei bis 16 KiB ist zulässig.");
                }
            });
        });
    }

    @Override
    public void onBackPressed() {
        cancelReviewSelection();
        if (web != null && web.canGoBack()) web.goBack();
        else super.onBackPressed();
    }

    @Override
    protected void onDestroy() {
        cancelReviewSelection();
        documentCheck.shutdownNow();
        if (web != null) { web.destroy(); web = null; }
        super.onDestroy();
    }
}
