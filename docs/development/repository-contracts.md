# Wer besitzt welche Schnittstelle?

| Aufgabe | Zuständiges Repo | Grenze für NexusForge |
|---|---|---|
| Repository-Inventar, Commit-Evidenz, Capability-Review | NexusForge | GitHub-Lesetoken mit kleinstem Umfang; nur normalisierte, private Belege. Ein Dateiindikator ist kein Live-Test. |
| Bedarfsprüfung und Roadmap | NexusForge | Nutzer wählt Ziel und Bedarf. Eine akzeptierte Roadmap-Aufgabe ist ein lokaler Beleg, keine Ausführung, kein Commit und kein Deployment. |
| Modellrouten und Free-Only-Vertrag | [Free Route Hunter](https://github.com/niknight1403/Free-Route-hunter/blob/51d2f7c/docs/unified-routing.md) | Katalogstatus und echte Antwort getrennt halten. Keine zweite Provider-Liste, keine Übernahme fremder Keys, kein automatisches Umgehen des Free-Only-Modus. Aliase sind keine Kostengarantie. |
| Missionsausführung und Agentenstatus | [Agentforge2](https://github.com/niknight1403/Agentforge2/tree/778033d/server) | Zuständigkeit als Integrationsgrenze festgelegt; kein produktiver Anschluss in WP-04. Auftrags-ID, Freigabe und verifizierbarer Abschluss müssten später über einen dokumentierten Vertrag verbunden werden. |
| Android-Navigation und HTTPS-Verbindung | NexusForge Android-Shell | Die WebView nutzt den konfigurierten NexusForge-Server und besitzt weder Provider-Secrets noch eine eigene Laufzeit für Agenten. |

Neue Integrationen beginnen mit Quelle, Ziel, Besitzern, fixierter Revision,
Schnittstellen-Version und separat überprüfbarem Erfolgsbeleg. Bei fehlender
Evidenz gibt es einen offenen Befund statt eines verifizierten Matches.
Keine Änderungen in den verlinkten Repositories durch WP-04.

## Lokale Git-Hygiene

```sh
python3 scripts/test-git-hygiene.py
python3 scripts/check-git-hygiene.py
python3 scripts/check-git-hygiene.py --base origin/main
```

Der Check liest ausschließlich committete Bäume, keine ungetrackten oder
nur im Arbeitsbaum geänderten Dateien. Er blockiert bekannte
Zugangsdaten- und Build-Dateipfade, bevor er den Inhalt des betreffenden
Baums prüft. Nur die getrackte Root-Datei `.env.example` darf die
Namensprüfung passieren; auch sie bleibt im Textscan. Der Workflow zeigt
nur Kategorien, Mengen und einen verkürzten Commit-Hash. Weder Dateinamen
noch gematchte Werte gehören in Logs. Maximal 50 neue Commits pro Lauf;
bei größeren Änderungen die Serie aufteilen und separat verifizieren.

Das ist kein Vollscan der Git-Historie oder externer Repositories. Es gibt
keine Entwarnung für unbekannte Tokenformate, Binärinhalte oder bereits
entfernte Secrets außerhalb des geprüften Bereichs. Bei einem echten
Fund den betroffenen Zugang rotieren; nicht nur die Datei entfernen.
