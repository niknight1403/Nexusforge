package dev.nexusforge.app;

import java.util.Locale;

final class ReviewFilePolicy {
    static final int MAX_BYTES = 16 * 1024;

    private ReviewFilePolicy() { }

    static boolean acceptsJson(String[] types) {
        boolean json = false;
        if (types == null) return false;
        for (String line : types) {
            if (line == null) return false;
            for (String entry : line.split(",", -1)) {
                if (!".json".equalsIgnoreCase(entry.trim())
                        && !"application/json".equalsIgnoreCase(entry.trim())) return false;
                json = true;
            }
        }
        return json;
    }

    static boolean allowsDocument(String authority) {
        return "com.android.externalstorage.documents".equals(authority)
                || "com.android.providers.downloads.documents".equals(authority);
    }

    static boolean allowsMetadata(String name, long size) {
        return name != null && name.toLowerCase(Locale.ROOT).endsWith(".json")
                && size > 0 && size <= MAX_BYTES;
    }
}
