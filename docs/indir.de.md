# Mining und Download

Diese Seite stellt die beiden Programme bereit, die du brauchst, um dem fikrimdir-Netzwerk beizutreten: **fkmd** (Node und Miner) und **fkm** (Wallet und Kommandozeile). Beide sind in jedem Archiv enthalten. Das Netzwerk ist erlaubnisfrei: Von niemandem ist eine Erlaubnis oder ein Konto nötig.

## So verdienst du dein erstes telif

telif wird **nicht verteilt**, Blöcke sind seine einzige Quelle. Der Weg zum ersten telif ist das Mining: Ein Miner, der einen Block findet, erhält die Blockbelohnung (derzeit 47.500 TELIF) auf seine Adresse; die Belohnung wird nach 100 Blöcken ausgebbar. Argon2id braucht pro Versuch 16 MiB Speicher, daher genügt ein gewöhnlicher Prozessor; Grafikkarten oder Spezialhardware bringen keinen Vorteil.

Eine kleine Idee (Text und kleines Bild, bis 64 KiB) braucht kein telif; es wird nur ein kleiner Proof-of-Work gelöst. Du musst also nicht erst telif verdienen, um mit dem Schreiben von Ideen zu beginnen.

## Download

| System | Datei | SHA-256 |
|---|---|---|
| Linux (x86-64) | [fikrimdir-linux-amd64.tar.gz](/indir/fikrimdir-linux-amd64.tar.gz) | `707b546d91c3c8f0e3aba340a17fb785f111d15b219eab88289b6ddb615107bf` |
| Linux (ARM64) | [fikrimdir-linux-arm64.tar.gz](/indir/fikrimdir-linux-arm64.tar.gz) | `b6af46c90bd01fbe6940a54a1058c1369234b09f859d6e47bb4edead64aeb99e` |
| macOS (Apple Silicon) | [fikrimdir-darwin-arm64.tar.gz](/indir/fikrimdir-darwin-arm64.tar.gz) | `d2a4e67ec2e510129d1b4281a3225875d14fb501eddbe2bc99bb854ee4c7afc5` |
| macOS (Intel) | [fikrimdir-darwin-amd64.tar.gz](/indir/fikrimdir-darwin-amd64.tar.gz) | `2246e8d1a6be532357ff7de8cd5ba45ed1cced6cc2a651e5db824e5686ae9a53` |
| Windows (x86-64) | [fikrimdir-windows-amd64.zip](/indir/fikrimdir-windows-amd64.zip) | `2458b0e23f85b02c96efd7aa5b99118965208597391b18d7b9cfb2743516cf6a` |

Version: 29.12.2026 (aktualisierte `fkm`-Befehle `list`/`balance`/`show`/`verify-proof`, sicheres Schreiben der Wallet-Datei, Fallback für mehrere `-checkpoints-url`). Alle Prüfsummen in einer Datei: [SHA256SUMS](/indir/SHA256SUMS) (Signatur: [SHA256SUMS.sig](/indir/SHA256SUMS.sig)).

## Prüfen: gegen gefälschte Software

Lade nur von **fikrimdir.com** herunter. Ähnliche Adressen (etwa fikrimdir, fikirmdir, fikrimdir.net) in Suchergebnissen, Werbung, E-Mails oder Chats stammen nicht von uns. Wir fragen nie nach deiner Wiederherstellungsphrase mit 24 Wörtern, deinem Passwort oder deinem privaten Schlüssel; wer das tut, ist ein Betrüger.

**1. Prüfsumme.** Prüfe, dass die Datei beim Download nicht beschädigt wurde: unter Linux `sha256sum -c SHA256SUMS`, unter macOS `shasum -a 256 -c SHA256SUMS`, unter Windows `certutil -hashfile fikrimdir-windows-amd64.zip SHA256` (der ausgegebene Wert muss mit der Tabelle oben übereinstimmen).

**2. Signatur.** Die Prüfsummendatei [SHA256SUMS](/indir/SHA256SUMS) ist mit unserem Schlüssel signiert ([SHA256SUMS.sig](/indir/SHA256SUMS.sig)). Selbst wenn der Server kompromittiert würde, kann ein Angreifer keine gültige Signatur erzeugen; das ist daher der eigentliche Schutz. Das mit Linux, macOS und Windows 10+ gelieferte `ssh-keygen` genügt:

```
curl -O https://fikrimdir.com/indir/SHA256SUMS
curl -O https://fikrimdir.com/indir/SHA256SUMS.sig
curl -o allowed_signers https://fikrimdir.com/indir/allowed_signers
ssh-keygen -Y verify -f allowed_signers -I fikrimdir -n fikrimdir-release -s SHA256SUMS.sig < SHA256SUMS
```

Die Ausgabe muss mit `Good "fikrimdir-release" signature` beginnen. Der Fingerabdruck des Signaturschlüssels (ed25519):

```
SHA256:tF3I8bUZy5tyhdm11w0SdGnmAUJJStR2UEJ5hPXrBuU
```

Die einzige Zeile der Datei `allowed_signers` lautet wie folgt; vergleiche sie mit dieser Seite oder einem anderen Kanal (zum Beispiel durch Bestätigung über [iletisim@fikrimdir.com](mailto:iletisim@fikrimdir.com)):

```
fikrimdir namespaces="fikrimdir-release" ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIDb7AOQZrcpFqXRxYZKY4dE9a7hARAsJBVJbBdL702TL
```

Die Programme sind noch nicht vom Betriebssystem signiert (keine Apple-/Microsoft-Codesignatur): macOS warnt beim ersten Start möglicherweise (`xattr -d com.apple.quarantine fkm fkmd`), und Windows SmartScreen meldet eventuell „unbekannter Herausgeber“. Deshalb sind die beiden obigen Prüfungen wichtig.

## Quellcode und Selbstbau

Der gesamte Quellcode ist öffentlich (MIT-Lizenz): <https://github.com/tucibeyin/fikrimdir>. Die Binärdateien dieser Version wurden aus dem Commit `b81198d` gebaut. Du kannst den Code prüfen und selbst bauen (Go 1.24):

```
git clone https://github.com/tucibeyin/fikrimdir
cd fikrimdir/chain
go test ./...
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkmd ./cmd/fkmd
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkm  ./cmd/fkm
```

Eine selbst gebaute Binärdatei tritt demselben Netzwerk mit denselben Regeln bei wie die heruntergeladene. Die Konsensregeln stehen im [Protokoll-Whitepaper](/whitepaper.html).

## Wallet erstellen

```
./fkm new
```

Der Befehl fragt nach einem Passwort und gibt eine **Wiederherstellungsphrase mit 24 Wörtern** aus. Schreibe sie auf Papier und teile sie mit niemandem: Verlierst du sie, kann niemand auf dein telif und deine Ideen zugreifen, und wir können sie auch nicht wiederherstellen. Die letzte Zeile der Ausgabe ist deine Adresse (`fkm1…`); sie lässt sich später auch mit `./fkm addr` anzeigen. Die Wallet-Datei liegt mit deinem Passwort verschlüsselt unter `~/.fkm/wallet.json`.

## Node und Miner starten

```
./fkmd -net mainnet -data ./fikrimdir-daten \
  -seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717,45.146.252.165:7717 \
  -mine -miner fkm1...deineadresse
```

- `-miner` ist die Adresse, auf die die Belohnung geschrieben wird.
- Der Node lädt die Chain von seinen Peers herunter und prüft sie; die erste Synchronisierung kann etwas dauern. Den Status siehst du, indem du in einem anderen Fenster `./fkm status` eingibst (Höhe, Anzahl der Peers).
- Damit sich andere mit dir verbinden können, füge `-listen 0.0.0.0:7717` hinzu und öffne Port 7717/tcp; hinter einem Modem ist das nicht nötig, das Mining funktioniert trotzdem.
- Um an den Bitcoin-Anker gebundene Checkpoints anzuwenden, kannst du `-checkpoints ./checkpoints.txt -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints` hinzufügen.
- Beende den Node vor dem Herunterfahren mit Strg+C; er macht dort weiter, wo er aufgehört hat, solange das Datenverzeichnis nicht gelöscht wird.

Dein Guthaben siehst du mit `./fkm balance`. Willst du nur die Wallet nutzen, ohne einen eigenen Node zu betreiben, füge den `fkm`-Befehlen `-rpc https://fikrimdir.com/api/rpc` hinzu.

## Einen Node betreiben, der die Kette speichert (Archiv-Node)

Damit das Netz am Leben bleibt, braucht es Nodes mit einer vollständigen Kopie der Kette; dafür müssen Sie nicht minen. Ein Voll-Node lädt alle Blöcke (einschließlich Text-, Bild- und Audioinhalten der Ideen) herunter, prüft sie gegen die Regeln und speichert sie; es gibt kein Pruning. So können Sie auch den Beweis Ihrer eigenen Ideen prüfen, ohne jemandem zu vertrauen.

**Speicherplatz.** Heute ist die Kette wenige MB groß. Das Wachstum hängt von der Nutzung ab: wenige GB pro Jahr bei reinen Textideen, hunderte GB, wenn Bilder, Audio und Clips zunehmen; bei 16 MiB je Block liegt die theoretische Obergrenze bei etwa 840 GB pro Jahr. Für ein dauerhaftes Archiv beginnen Sie mit mindestens 100 GB Speicher und beobachten das Wachstum. 1 GB RAM (mit Swap) reicht, 2 GB sind komfortabel. Die CPU spielt kaum eine Rolle (eine 16-MiB-Argon2id-Prüfung je Block).

**Befehl** (ohne Miner; mit `-listen` und offenem Port 7717/tcp können auch andere die Kette von Ihnen laden, hinter einem Heimrouter sind diese beiden Einstellungen nicht nötig):

```
./fkmd -net mainnet -data /var/lib/fikrimdir-veri \
  -listen 0.0.0.0:7717 \
  -seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717,45.146.252.165:7717 \
  -checkpoints /var/lib/fikrimdir-veri/kontrol-noktalari.txt \
  -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints
```

**Dauerhaft laufen lassen (Linux, systemd).** Nach dem Anlegen eines Benutzers `fikrimdir` und des Datenverzeichnisses in `/etc/systemd/system/fikrimdir-node.service`:

```
[Unit]
Description=fikrimdir node
After=network-online.target

[Service]
User=fikrimdir
ExecStart=/usr/local/bin/fkmd -net mainnet -data /var/lib/fikrimdir-veri -listen 0.0.0.0:7717 -seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717,45.146.252.165:7717 -checkpoints /var/lib/fikrimdir-veri/kontrol-noktalari.txt -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
```

Danach `sudo systemctl enable --now fikrimdir-node`.

**Prüfen.** `./fkm status` zeigt Höhe und Peer-Zahl; vergleichen Sie die Höhe mit <https://fikrimdir.com/api/v1/chain/status>: gleich oder wenige Blöcke Abstand. Die erste Synchronisation dauert je nach Kettengröße Minuten bis Stunden. Überwachen Sie den Speicher mit `df -h`. Selbst wenn das Datenverzeichnis gelöscht wird, lädt sich die Kette von Peers neu; wichtig sind Ihr Wallet und Ihre 24 Wörter (sie liegen getrennt, nicht im Datenverzeichnis des Nodes).

**In die Liste aufnehmen lassen.** Wenn Sie einen öffentlichen, dauerhaft laufenden Node betreiben und als Start-Peer (Seed) gelistet werden möchten, schreiben Sie Ihre Adresse (`IP:7717`) an [iletisim@fikrimdir.com](mailto:iletisim@fikrimdir.com).

## Eine Idee schreiben

```
./fkm mint -public -text "Meine Idee ist hier."
```

Gibst du `-public` nicht an, wird die Idee standardmäßig verschlüsselt (PRIVATE) geschrieben. Für Bild und Audio dienen `-image` und `-audio`, für Verweise auf andere Ideen `-ref`. Alle Befehle siehst du mit `./fkm`. Eine geschriebene Idee ist in der Chain dauerhaft und kann nicht gelöscht werden.

## Ehrliche Grenzen

- Das Netzwerk ist neu und hat wenige Miner; in den ersten Tagen kann die Blockzeit über dem Ziel (10 Minuten) liegen. Warte bei wertvollen Transaktionen auf einige Blockbestätigungen.
- Dies ist die erste Version, und die Software wurde noch nicht breit getestet. Die Nutzung erfolgt auf eigene Verantwortung.
- telif und patent sind nur Einheitennamen; sie begründen kein gesetzliches Urheberrecht und keine Patenteintragung und sind keine Anlageberatung.
- Probleme melden: [iletisim@fikrimdir.com](mailto:iletisim@fikrimdir.com).
