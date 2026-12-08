package dev.nexusforge.app;

public final class PageLoadStateTest {
    private static void check(boolean ok, String label) {
        if (!ok) throw new AssertionError(label);
    }

    public static void main(String[] args) {
        String base = "https://nexus.example/";
        PageLoadState state = new PageLoadState();
        check(!state.finished(base), "finish without start");
        state.started(base);
        check(!state.failure(base + "style.css", false), "ignores subresource error");
        check(state.finished(base), "successful page load");
        state.started(base);
        check(state.failure(base, true), "records main frame HTTP/network failure");
        check(!state.finished(base), "late finish cannot overwrite error");
        state.started(base + "next");
        check(!state.failure(base, true), "ignores older different navigation");
        check(!state.finished(base), "ignores old finish");
        check(state.finished(base + "next#section"), "allows anchor fragment");
        state.started(base);
        check(state.finished(base), "reload clears previous failure");
        System.out.println("PASS: main-frame errors stay visible; reload and subresources handled");
    }
}
