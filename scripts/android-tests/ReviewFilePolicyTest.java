package dev.nexusforge.app;

public class ReviewFilePolicyTest {
    private static void check(boolean ok) {
        if (!ok) throw new AssertionError("Unexpected JSON picker policy");
    }

    public static void main(String[] args) {
        check(ReviewFilePolicy.acceptsJson(new String[] {".json", " application/json "}));
        check(ReviewFilePolicy.acceptsJson(new String[] {".json,application/json"}));
        check(!ReviewFilePolicy.acceptsJson(new String[] {"application/json", "*/*"}));
        check(!ReviewFilePolicy.acceptsJson(new String[] {"text/plain"}));
        check(!ReviewFilePolicy.acceptsJson(new String[] {""}));
        check(!ReviewFilePolicy.acceptsJson(null));
        check(ReviewFilePolicy.allowsDocument("com.android.externalstorage.documents"));
        check(ReviewFilePolicy.allowsDocument("com.android.providers.downloads.documents"));
        check(!ReviewFilePolicy.allowsDocument("untrusted.provider"));
        check(!ReviewFilePolicy.allowsDocument(null));
        check(ReviewFilePolicy.allowsMetadata("review.JSON", 16384));
        check(!ReviewFilePolicy.allowsMetadata("review.json", 16385));
        check(!ReviewFilePolicy.allowsMetadata("review.json", 0));
        check(!ReviewFilePolicy.allowsMetadata("review.json.pdf", 42));
        System.out.println("PASS single local JSON evidence selection policy.");
    }
}
