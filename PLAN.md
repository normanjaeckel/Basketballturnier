# Entwicklungsplan: Basketballturnier

Dieser Plan beschreibt die schrittweise Umsetzung der Webanwendung **Basketballturnier** gemäß der Spezifikation in `Model.md`.

## Tech-Stack & Architektur-Überblick

- **Backend:** Go (`net/http` / Standardbibliothek)
- **Templates:** `templ` (`github.com/a-h/templ`)
- **Frontend / Reaktivität:** Datastar (SSE-Updates für alle verbundenen Clients)
- **Persistenz:** Einzelnes JSON-Datenblob im Dateisystem (atomares Schreiben bei jeder Änderung)
- **Zustand:** Ein zentrales Turnier-Model im Speicher (geschützt via `sync.RWMutex`), aus dem Tabelle, Freilos-Wertungen und KO-Paarungen bei jeder Anfrage bzw. Änderung live berechnet werden.

---

## Schritt 1: Projektsetup & Grundstruktur

1. **Go-Modul initialisieren**
   - `go mod init ...` im Projektverzeichnis anlegen.
   - Abhängigkeiten hinzufügen:
     - `github.com/a-h/templ`
     - Offizielles Datastar Go-SDK (z. B. `github.com/starfederation/datastar-go`) bzw. Einbindung des Datastar-Client-Scripts im HTML-Head (lokal eingebettet oder per CDN).
2. **Verzeichnisstruktur anlegen**
   - `cmd/server/main.go` – Einstiegspunkt, HTTP-Server, Konfiguration (Port, Dateipfad für `tournament.json`, Konstante `PreliminaryRounds = 6`).
   - `internal/model/` – Datenstrukturen (`Tournament`, `Game`, `PlayerStats`, `Standing`, etc.) und JSON-Persistenz.
   - `internal/tournament/` – Spielplan-Generierung, Live-Berechnung von Tabelle, Freilosen und KO-Runde.
   - `internal/sse/` – Hub/Broker zur Verwaltung offener SSE-Verbindungen und Broadcast bei Model-Änderungen.
   - `internal/web/` – HTTP-Handler (Startseite, Spieler-Setup, Ergebnis-Eingabe/Bearbeitung, SSE-Endpunkt) und `templ`-Templates (`*.templ` + generierte `*_templ.go`).
3. **Konstanten definieren**
   - `PreliminaryRounds = 6` (konfigurierbare Anzahl der Vorrunden-Spielrunden).
   - `MinPlayers = 5`.
   - `QuarterfinalMinPlayers = 10`.

---

## Schritt 2: Datenmodell & JSON-Persistenz (`internal/model`)

1. **Persistiertes Model definieren** (entspricht genau dem JSON-Blob):
   - `Players []string`: Zu Beginn erfasste und einmalig zufällig gemischte Spielernamen. Der Index (`0..N-1`) legt sowohl die initiale Spielplan-Zuordnung als auch den letzten Tiebreaker fest (höherer Index = weiter hinten in der Liste = besser).
   - `PreliminaryRounds int`: Verwendete Rundenzahl (aus der Konstante übernommen, damit laufende Turniere konsistent bleiben).
   - `Games []Game`: Alle Spiele (Vorrunde + KO-Runde) als geordnete Liste.
   - `Game`:
     - `ID string` (eindeutig, z. B. `"vr-1-0"`, `"kf-vf-1"`, `"kf-hf-1"`, `"kf-p3"`, `"kf-finale"`)
     - `Phase string` (`"preliminary"`, `"quarterfinal"`, `"semifinal"`, `"third_place"`, `"final"`)
     - `Round int` (Rundennummer in der Vorrunde, `1..PreliminaryRounds`)
     - `PlayerAIndex *int` / `PlayerBIndex *int` (in der Vorrunde fest gesetzt; in der KO-Runde optional/abgeleitet oder nach Feststehen fixiert – siehe Hinweis zu Live-Berechnung)
     - `IsBye bool` (optional bzw. Freilose explizit pro Runde mitführen, um die Anzeige in der Spielliste und die Anzahl der Freilose eindeutig zu machen)
     - `ScoreA *int`, `ScoreB *int` (`nil`, solange noch kein Ergebnis eingetragen wurde)
     - `EnteredAt *time.Time` (Zeitstempel der Eingabe/Aktualisierung)
2. **Dateisystem-Persistenz implementieren**:
   - `Load(path string) (*Tournament, error)`: Lädt das JSON-Blob beim Serverstart, falls vorhanden. Wenn die Datei noch nicht existiert, startet die Anwendung in der Einrichtungsphase.
   - `Save(path string, t *Tournament) error`: Schreibt das komplette Model als JSON atomar (erst in temporäre Datei schreiben, danach `os.Rename`), um Datenverlust bei Abstürzen zu vermeiden.
   - Thread-Sicherheit über einen Store mit `sync.RWMutex`.

---

## Schritt 3: Spielplan-Logik der Vorrunde (`internal/tournament`)

1. **Spieler-Setup & Zufallsreihenfolge**
   - Validierung: Mindestens 5 Spielernamen, keine leeren Namen, Leerzeichen trimmen (optional Duplikate prüfen/verhindern).
   - Zufällige Permutation via `math/rand/v2` (`rand.Shuffle`).
2. **Vorrunden-Algorithmus (Kreismethode / Berger-Variante gemäß `Model.md`)**
   - **Ungerade Spieleranzahl ($N$ ungerade):**
     - Es gibt $N$ Positionen im Kreis, die in jeder Runde um 1 Stelle rotieren (Start-Bye bei Spieler $N$, dann $N-1$, $N-2$, ...).
     - Runde 1: Spieler `0` vs `N-2`, `1` vs `N-3`, ...; Spieler `N-1` erhält Freilos.
     - Runde 2: Spieler `N-1` vs `N-3`, `0` vs `N-4`, ...; Spieler `N-2` erhält Freilos.
     - Allgemein für Runde $r$ ($0$-basiert): Freilos hat Index `(N - 1 - r) mod N`; die übrigen $N-1$ Spieler werden symmetrisch um diese Position gepaart.
   - **Gerade Spieleranzahl ($N$ gerade):**
     - Runde 1: Spieler `0` vs `N-1`, `1` vs `N-2`, ... (kein Freilos).
     - Folgerunden: Ein Spieler wird fixiert (z. B. `N-1` oder `0`), die übrigen $N-1$ Spieler rotieren, sodass in jeder Runde jeder gegen einen neuen Gegner spielt.
   - **Wichtiger Randfall (im Code sauber behandeln):**
     - Bei $N = 5$ (maximal 4 verschiedene Gegner, nach 5 Runden hat jeder 1× ausgesetzt und gegen alle gespielt) oder $N = 6$ (maximal 5 verschiedene Gegner) übersteigt `PreliminaryRounds = 6` die Anzahl möglicher eindeutiger Paarungen.
     - Festlegen und dokumentieren, ob bei $N < 7$ (bzw. $N$ gerade $< 7$) nach den eindeutigen Runden entweder die Rundenanzahl auf das eindeutige Maximum begrenzt wird (`min(PreliminaryRounds, maxUniqueRounds)`) oder die Rotation fortgesetzt wird. (Empfehlung: Explizit prüfen und klar kommentieren, da die Spec sagt "mit dem er in keiner vorherigen Runde bereits gespielt hat" und "zunächst von 6 Spielrunden aus").
3. **Unit-Tests für den Spielplan**
   - Tests für $N = 5, 6, 7, 8, 9, 10, 11$ Spieler:
     - Keine doppelten Paarungen innerhalb der eindeutigen Runden.
     - Bei ungeradem $N$: Exakt 1 Freilos pro Runde, rotierend.
     - Bei geradem $N$: 0 Freilose.
     - Runde 1 und Runde 2 entsprechen exakt den Beispielen aus `Model.md`.

---

## Schritt 4: Live-Berechnung von Tabelle, Freilosen & KO-Runde

Alles wird bei Bedarf (oder nach jeder Änderung) rein aus `Players` und `Games` berechnet:

1. **Vorrunden-Statistik pro Spieler**
   - Reale abgeschlossene Vorrundenspiele (`!IsBye && ScoreA != nil && ScoreB != nil`):
     - Geworfene Körbe (`BasketsFor`), Gegener-Körbe (`BasketsAgainst`), gespielte Spiele (`GamesPlayed`).
     - Punkte: Sieg = `3`, Unentschieden = `1`, Niederlage = `0`.
   - **Freilos-Berechnung (live & kaufmännisch gerundet):**
     - Für jeden Spieler wird der Durchschnitt seiner in der Vorrunde selbst geworfenen Körbe berechnet: `sum(realBasketsFor) / gamesPlayed`.
     - Kaufmännische Rundung (`math.Round` bei nicht-negativen Werten). Bei `gamesPlayed == 0` ist der Durchschnitt `0`.
     - Für jedes Freilos des Spielers (wenn die zugehörige Runde erreicht/berücksichtigt wird bzw. für die Vorrunden-Wertung – Details klären: zählt ein Freilos erst, wenn die Runde an der Reihe ist/abgeschlossen ist, oder von Beginn an? Empfehlung: Sobald die jeweilige Spielrunde beendet ist oder direkt als Freilos-Wertung mit aktuellem Schnitt; in jedem Fall konsistent halten und in Unit-Tests absichern):
       - `+1` Punkt (Unentschieden)
       - `+avg` zu `BasketsFor` und `+avg` zu `BasketsAgainst` (Korbdifferenz ändert sich dadurch um `0`)
       - `Byes++` (separater Zähler „Anzahl der Freilose“, getrennt von „Anzahl der geworfenen Spiele“).
2. **Tabellen-Sortierung (Vorrunde)**
   1. Punkte (absteigend)
   2. Korbdifferenz (`BasketsFor - BasketsAgainst`, absteigend)
   3. Eigene geworfene Körbe (`BasketsFor`, absteigend)
   4. Ursprüngliche Position in `Players` (absteigend – höherer Index = weiter hinten in der Liste = besser).
3. **KO-Runden-Logik**
   - Prüfung `IsPreliminaryFinished`: Alle realen Vorrundenspiele haben ein Ergebnis (`ScoreA != nil && ScoreB != nil`).
   - **Paarungssystem (fest nach Tabellenplatz):**
     - Bei `len(Players) >= 10` (ab Viertelfinale):
       - VF1: Platz 1 vs Platz 8
       - VF2: Platz 4 vs Platz 5
       - VF3: Platz 2 vs Platz 7
       - VF4: Platz 3 vs Platz 6
       - HF1: Sieger VF1 vs Sieger VF2
       - HF2: Sieger VF3 vs Sieger VF4
       - Spiel um Platz 3: Verlierer HF1 vs Verlierer HF2
       - Finale: Sieger HF1 vs Sieger HF2
     - Bei `len(Players) < 10` (direkt Halbfinale):
       - HF1: Platz 1 vs Platz 4
       - HF2: Platz 2 vs Platz 3
       - Spiel um Platz 3: Verlierer HF1 vs Verlierer HF2
       - Finale: Sieger HF1 vs Sieger HF2
   - **Unentschieden in der KO-Runde:**
     - Bei Gleichstand (`ScoreA == ScoreB`) gewinnt der Spieler mit dem **schlechteren Vorrunden-Tabellenplatz** (größere Platzierungsnummer, z. B. Platz 4 schlägt Platz 1).
   - **Darstellung vor Abschluss der Vorrunde:**
     - Solange `IsPreliminaryFinished == false`, werden die Namen der potenziellen KO-Teilnehmer anhand der aktuellen Vorrundentabelle ermittelt und in der Spielliste *kursiv* dargestellt (für spätere KO-Runden wie HF/P3/Finale bei ungespielten Vorrunden z. B. Platzhalter wie „Sieger VF 1“ oder projezierte Sieger gemäß Spec).
     - Ergebnisse für KO-Spiele können erst erfasst werden, wenn die Vorrunde beendet ist und beide Teilnehmer feststehen.
4. **Unit-Tests für Wertung & KO-System**
   - Freilos-Durchschnitt (kaufmännische Rundung: `x.5` rundet auf).
   - Alle 4 Tiebreaker-Ebenen in der Vorrunden-Tabelle.
   - KO-Turnierbaum für `< 10` und `>= 10` Spieler inkl. Unentschieden-Regel (schlechterer Vorrundenplatz gewinnt).

---

## Schritt 5: Templates & UI mit `templ` + Datastar (`internal/web`)

1. **Basis-Layout (`layout.templ`)**
   - HTML5-Grundgerüst, Datastar-Script, sauberes CSS (responsive Grid für die 2 Kacheln nebeneinander bzw. untereinander auf kleinen Bildschirmen).
   - SSE-Verbindung beim Laden der Seite via Datastar (`data-init="@get('/events')"`), sodass alle Clients automatisch Live-Updates erhalten.
2. **Ansicht 1: Spieler-Erfassung (vor Turnierstart)**
   - Eingabeformular für Spielernamen (dynamisches Hinzufügen von Eingabefeldern per Datastar oder kommagetrennte/zeilenweise Liste + einzelne Felder).
   - Client- & Server-seitige Validierung: mindestens 5 Spieler; klare Fehlermeldung bei `< 5` Spielern.
   - Button „Turnier starten“ → mischt Spieler, erzeugt Spielplan, speichert JSON, informiert alle verbundenen Clients via SSE.
3. **Ansicht 2: Turnier-Dashboard (2 Kacheln)**
   - **Kachel 1 – Tabelle & KO-Ergebnisse (`tile_standings.templ`):**
     - Tabelle der Vorrunde mit Spalten: Platz, Spieler, Punkte, Körbe+, Körbe-, Differenz, Spiele, Freilose.
     - Unterhalb der Tabelle (nur sichtbar, wenn Vorrunde beendet ist): bereits feststehende Ergebnisse der KO-Runde (z. B. Ergebnisse von VF, HF, Spiel um Platz 3, Finale sowie die finalen Turnierplatzierungen, sobald bekannt).
   - **Kachel 2 – Spielliste (`tile_games.templ`):**
     - Alle Spiele der Vorrunde (inkl. Hinweis auf Freilos pro Runde) und der KO-Runde.
     - Abgeschlossene Spiele: Beide Spieler, Ergebnis (`Körbe A : Körbe B`), ggf. Hervorhebung des Siegers (inkl. Hinweis bei KO-Gleichstandsregel).
     - Zukünftige Spiele: Anzeige `Spieler A vs. Spieler B` (bei KO-Spielen während laufender Vorrunde Namen *kursiv*).
     - Dezenter Edit-Button pro Spiel (aktiv für Vorrundenspiele sowie für KO-Spiele, deren Teilnehmer feststehen).
     - Inline- oder Modal-Formular (über Datastar-Signale gesteuert) zum Erfassen/Ändern der geworfenen Körbe für beide Spieler.
     - Hinweis: Beim Editieren bleiben laufende Eingaben lokal im Client erhalten bzw. das Formular wird sauber über Datastar-Signale gesteuert, sodass SSE-Updates anderer Clients das geöffnete Eingabeformular nicht unerwartet zerstören.

---

## Schritt 6: HTTP-Endpunkte & SSE-Broadcast (`internal/sse` & `internal/web`)

1. **SSE-Broker (`internal/sse`)**
   - Verwaltet eine Map aktiver Client-Channels (`chan []byte` oder `chan struct{}`).
   - `Subscribe()` / `Unsubscribe()` mit sauberer Bereinigung über `r.Context().Done()`.
   - `Broadcast()`: Sendet bei jeder Zustandsänderung (Turnierstart, Spielergebnis gespeichert/editiert) ein Signal an alle verbundenen Clients, woraufhin über Datastar `PatchElements` (Merge Fragments) die aktualisierte Ansicht (Setup → Dashboard bzw. beide Kacheln) ausgeliefert wird.
2. **HTTP-Routen**
   - `GET /` – Rendert je nach Turnierstatus die Spieler-Erfassung oder das 2-Kacheln-Dashboard.
   - `GET /events` – SSE-Stream für Datastar; sendet initial (oder bei jedem Event) die aktuellen HTML-Fragmente an den Client.
   - `POST /tournament/start` – Validiert >= 5 Spieler, startet Turnier, persistiert JSON, triggert SSE-Broadcast.
   - `POST /games/{id}/score` – Validiert Eingabe (nicht-negative ganze Zahlen, Spiel darf bearbeitet werden), setzt `ScoreA`, `ScoreB` und `EnteredAt = time.Now()`, persistiert JSON, triggert SSE-Broadcast.

---

## Schritt 7: Integration, Edge Cases & Verifikation

1. **Edge Cases prüfen**
   - Gleichzeitiges Öffnen mehrerer Browser-Tabs/Geräte: Änderungen in Tab A erscheinen sofort in Tab B.
   - Server-Neustart mitten im Turnier: Zustand wird vollständig aus der JSON-Datei wiederhergestellt.
   - Nachträgliches Bearbeiten eines Vorrundenspiels: Freilos-Durchschnitte, Vorrundentabelle und (falls noch nicht gespielte) KO-Paarungen werden sofort neu berechnet. Was passiert, wenn ein Vorrundenspiel nachträglich geändert wird, nachdem bereits KO-Spiele eingetragen wurden? -> Im Plan/Code definieren (z. B. Editieren der Vorrunde sperren, sobald das erste KO-Spiel eingetragen ist, um Inkonsistenzen zu vermeiden).
   - Bearbeiten von nicht-negativen Korbanzahlen (`0` ist gültig!).
2. **Tests & manueller Durchlauf**
   - `go test ./...` für alle Logik- und Persistenz-Tests.
   - `templ generate` und `go build ./...` prüfen.
   - End-to-End-Test im Browser mit:
     - Turnier mit 5 oder 7 Spielern (ungerade, mit Freilosen, ohne Viertelfinale).
     - Turnier mit 10 Spielern (gerade, ohne Freilose, mit Viertelfinale).
     - Unentschieden in Vorrunde und in KO-Runde testen.
     - Multi-Client-SSE-Test in zwei parallelen Browserfenstern.
