# NexusForge: 100-Sprint-Lauf

Dieser Lauf zählt 100 **neue** Entwicklungssprints. Er überschreibt weder die
M1-Live-Abnahme (Sprint 13 noch offen) noch historische Portfolio-Nachweise.
Basis: Draft #3, `e0d5567f2208dcc96d429736754754e87f704d3d`.
Arbeitsbranch: `integration/sprint-loop-100`.
| Nr. | Ergebnis und Einzelprüfung |
|---|---|
| 1 | Portfolio-Checkpoint akzeptiert 11 und höhere Sprintnummern. Roundtrips 10, 11, 100, 101 geprüft. |
| 2 | Der Modellclient folgt keinen Weiterleitungen; die nächste konfigurierte Route funktioniert. Isolierter Regressionstest bestanden. |
| 3 | Lange Chats bleiben innerhalb der HTTP-Grenzen; der sichtbare Verlauf bleibt erhalten. Der echte JS-Payload-Builder mit 17 Turns und UTF-8-Grenzfall geprüft. |
| 4 | Wiederholbares Gate für einen sauberen Git-Checkpoint. Das Gate prüft Race-Tests, Vet, Build und Chat-Payload in einer Reihenfolge. |
| 5 | Roadmap-Aufgabe überlebt das Ende und den Neustart des HTTP-Prozesses. Zwei getrennte Loopback-Prozesse lesen dieselbe gespeicherte ID, Erstellzeit und Aufgabe. |
| 6 | Bestätigte Roadmap-Einträge synchronisieren Datei und Verzeichnis; eine ungewisse Speicherung kann ohne Duplikate erneut versucht werden. Roadmap-Tests lokal grün. |
| 7 | Android zeigt HTTP- und Netzwerkfehler bei Hauptnavigation an; ein nachlaufendes Ende überschreibt den Fehler nicht. Zustandsregression auf Java und Quellkompilation gegen lokale Android-API-Stubs bestanden. |
| 8 | Modellkatalog kennzeichnet Konfiguration statt Live-Bereitschaft; ein Test belegt, dass die Abfrage weder Inferenz aufruft noch Endpunkte oder Schlüssel ausgibt. |
| 9 | Maximal 1.000 eindeutige Roadmap-Aufgaben auf einem privaten Volume mit gemeinsamem Dateischloss. Tests mit zwei separaten Linux-Prozessen, Wiederholung am Limit und HTTP 409 für eine neue Aufgabe. |
| 10 | Verzögerte Antworten an frühere Zugriffssitzungen werden verworfen. Echte UI-Handler im JS-Test gegen A→B→A-Tokenwechsel und verspätete Fehler geprüft. |
| 11 | Echter isolierter Chromium-Smoke-Test bei 390 px: Auth 401/200, 4 Tabs ohne Überlauf, Providerstatus und gespeicherter Roadmap-Auftrag nach Prozessneustart. Kein externer Zugriff. |
| 12 | Betriebsanleitung trennt lokales Gate, CI-Container, echten GitHub-Test und Zielserver. Pfade, Token, Datenvolume und Fehlerfälle gegen Code und Workflow abgeglichen. |
| 13 | Dieselben Blueprint-Regeln gelten beim Speichern, Lesen und Wiederholen. Drei beschädigte Datensätze mit unveränderter ID abgewiesen, ohne sie zu überschreiben. |
| 14 | Live-Workflow bindet den Nachweis an die ID und den Hash des ganzen Auftrags vor der Container-Ersetzung. Vier lokale HTTP-Fixture-Tests, inklusive Prüfung ohne GitHub-Neuabfrage und unveränderter ID mit abweichenden Inhalten. |
| 15 | Receipt- und JS-Regressionen werden als obligatorischer Teil der Go-CI ausgeführt. Skriptänderungen auf Main lösen den Workflow ebenfalls aus. Lokale Kommandos und Workflow-Syntax geprüft. |
| 16 | Mobile Roadmap unterscheidet leere Liste, temporären Lesefehler und abgewiesenen Zugriff. Chromium prüft echten HTTP 503 mit sichtbarem Altstand, Erholung und HTTP 401 mit gelöschtem Export. |
| 17 | Speicherbestätigung und Listenstatus getrennt; volle Roadmap, veralteter Kandidat und unbestätigter Versuch bekommen eigene Rückmeldungen. Chromium prüft POST-Antworten mit HTTP-Fixtures und echten GET-Fehler des lokalen Go-Dienstes. |
| 18 | Projektgraph und Listenalternative behalten bei Tastaturaktivierung den Fokus und markieren das gewählte Projekt. Chromium bei 390 px prüft Enter, Leertaste, Tab-Reihenfolge und sichtbare Projektdetails. |
| 19 | Projektliste paginiert alle Filtertreffer bei maximal 50 sichtbaren Einträgen; das Diagramm bleibt auf 200 begrenzt. Chromium erreicht und selektiert Projekt 201, prüft Rücknavigation und Filter-Reset. |
| 20 | Lokale Konstellationssuche nach Organisation, Projekt und Branch filtert vor Diagrammgrenze und Pagination. Chromium findet Projekt 201 direkt, prüft leere Suche und Reset. |
| 21 | Projektgraph öffnet die richtige Manifest-Analyse mit sichtbarer, fokussierter Überschrift vor der Projektliste. Bei 390 px mit Tastatur und HTTP-Fixture für Projekt 201 geprüft. |
| 22 | Eine neue Projektwahl bricht die alte Manifest-Abfrage ab. Der Browser prüft einen verzögerten Auftrag A, den Wechsel zu B und dass A die Anzeige nicht überschreibt. |
| 23 | Manifest-Ansicht unterscheidet Abhängigkeitshinweise, fehlende Zuordnung, fehlende Datei und ungültige Projektdaten. Strukturierte Darstellung und Identitätsabgleich mit Chromium-Fixtures geprüft. |
| 24 | Aus einem Manifest-Hinweis lassen sich Quelle und Bedarf als Entwurf in die Integration Factory übernehmen. Chromium prüft Zielwahl, Fokus und dass noch keine Analyse angefordert wird. |
| 25 | Kandidatenabfragen werden bei geändertem Auftrag abgebrochen, der nächste Auftrag ist sofort anwählbar. Chromium prüft den Wechsel bei verzögerter Antwort und dass nur der neue Kandidat sichtbar bleibt. |
| 26 | Kandidatenansicht prüft Quelle, Ziel, Kategorie, unveränderliche Revision und Nachweise vor Anzeige oder Übernahme. Chromium weist fünf abweichende Antworten ab und unterscheidet leere von ungültigen Ergebnissen. |
| 27 | GitHub-Inventar weist bei widersprüchlicher Zuordnung von Repo-ID und Name alle Teilergebnisse ab. Zweite Seite mit beiden Konflikttypen und zulässige Wiederholung mit anderer Großschreibung lokal geprüft. |
| 28 | Cache akzeptiert nur vollständige positive Auswertungen und bekannte Abhängigkeitszuordnungen. Sechs ungültige Datensätze abgewiesen; lokaler Transporttest lädt eine beschädigte Auswertung anhand der festen Revision neu. |
| 29 | Erneutes Laden des Projektinventars lässt bei einem vorübergehenden HTTP 502 den letzten Stand sichtbar. HTTP 401 leert die abhängigen Ansichten; 502, Wiederholung und 401 in Chromium geprüft. |
| 30 | Browser übernimmt nur ein Projektinventar mit gültiger Abrufzeit und eindeutigen IDs und Namen. Drei fehlerhafte HTTP-200-Antworten lassen den alten Stand sichtbar; Chromium bestätigt, dass keine Teilansicht entsteht. |
| 31 | Wechsel oder Ablehnung des Zugriffstokens entfernt alte Suchbegriffe aus Hub und Graph. Chromium lädt ein Inventar einer neuen Testsitzung ohne Filter der alten Sitzung. |
| 32 | Projekt-Hub rendert höchstens 50 Karten, sucht aber im vollständigen Inventar. Chromium prüft Seitennavigation zu Projekt 201, Fokus und Suche nach einem Branch außerhalb der ersten Seite. |
| 33 | Bei SIGINT/SIGTERM nimmt der Go-Dienst keine neuen Verbindungen an und gibt laufenden Anfragen bis zu acht Sekunden. Loopback-Tests belegen abgeschlossenes HTTP 200 und erzwungenen Abbruch am Zeitlimit. |
| 34 | Tatsächlich gebauter NexusForge-Prozess beendet sich nach SIGTERM mit Exit 0; der Ersatzprozess liefert den gespeicherten Testauftrag unverändert. Abrupter Neustart bleibt separat im Browser-Gate. |
| 35 | Roadmap liefert Aufgaben in fester Reihenfolge: neueste zuerst, bei gleichem Zeitstempel entscheidet die ID. Lokaler Dateitest prüft 60 Aufträge mit drei Zeitgruppen über zwei Lesevorgänge. |
| 36 | Roadmap zeigt bis zu 20 Karten pro Seite und sucht über alle gelesenen Aufgaben. Chromium prüft mit 25 echten lokalen Datensätzen zweite Seite, Fokus, Suche ohne Treffer und Öffnen des richtigen Prompts. |
| 37 | Wiederholter POST für exakt dieselbe gespeicherte Revision liefert den alten Auftrag auch bei GitHub-Ausfall. Lokaler API-Test unterscheidet Wiederholung, falsche Zugangsdaten, ungültige Revision und neuen Auftrag. |

| 38 | Der Browser bietet für nicht bestätigte Roadmap-Speicherungen eine explizite Wiederholung mit unverändertem Auftrag. Chromium prüft den identischen POST nach einer geänderten Auswahl und dass Ablehnungen keinen Wiederholungsbutton zeigen. |

| 39 | Die Roadmap ersetzt den letzten verifizierten Anzeigestand nur bei vollständig gültiger Antwort. Chromium prüft HTTP 200 mit ungültigem Zeitstempel, doppelter ID oder ungepinnter Revision sowie die anschließende Wiederherstellung. |

| 40 | Eine Speicherbestätigung gilt nur für die angefragte Quelle, das Ziel, die Kategorie und die gepinnte Revision. Chromium erhält HTTP 200 für einen anderen Commit, meldet keine Speicherung und bestätigt erst die passende Wiederholungsantwort. |

| 41 | Autorisierte Einzelabfrage liefert den unveränderten Auftrag, auch wenn ein fremder Listeneintrag beschädigt ist. Go prüft Authentifizierung, Fehlerschlüssel, nicht vorhandene/beeinträchtigte Datensätze, Symlinks und den nicht zwischenspeicherbaren Beleg. |

| 42 | Eine Roadmap-Karte kann ihren Speicherbeleg ausdrücklich prüfen, ohne einen Auftrag zu starten. Chromium bestätigt den realen GET-Beleg bei gleichzeitig defektem anderem Eintrag und blockierter Listenaktualisierung. |

| 43 | Nach erfolgreicher Einzelprüfung lässt sich ein minimaler JSON-Beleg speichern, ohne Prompt, Zugangsdaten oder Agentenstatus. Chromium prüft den tatsächlichen Download und exakte erlaubte Felder. |

| 44 | Die Einzelprüfung bricht beim Verlassen der Roadmap oder bei Tokenwechsel ab. Chromium hält echte Browseranfragen absichtlich an und prüft, dass weder alte Statusmeldungen noch Download-Schaltflächen zurückkehren. |

| 45 | Zeitstempel im Browser müssen einen RFC-3339-Zeitbezug und einen existierenden Kalendertag haben. Chromium verwirft z. B. den normalisierbaren 30. Februar und eine Uhrzeit ohne Offset, lässt aber die letzte echte Liste sichtbar. |

| 46 | Der private Neustartnachweis liest nur den exakten Auftrag und vergleicht weiterhin dessen gesamten Hash. Lokale HTTP-/Subprozess-Tests prüfen 503 für die übrige Liste, abweichenden Inhalt, falsche ID und fehlenden Auftrag ohne Wiederanlage. |

| 47 | Der Browser unterscheidet beim Speicherbeleg einen fehlenden Auftrag von nicht verfügbarem Speicher und weist bestätigte Speicherung nicht als Live-Abnahme aus. Chromium prüft echte 404/503 am lokalen Go-Dienst und einen gesperrten Download. |

| 48 | Startet eine zweite Einzelprüfung, wird die vorige sichtbar abgebrochen und wieder bedienbar. Der Browser-Test hält die erste Antwort zurück, bestätigt den Netzwerkabbruch und lässt nur den zweiten Nachweis zum Export zu. |

| 49 | Ein gültiger Einzelbeleg mit abweichender Erstellzeit verlangt einen Listenabgleich, statt einen veralteten Datensatz zu bestätigen. Chromium tauscht den Zeitstempel im realen lokalen Speicher aus und prüft Sperre und Wiederfreigabe. |

| 50 | Ein verweigerter Einzelbeleg leert private Kartendaten und vorherige Prompt-Exporte und führt den Fokus nach Tastaturaktivierung zum Zugriffsfeld zurück. Chromium prüft echten HTTP 401 am lokalen Server und die Wiederherstellung mit gültigem Zugriff. |

| 51 | Beim Verlassen der Roadmap endet ein laufender Listenabruf sofort. Der letzte gültige Stand bleibt bis zum erneuten Laden sichtbar. Chromium bestätigt Netzwerkabbruch, Rückkehr zur Liste und echten erneuten Abruf. |

| 52 | Der Zugriffstokenwechsel beendet laufende Listenabrufe und leert Liste, Prompt und Übergabe. Chromium hält die alte Antwort zurück, prüft den echten Netzwerkabbruch und lädt danach den autorisierten Stand neu. |

| 53 | Eine verweigerte Roadmap-Aktion bricht beim Leeren privater Daten zusätzlich laufende Listenabrufe ab. Chromium koppelt einen echten 401-Einzelbeleg mit einer zurückgehaltenen Liste und prüft, dass nur ein neuer autorisierter Abruf wieder Daten zeigt. |

| 54 | Der Roadmap-Listenabruf bricht nach zehn Sekunden ohne vollständige Antwort ab. Chromium stellt die Browseruhr gezielt weiter, bestätigt echten Netzwerkabbruch, erhaltene Altdaten und erfolgreichen erneuten Abruf. |

| 55 | Die Einzelprüfung bricht nach zehn Sekunden ohne vollständige Antwort ab, ohne einen Beleg freizugeben oder den Listenstatus zu ändern. Chromium prüft den Netzwerkabbruch und eine nachfolgende echte erfolgreiche Einzelprüfung. |

| 56 | Verweigert der Server einen per Tastatur gestarteten Listenabruf, landet der Fokus am Tokenfeld. Eine abgewiesene Hintergrundaktualisierung stiehlt keinen fremden Fokus. Chromium prüft beide echten 401-Antworten nach Serverneustart. |

| 57 | Eine nach Tabwechsel bestätigte Speicherung bleibt bestätigt, löst aber keinen versteckten Listenabruf aus. Chromium hält die POST-Bestätigung zurück, zählt die Netzwerkanfragen und prüft das bewusste Nachladen beim Zurückkehren. |

| 58 | Roadmap-Karten haben einen zugänglichen Projektnamen, Kontext zu Status und Revision sowie kontextbezogene Aktionsbeschreibungen. Chromium findet zwei ähnliche Karten über ihre berechneten zugänglichen Namen und prüft ihre Beschreibungen. |

| 59 | Ein gültiger Listenabruf erhält bei unveränderter Karte den Fokus auf derselben Aktion. Fehlt die Aktion, bleibt Fokus auf Karte oder Suche; fremder Fokus wird nicht verschoben. Chromium prüft echten HTTP-Abruf und beide Fokusfälle. |

| 60 | Ein per Tastatur geöffneter Auftrag führt zur fokussierten Prompt-Vorschau mit benanntem Quell- und Zielprojekt. Chromium prüft den Fokus, die zugängliche Beschreibung und dass der Chat ohne ausdrückliche Übergabe leer bleibt. |

| 61 | Wird ein ausgewählter gespeicherter Prompt geändert oder entfernt, leert ein gültiger Listenabgleich nur diese Vorschau und sperrt Kopie und Übergabe. Chromium ändert eine echte lokale Aufgabendatei und verifiziert, dass erst die erneute Auswahl die Übergabe freigibt. |

| 62 | Die Vorschau kennzeichnet nach einem fehlgeschlagenen oder abgebrochenen Listenabruf gespeicherte Prompts als zuletzt geladen. Chromium prüft echten HTTP 503 und die wieder verschwundene Warnung nach gültiger Aktualisierung. |

| 63 | Der Speicherbeleg lehnt geänderte Prompts, Schritte oder Belege unter derselben ID und Erstellzeit ab. Chromium prüft Änderungen auf der Festplatte, den gesperrten Download sowie erneute Bestätigung nach Listenabgleich. Das exportierte Belegschema bleibt unverändert. |

| 64 | Auch die Prompt-Vorschau verwirft nach gültigem Listenabruf denselben Auftrag bei geänderten Schritten oder Belegen trotz identischem Prompt. Chromium prüft Änderungen auf der Festplatte und blockiert Kopie sowie Chat-Übergabe bis zur erneuten Auswahl. |

| 65 | Ein echter 404 oder ein bestätigter Inhaltswechsel bei der einzelnen Speicherprüfung sperrt sofort die Vorschau dieses Auftrags, ohne einen Listenabruf abzuwarten. Chromium prüft beide Antworten, die blockierte Tastaturaktion auch nach Filtern und erneute Auswahl nach Wiederherstellung. |

| 66 | Verzögerte Kopiermeldungen betreffen nur die aktuelle Vorschau; ein später Clipboard-Fehler stiehlt keinen Fokus. Chromium koppelt einen verzögerten Clipboard-Testadapter an echte Speicheränderungen und prüft zusätzlich den weiterhin verfügbaren manuellen Kopierpfad. |

| 67 | Die fokussierbare Prompt-Vorschau unterscheidet dauerhaft gespeicherten Auftrag und ungespeicherten Untersuchungsvorschlag, unabhängig von Kopiermeldungen. Chromium prüft den Tastaturwechsel nach einem echten Speicherfehler, das Ausblenden der alten Warnung und die unveränderte Herkunft nach Listenabgleich. |

| 68 | Andere Kandidatenfilter oder eine erneute Analyse verwerfen nur die Kandidatenergebnisse, nicht den ausgewählten gespeicherten Auftrag. Chromium prüft eine unvollständige und eine erfolgreiche Analyse mit weiterhin sichtbarer Vorschau und unverändert leerem Chat. |

| 69 | Ein abgewiesener Kandidatenabruf entfernt gespeicherte Roadmap-Inhalte und die Prompt-Übergabe; die Tastatur landet wieder am Zugriffsfeld. Chromium prüft echten HTTP 401 und das autorisierte Neuladen. Sonstige Fehler zeigen keine externen Fehlertexte an. |

| 70 | Die Kandidatenanalyse bricht nach zehn Sekunden ab und gibt den erneuten Versuch frei, ohne den gespeicherten Prompt zu entfernen. Chromium prüft den Grenzwert mit kontrollierter Browser-Uhr, den tatsächlichen Abbruch und einen erfolgreichen Folgeabruf. |

| 71 | Beim Tabwechsel wird eine laufende Kandidatenanalyse abgebrochen, ohne die gespeicherte Prompt-Vorschau zu löschen. Chromium prüft den Netzwerkabbruch, die Meldung bei Rückkehr und eine erfolgreich wiederholte Analyse. |

| 72 | Die Kandidatenanalyse hat einen benannten Ergebnisbereich, einen zugeordneten Status und einen maschinenlesbaren Ladezustand. Chromium prüft den Zustand während der Anfrage und nach Abbruch, Zeitlimit und Erfolg. |

| 73 | Auch eine hängende Manifest-Analyse endet nach zehn Sekunden. Chromium prüft den Zeitpunkt mit kontrollierter Browser-Uhr, den Abbruch ohne alte Manifest-Daten und den erfolgreichen erneuten Abruf desselben Repositories. |

| 74 | Der Projekt-Hub bricht eine laufende Manifest-Analyse beim Tabwechsel sofort ab. Chromium prüft den Netzwerkabbruch vor jeder weiteren Projektwahl, die Meldung bei Rückkehr und anschließend die intakten Manifest-Daten von Projekt B. |

| 75 | Der benannte Manifest-Ergebnisbereich kennzeichnet seinen Ladezustand maschinenlesbar und setzt ihn bei Tabwechsel, Zeitlimit und Erfolg zurück. Chromium prüft den vollständigen Zustandswechsel. Eine native TalkBack-Abnahme ist separat offen. |

| 76 | Ein serverseitig abgewiesener Manifest-Abruf entfernt zwischengespeicherte Projekt- und Roadmap-Daten und führt den Fokus zum Zugriffsfeld zurück. Chromium prüft echten HTTP 401 und das autorisierte Neuladen. |

| 77 | Ein abgewiesener Inventarabruf nutzt denselben Reset wie die Manifest-Analyse und entfernt Projektliste, Roadmap sowie Prompt-Herkunft. Chromium prüft echten HTTP 401, Tastaturfokus und autorisiertes Wiederladen. |

| 78 | Die Projektliste bricht einen hängenden Abruf nach 35 Sekunden ab, lässt den letzten gültigen Stand sichtbar und erlaubt eine Wiederholung. Chromium prüft den genauen Grenzwert, den Netzwerkabbruch und einen erfolgreichen Folgeabruf. |

| 79 | Ein Wechsel des Server-Zugriffstokens bricht den alten Inventarabruf ab. Der Browser prüft den Netzwerkabbruch, das Ende des Ladezustands und eine intakte neue Sitzung; der JavaScript-Test prüft die Freigabe des alten Controllers. |

| 80 | Eine erfolgreich aktualisierte GitHub-Projektliste lässt eine unabhängig geladene Roadmap-Vorschau stehen. Chromium prüft, dass derselbe Prompt bei HTTP 200 erhalten bleibt und beim anschließenden echten HTTP 401 dennoch entfernt wird. |

| 81 | Der Chat-Router wertet eine nur aus Leerraum bestehende Modellantwort nicht als Erfolg. Ein API-Test mit zwei lokalen HTTP-Testdiensten prüft die Ausweichroute, die tatsächliche Weitergabe des Auftrags und getrennte Zugangsdaten. Kein externes Modell wurde aufgerufen. |

| 82 | Provider-Antworten über 1 MiB werden abgelehnt, auch wenn der abgeschnittene Anfang gültiges JSON ergibt. Echte lokale HTTP-Tests prüfen die bytegenaue Grenze und die anschließende Ausweichroute. Nicht erfolgreiche Antworten werden nicht eingelesen. |

| 83 | Chromium sendet einen Chat über den echten Go-Prozess an einen getrennten lokalen Ollama-Protokoll-Testdienst. Geprüft sind Route, Modell, übergebener Text, fehlende fremde Zugangsdaten und sichtbare Antwort. Das ist keine echte Modellinferenz. |

| 84 | Eine spät eintreffende Chatantwort löscht keinen inzwischen bearbeiteten Entwurf. Chromium hält eine echte lokale HTTP-Antwort zurück, prüft den unveränderten neuen Entwurf und gleicht den gesendeten Verlauf ab. |

| 85 | Der Chat zeigt den Wartezustand und Fehler direkt am Sendebereich an. Chromium prüft eine echte lokale HTTP-503-Kette und erfolgreiche Wiederholung mit identischem Verlauf, ohne doppelten Eintrag oder verlorenen Entwurf. |

| 86 | Ein Wechsel des Server-Zugriffstokens bricht eine laufende Chat-Anfrage ab. Chromium prüft den Browser- und Backend-Abbruch bis zum lokalen Modell-Testdienst sowie einen neuen Chat ohne alten Verlauf. |

| 87 | Für eine hängende Chat-Anfrage gibt es zusätzlich zur Server-Frist ein 60-Sekunden-Limit im Browser. Chromium prüft den Grenzwert, den erhaltenen Entwurf und erneutes Senden ohne doppelten Eintrag. |

| 88 | „Antwort abbrechen“ beendet eine laufende Chat-Anfrage, erhält den Text und führt den Fokus zum Senden zurück. Chromium prüft den Tastaturabbruch und das erneute Senden ohne zusätzlichen Verlaufseintrag der abgebrochenen Anfrage. |

| 89 | Nach einem Abbruch ruft der Router keinen weiteren Provider auf und verwirft veraltete Antworten. Ein lokaler Go-Test prüft exakt einen Transportversuch und den expliziten Abbruchstatus. |

| 90 | Die Chat-API akzeptiert genau ein vollständiges JSON-Dokument im Größenlimit. Ein Go-Test prüft gültigen Leerraum, ein zweites Dokument, ungültige Restdaten und ein zu großes Ende. Ungültige Eingaben erreichen keinen Provider. |

| 91 | Der Chat prüft das JSON-Bytebudget auch für eine einzelne Nachricht. Ein JavaScript-Test deckt die exakte Grenze und ein Byte mehr ab; Chromium prüft lokal, dass ein übergroßer Entwurf erhalten bleibt, ohne einen HTTP-Aufruf auszulösen. |

| 92 | HTTP 200 allein genügt im Chat nicht: Provider, Modell und Antworttext müssen vorhanden sein. Chromium prüft drei unvollständige Antworten ohne falschen Verlaufseintrag und eine danach erfolgreiche reale lokale Anfrage. |

| 93 | Der Chat meldet nach erfolgreicher Antwort, wenn ältere Austausche nicht an das Modell gesendet wurden. Ein Chromium-Test mit 16 echten lokalen Chat-Aufrufen prüft den sichtbaren vollständigen Verlauf und die tatsächlich übergebenen 29 Nachrichten. |

| 94 | Der Chat unterstützt Strg+Enter bzw. ⌘+Enter zum Senden, während Enter einen Zeilenumbruch erzeugt und laufende Texteingabekomposition unangetastet bleibt. Chromium prüft den mehrzeiligen Entwurf und genau einen echten Request per Strg+Enter. |

| 95 | Der Chat exportiert bestätigte Austausche lokal als UTF-8-Text, auch solche außerhalb des Modellfensters. Chromium prüft mehrzeilige Inhalte, Ausschluss von ungesendetem Entwurf und Zugriffstoken, keinen neuen Modellaufruf und deaktivierten Export nach Sitzungswechsel. |

| 96 | Die Modellliste zeigt nur Konfiguration; ein erfolgreicher Chat liefert einen getrennten Beleg für die aktuelle Sitzung. Chromium prüft, dass erneutes Auflisten keinen Modellaufruf verursacht, den Beleg nicht überschreibt und der Tokenwechsel ihn entfernt. |

| 97 | Eine neue Verbindungsprüfung oder ein Tokenwechsel bricht die alte Provider-Abfrage ab. Der JavaScript-Test erzwingt verspätete Antworten in derselben und nach einer anderen Sitzung. Zusätzlich ist der Abruf auf zehn Sekunden begrenzt. |

| 98 | Der gemeinsame Schutz für authentifizierte API-Routen setzt `Cache-Control: no-store` vor der Zugriffskontrolle. Go-Tests prüfen die Header für erfolgreiche und abgewiesene Modelllisten sowie für fehlerhafte Chat- und Roadmap-Antworten. |

| 99 | Unvollständige Antworten der Modellliste gelten nicht als Nachweis, dass keine Routen konfiguriert sind. Chromium prüft drei unvollständige Antworten, einen gültigen leeren Katalog und die erneute echte Abfrage ohne LLM-Aufruf. |

| 100 | Das Sprint-Gate prüft die lückenlose Reihenfolge und ob jeder Sprint einen konkreten Nachweistext im Laufprotokoll hat. Regressionen prüfen fehlende, doppelte, vertauschte und leere Einträge; der Abschlussmodus verlangt alle 100. |

## Abschlussprüfung

- Vollständigkeit des Protokolls: `python3 scripts/check-sprint-ledger.py --expected 100`.
- Lokal: `scripts/sprint-gate.sh --browser` auf einem sauberen Git-Stand. Geprüft werden Go-Race-Tests, Vet, Build, Browser-Logik, Roadmap-Belege und Chromium mit lokalen HTTP-Diensten bei 390 px.
- GitHub Actions sind ein separater Nachweis am exakten Stand des Draft-PRs.
- Ein lokaler Modell-Testdienst ersetzt keine echte Inferenz. Die Freigabe auf `main`, ein Release, Android-Geräteabnahme und produktive M1-Abnahme sind nicht Teil dieses Laufs.

## Ablauf

1. Den Remote-Branch mit diesem Laufdokument und den letzten Prüfergebnissen
   abrufen. Den Commit festhalten. Externe PRs können nur lesend abgeglichen werden.
2. Genau einen begrenzten, reversiblen Sprint ändern und mit einem gezielten Test
   abnehmen. Nur die dafür notwendigen Dateien committen.
3. `scripts/sprint-gate.sh` gegen den sauberen Checkout ausführen. Grüne
   lokale Prüfungen sind keine GitHub-, Container-, Geräte- oder Live-Abnahme.
   GitHub-Läufe separat an genau diesen Commit binden.
4. Ergebnis und verbleibende Grenzen protokollieren und den nächsten Sprint
   ohne künstliche Wartezeit starten. Bei Unterbrechung denselben Branch
   fortsetzen, nicht den Zähler zurücksetzen.
5. Bei wiederholtem identischem Fehler oder fehlendem unverzichtbaren Zugriff
   die belegte Ursache nennen, nicht überspringen oder einen Erfolg behaupten.
   Keine Releases, Main-Merges, Produktionsänderungen oder Mehrkosten aus
   diesem Lauf ableiten.
