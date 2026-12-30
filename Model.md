# Basketballturnier

Basketballturnier ist eine Software zur Erfassung der Ergebnisse eines
Basketballtuniers im Freundeskreis. Es handelt sich aber nicht um echtes
Basketball, sondern um ein Plastik-Spiel, bei dem es um Geschicklichkeit geht.

Es gibt immer nur ein Spiel gleichzeitig.

Es ist eine Webanwendung ohne Authentifizierung.

Es gibt eine Vorrunde und eine KO-Runde.

Die Vorrunde besteht aus einer bestimmten Anzahl an Spielrunden, bei der jeder
Spieler nach einem bestimmten System mit einem anderen Spieler spielt, mit dem
er in keiner vorherigen Runde bereits gespielt hat. Die Anzahl an Spielrunden
wird zu Beginn festgelegt. Bei einer ungeraden Anzahl an Spielern gibt es jeweils einen
Spieler, der aussetzt und ein Freilos bekommt.

In der ersten Spielrunde der Vorrunde spielt bei einer ungeraden Anzahl an
Spielern Spieler 1 gegen den vorletzten Spieler. Spieler 2 gegen den
drittletzten Spieler und so weiter. Der letzte Spieler erhält das Freilos.

Sollte es eine gerade Anzahl an Spielern geben, spielt Spieler 1 gegen den
letzten Spieler und so weiter. Niemand erhält ein Freilos.

In der zweiten Spielrunde der Vorrunde spielt der letzte Spieler gegen den
drittletzten Spieler, Spieler 1 spielt gegen die vierten Spieler von hinten und
so weiter. Der vorletzte Spieler erhält das Freilos. Die Reihenfolge der Spieler
ist damit umgekehrt.

So geht es weiter, bis die konfigurierbare Anzahl von Spielrunden erreicht ist.

Bei jedem Einzelspiel erhält der Gewinner 3 oder 2 Punkte (dies ist
konfigurierbar), der Verlierer 0 Punkte. Bei einem Unentschieden erhalten beide
Spieler je 1 Punkt. Außerdem werden für jeden Spieler die geworfenen Körbe
erfasst, ebenso die vom jeweiligen Gegner geworfenen Körbe.

Freilos bedeutet, dass der Spieler eine bestimmte fiktive Wertung erhält.
Konkret wird der Durchschitt aller von ihm geworfenen Körbe der Vorrunde
berechnet, kaufmännisch gerundet und als ein Unentschieden gewertet, also der
Korbdurchschnitt fiktiv als eigenen Körbe und als Körbe des Gegners. Es gibt
also 1 Punkt.

Die Tabelle der Vorrunde richtet sich zuerst nach den erreichten Punkten. Bei
Gleichstand entscheidet die besseren Korbdifferenz, dann die höhere eigene
Korbzahl, dann das Ergebnis der direkten Begegnung (falls es eine solche gab)
und zuletzt die Reihenfolge in der Spielerliste, wobei ein Spieler, der in der
Reihenfolge weiter vorne stand, besser ist.

Die KO-Runde geht mit dem Viertelfinale los, anschließend das Halbfinale, dann
das Spiel um Platz 3 und zuletzt das Finale. Falls es weniger als 10 Spieler
sind, entfällt das Viertelfinale und die KO-Runde beginnt direkt mit dem
Halfinale der bestehn vier der Tabelle. Über die Punkte-Tabelle der Vorrunde
wird entschieden, wer in die KO-Runde kommt. Über ein festes System wird
entschieden, welcher Tabellenplatz gegen welchen in der KO-Runde spielt.

Sollte in der KO-Runde ein Gleichstand auftreten, gilt derjenige Spieler als
Sieger, der in der Vorrunde den besseren Tabellenplatz hatte.


## Ablauf und Oberfläche

Zu Beginn werden von der Software die Namen aller Spieler erfasst. Es müssen
mindestens 5 Spieler erfasst werden. Weniger wird nicht akzeptiert. Später
können keine weiteren Spieler hinzugefügt oder entfernt werden.

Anschließend bringt die Software die Spieler in eine zufällige Reihenfolgen und
berechnet den Spielplan.

Auf der Oberfläche gibt es zwei Anzeige-Kacheln. 

Auf der ersten wird die Tabelle der Vorrunde angezeigt, daher welcher Spieler
wie viele Punkte hat, sowie weitere Daten der Spieler (Summe der geworfenen
Körbe, Summe der von den jeweiligen Gegnern geworfenen Körbe, die Korbdifferenz,
die Anzahl der geworfenen Spiele, die Anzahl der Freilose). Wenn die Vorrunde
beendet ist, werden weiter unten zusätzlich die bereits feststehenden Ergebnisse
der KO-Runde angezeigt.

Die zweite Kachel enthält die Spielliste. Für alle abgeschlossenen Spiele werde
die Daten angezeigt. Für alle zukünftigen Spiele wird angezeigt, wer gegen wen
spielen muss. Die Liste enthält sowohl die Vorrunde, als auch die KO-Runde. Für
die KO-Runde werden während der Vorrunde die Namen in Kusiv angezeigt, je nach
aktuellem Tabellenplatz. Für jedes Spiel kann über einen dezenten Edit-Button
ein Formular zur Erfassung der Daten geöffnet werden.


## Architektur

Der Server ist in Go programmiert. Über Datastar werden die Daten an den Client
übermittelt. Als Template-Engin wird Templ verwendet.

Die Daten werden im Dateisystem gespeichert. Bei jeder Änderung der Daten wird
das komplette Model als Datenblob als JSON gespeichert.

Das Model besteht aus einer Liste von Spielernamen, die zu Beginn erfasst und
durch Zufall sortiert wurde. Aus dieser berechnen sich nach dem oben beschrieben
System die einzelnen Spiele. Dies wird als Liste von Spielen im Model
gespeichert, wobei jedes Spiel Daten enthalten kann oder nicht.

Die Daten pro Spiel sind der Zeitstempel der Eingabe sowie die geworfenen Körbe
für den einen und den anderen Spieler.

Aus diesem Model berechnet sich alles andere live. Zum Beispiel die Tabelle,
oder die Spieler in der KO-Runde.

Alle Clients verbinden sich über SSE (Server Side Event) mit dem Server und
erhalten bei jeder Änderung die neu berechneten Anzeigekacheln.
