package dev.nexusforge.app;

/** Tracks one main-frame navigation. Loaded page does not mean API readiness. */
final class PageLoadState {
    private String current;
    private boolean failed;

    void started(String url) {
        current = withoutFragment(url);
        failed = false;
    }

    boolean failure(String url, boolean mainFrame) {
        if (!mainFrame || !matches(url)) return false;
        failed = true;
        return true;
    }

    boolean finished(String url) {
        return !failed && matches(url);
    }

    private boolean matches(String url) {
        return current != null && current.equals(withoutFragment(url));
    }

    private static String withoutFragment(String url) {
        if (url == null) return null;
        int split = url.indexOf('#');
        return split >= 0 ? url.substring(0, split) : url;
    }
}
