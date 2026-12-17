# NexusForge: signierte Android-Auslieferung

Die NexusForge-App benötigt einen eigenen, erreichbaren HTTPS-Server. Eine
Release-APK hat keine Testsignatur und ist nicht debuggbar. Die Funktionen und
Zugriffslimits ergeben sich weiterhin aus dem Server und den Modell-Anbietern.

## Signaturschlüssel verwahren

Für Updates muss dieselbe App-Signatur verwendet werden. Wenn es einen
bestehenden produktiven Schlüssel gibt, verwende ihn weiter. Für eine erste
Auslieferung den Schlüssel auf einem eigenen vertrauenswürdigen Rechner
erzeugen und eine verschlüsselte Sicherung behalten. Eine Debug-Signatur nicht
als Produktionsschlüssel übernehmen. Signaturschlüssel, Passwörter oder
Zugriffstokens weder per Chat noch per Commit weitergeben.

## Produktionslauf vorbereiten

Die GitHub-Umgebung `android-release` auf den Branch `main` beschränken.
Nur die freigegebene Umgebung erhält diese **Secrets**:

- `NX_ANDROID_KEYSTORE_BASE64`: Base64-kodierte Keystore-Datei (Base64 ist keine Verschlüsselung)
- `NX_ANDROID_STORE_PASSWORD`, `NX_ANDROID_KEY_ALIAS`, `NX_ANDROID_KEY_PASSWORD`

Diese öffentlichen Werte als **Umgebungsvariablen** in GitHub speichern:

- `NX_ANDROID_CERT_SHA256`: SHA-256-Fingerabdruck des vorgesehenen Zertifikats, unabhängig vom Build ermittelt.
- `NEXUSFORGE_SERVER_ORIGIN`: freigegebene HTTPS-Adresse, ohne Pfad oder Zugangsdaten.

Den Workflow **Android signed release** manuell auf `main` ausführen. Er verlangt
einen erfolgreichen Server-Healthcheck und eine ohne Anmeldung abgewiesene
Provider-Route, prüft die APK-Signatur und verifiziert, dass die App nicht
debuggbar ist. Resultat: `NexusForge-v0.7.1-release.apk` und `SHA256SUMS`.
Pull Requests verwenden nur einen kurzlebigen Schlüssel und laden keine APK hoch.

## Backend-Revision vor der Freigabe prüfen

Bei einem Render-Deployment dieses Repositorys gibt `GET /healthz` neben
`status` den Render-Commit als `deployment_revision` zurück. Das Feld darf
nur dann als Revisionshinweis dienen, wenn es dem erwarteten vollständigen
Commit **und** dem aktiven Deployment im Render-Dashboard entspricht. Ein
fehlendes Feld, ein anderer Commit oder ein bloßes HTTP 200 genügen nicht.
Das Feld ist keine Binärattestierung und ersetzt weder Anmeldung noch
Funktions- und Geräteabnahme.

## Auf dem Gerät abnehmen

Server-Adresse in der App eintragen und Verbindung, Anmeldung, Projekt-Hub, Chat
und Roadmap mit dem vorgesehenen Server testen. Die vorhandene Debug-App lässt
sich nicht direkt überschreiben, wenn sie anders signiert ist. Erst lokale Daten
sichern, falls die Debug-Version für die Neuinstallation entfernt werden muss.
Eine grüne Build-CI ist kein Nachweis einer Installation oder Modellinferenz.
