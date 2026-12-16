package dev.nexusforge.app;

import android.app.Activity;
import android.app.Instrumentation;
import android.content.ContentResolver;
import android.content.ContentValues;
import android.database.Cursor;
import android.net.Uri;
import android.os.Bundle;
import android.provider.MediaStore;
import android.util.Base64;
import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.security.MessageDigest;
import java.util.Arrays;

public final class PickerSeedInstrumentation extends Instrumentation {
    private Bundle input;

    @Override public void onCreate(Bundle arguments) {
        super.onCreate(arguments);
        input = arguments;
        start();
    }

    @Override public void onStart() {
        Bundle result = new Bundle();
        try {
            if (!"dev.nexusforge.app.pickerfixture".equals(getTargetContext().getPackageName())) {
                throw new IllegalStateException("fixture package missing");
            }
            ContentResolver resolver = getTargetContext().getContentResolver();
            for (String name : new String[] {"match", "mismatch"}) {
                result.putString(name, seed(resolver, name));
            }
            finish(Activity.RESULT_OK, result);
        } catch (Exception failure) {
            result.clear();
            result.putString("failure", failure.getClass().getSimpleName() + ": " + failure.getMessage());
            finish(Activity.RESULT_CANCELED, result);
        }
    }

    private String seed(ContentResolver resolver, String name) throws Exception {
        String encoded = input.getString(name, "");
        if (encoded.isEmpty() || encoded.length() > 256) throw new IllegalArgumentException("bad seed size");
        byte[] source = Base64.decode(encoded, Base64.NO_WRAP);
        if (source.length < 1 || source.length > 128) throw new IllegalArgumentException("bad document size");
        String filename = "proof-" + name + ".json";
        ContentValues meta = new ContentValues();
        meta.put(MediaStore.MediaColumns.DISPLAY_NAME, filename);
        meta.put(MediaStore.MediaColumns.MIME_TYPE, "application/json");
        meta.put(MediaStore.MediaColumns.RELATIVE_PATH, "Download/");
        meta.put(MediaStore.MediaColumns.IS_PENDING, 1);
        Uri uri = resolver.insert(MediaStore.Downloads.getContentUri(MediaStore.VOLUME_EXTERNAL_PRIMARY), meta);
        if (uri == null) throw new IllegalStateException("missing inserted document");
        try (OutputStream out = resolver.openOutputStream(uri, "w")) {
            if (out == null) throw new IllegalStateException("missing output stream");
            out.write(source);
        }
        ContentValues publish = new ContentValues();
        publish.put(MediaStore.MediaColumns.IS_PENDING, 0);
        if (resolver.update(uri, publish, null, null) != 1) throw new IllegalStateException("publish failed");
        try (Cursor metadata = resolver.query(uri, new String[] {
                MediaStore.MediaColumns.DISPLAY_NAME, MediaStore.MediaColumns.MIME_TYPE,
                MediaStore.MediaColumns.IS_PENDING
        }, null, null, null)) {
            if (metadata == null || !metadata.moveToFirst() || !filename.equals(metadata.getString(0))
                    || !"application/json".equals(metadata.getString(1)) || metadata.getInt(2) != 0
                    || metadata.moveToNext()) throw new IllegalStateException("unexpected published metadata");
        }
        ByteArrayOutputStream bytes = new ByteArrayOutputStream();
        try (InputStream in = resolver.openInputStream(uri)) {
            if (in == null) throw new IllegalStateException("missing input stream");
            for (int value; (value = in.read()) != -1;) {
                if (bytes.size() >= 128) throw new IllegalStateException("oversize readback");
                bytes.write(value);
            }
        }
        byte[] roundTrip = bytes.toByteArray();
        if (!Arrays.equals(source, roundTrip)) throw new IllegalStateException("different native bytes");
        StringBuilder digest = new StringBuilder(64);
        for (byte value : MessageDigest.getInstance("SHA-256").digest(roundTrip)) {
            digest.append(Character.forDigit((value & 0xF0) >>> 4, 16));
            digest.append(Character.forDigit(value & 0x0F, 16));
        }
        return digest.toString();
    }
}
