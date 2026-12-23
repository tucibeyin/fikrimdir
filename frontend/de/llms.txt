# fikrimdir

> fikrimdir ist ein erlaubnisfreies Proof-of-Work-Register, in das Ideen (Text, Bild, Audio und Kurzvideo) entweder öffentlich (PUBLIC) oder verschlüsselt (PRIVATE) in die Chain geschrieben werden. Der Coin heißt telif, das Pseudonym des Gründers ist Fuli. Das System erzeugt nur einen „registrierten Nachweis von Eigentum und Zeitpunkt“; es ersetzt kein gesetzliches Patent, Urheberrecht und keine Eigentumsübertragung.

Wichtige Fakten:
- Chain: ein von Grund auf geschriebenes UTXO-Modell, Argon2id-Proof-of-Work (speicherintensiv), Ziel-Blockzeit 10 Minuten. Das Mainnet ist live.
- telif: Kürzel TELIF; anfängliche Blockbelohnung 47.500, halbiert sich alle 210.000 Blöcke und bleibt bei 100 für immer stehen (keine feste Mengenobergrenze, die Inflation nähert sich null); der Gründeranteil von 1,05 Milliarden ist in 4 Tranchen gesperrt.
- patent: Kürzel PATENT; der zweite Coin, die Einheit für Ideen vom Typ Erfindung. Anfängliche Blockbelohnung 4.750 (ein Zehntel von telif), dieselbe Halbierung, bleibt bei 10 für immer stehen. Eine Idee vom Typ Erfindung zu schreiben verbrennt eine Anmeldegebühr von 1 PATENT; ein Erfindungseintrag trägt eine 20-jährige Laufzeitmarke (nur eine Markierung, keine gesetzliche Schutzfrist). Gründeranteil 105 Millionen, in 4 Tranchen gesperrt.
- Idee: bis zu 10 KiB Text, bis zu 12 MiB Bild oder etwa 1 Minute Clip, 1 MiB Audio. Eine PRIVATE-Idee wird verschlüsselt geschrieben und lässt sich mit REVEAL unwiderruflich öffnen; Ideen können per Atomic Swap gegen telif übertragen werden.
- Unveränderlichkeit: Eine Idee wird einmal geschrieben und bleibt (UPDATE ist deaktiviert); zur Korrektur wird eine neue Idee geschrieben, die auf die alte verweist.
- Jede Idee hat einen Chain-Zähler (Anzahl der Übertragungen und Offenlegungen).
- Schlüssel bleiben beim Nutzer: Signatur und Verschlüsselung erfolgen lokal.
- Alle 36 Blöcke (etwa sechs Stunden) wird der Zustand der Chain mit OpenTimestamps in Bitcoin zeitgestempelt.

## Dokumente
- [Alle Dokumente in einer Datei (llms-full.txt)](https://fikrimdir.com/de/llms-full.txt): die Rohtexte der verfügbaren Dokumente hintereinander
- [Whitepaper (HTML)](https://fikrimdir.com/de/whitepaper.html): die vollständige Beschreibung des Protokolls
- [telif-Coin-Whitepaper](https://fikrimdir.com/de/whitepaper-telif.html): das mathematische Modell von telif (Ausgabe, Tail-Belohnung, Inflation, ASERT, Sicherheit; Formeln und Diagramme)
- [patent-Coin-Whitepaper](https://fikrimdir.com/de/whitepaper-patent.html): das mathematische Modell von patent (Erhaltung je Asset, Gebühr und Verbrennung, Laufzeitmarke, Priorität)
- [Quellcode (GitHub, MIT)](https://github.com/tucibeyin/fikrimdir): chain/ (Go), backend/, frontend/, docs/
- [Mining und Download](https://fikrimdir.com/de/indir.html): die Binärdateien fkmd (Node/Miner) und fkm (Wallet), sha256-Prüfsummen, Schnellstart, Betrieb eines Archiv-Nodes (Speicher, Befehl, systemd)
- [Anleitung](https://fikrimdir.com/de/howto.html): an einer Beispielidee (Text + Audio + Clip): lesen, anhören, API-Abfragen, Beweise prüfen, Gedicht, Lied, Film oder Beitrag schreiben, Übertragung und Tausch
- [Gründungsidee](https://fikrimdir.com/de/kurucu-fikir.html): warum das Projekt gegründet wurde

## Werkzeuge
- [Startseite](https://fikrimdir.com/de/): Überblick, FAQ, Mining
- [Chain-Zusammenfassung](https://fikrimdir.com/de/zincir): aktuelle Höhe, neueste Blöcke, Anzahl der Ideen, Bitcoin-Anker; HTML ohne Skripte, Markdown mit `Accept: text/markdown`
- [Chain-Explorer](https://fikrimdir.com/de/explorer.html): Blöcke, Adressen, Ideenabfrage (nur lesend, benötigt Skripte)
- [Browser-Wallet](https://fikrimdir.com/de/wallet.html): ohne Konto, Wiederherstellungsphrase mit 24 Wörtern, Schlüssel verlassen den Browser nie (WebAssembly). Kommandozeilen-Wallet: auf der Download-Seite (`fkm new`). Einen Bereich zum Teilen von Ideen (Mitgliedschaft) gibt es noch nicht.

## Kontakt
- E-Mail: iletisim@fikrimdir.com

## Hinweis
- Dies ist keine Anlageberatung; der Wert von telif ist nicht garantiert.
- Sprache: Deutsch. Maßgeblich ist die türkische Fassung: https://fikrimdir.com/llms.txt
