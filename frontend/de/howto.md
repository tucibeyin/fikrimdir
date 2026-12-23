# Anleitung: Idee schreiben, abfragen, prüfen

Diese Seite zeigt am Beispiel **einer einzigen Idee** (Text + Audio + Clip), wie fikrimdir benutzt wird: wie man eine Idee liest, anhört und abfragt, wie man beweist, dass sie in der Kette steht, wie man ein eigenes Gedicht, Lied, einen Film oder einen Beitrag schreibt und wie man die Münze verwendet.

## Was ist eine Idee

Jeder in die Kette geschriebene Eintrag ist eine **Idee** und liegt vollständig in der Transaktion; es gibt keinen separaten Dateiserver.

| Teil | Grenze |
|---|---|
| Text | bis zu 10 KiB (UTF-8) |
| Öffentliche Notiz | bis zu 512 Byte (bleibt auch bei verschlüsselter Idee öffentlich) |
| Bild oder Clip | bis zu 12 MiB; WebP, JPEG, PNG, GIF oder etwa 1 Minute WebM |
| Audio | bis zu 1 MiB; Ogg/Opus oder WAV |
| Verweise (`-ref`) | bis zu 16 Zeiger auf andere Ideen; für Filme, Serien, Sammlungen und Zitate |

Eine Idee wird in einem von zwei Modi geschrieben. Eine **PUBLIC**-Idee ist offen: Wer ihre Kennung kennt, kann sie lesen. Eine **PRIVATE**-Idee wird verschlüsselt geschrieben (Standard): Nur der Schlüsselinhaber liest sie; öffnet er sie mit `reveal`, sehen sie alle. Eine Idee wird einmal geschrieben und kann weder gelöscht noch geändert werden; zur Korrektur schreibt man eine neue Idee, die auf die alte verweist.

## Wofür ist das gut? Ein Beispiel aus der Praxis

Eine Produzentin teilt einen einminütigen Kurzfilm in sozialen Medien. Drei Wochen später entfernt die Plattform das Video wegen einer „Urheberrechtsbeschwerde“; jemand anderes lädt dasselbe Video von seinem Konto unter eigenem Namen hoch. Was hat die Produzentin? Die Datei liegt auf ihrem Rechner, aber es gibt keinen neutralen Beleg dafür, dass sie es zuerst und an diesem Datum gemacht hat.

Hätte sie den Clip vor dem Teilen in die Kette geschrieben, hätte sie:

- **Den Clip selbst**, plattformunabhängig und unlöschbar in der Kette.
- **Wann er geschrieben wurde**: den Block, in den der Eintrag einging, und die danach hinzugekommenen, in Bitcoin zeitgestempelten Blöcke. Dieser Zeitnachweis beruht auf Mathematik, nicht auf unserem Server.
- **Mit wessen Schlüssel er geschrieben wurde**: nur der Schlüsselinhaber kann den Eintrag signieren.
- **Ein Beweispaket**: Im Streitfall übergibt man eine einzige Datei; die Gegenseite prüft sie mit `fkm verify-proof` auf dem eigenen Rechner, ohne uns zu vertrauen.

Dieselbe Logik gilt in anderen Fällen:

- **Ein Lied, Gedicht oder Foto**: vor der Veröffentlichung geschrieben, sodass man später sagen kann „das hatte ich an diesem Datum“.
- **Ein Geschäftsgeheimnis oder eine Erfindung**: als PRIVATE geschrieben; der Inhalt ist verschlüsselt und unlesbar, aber Existenz und Zeitpunkt sind bewiesen. Bei Bedarf wird er mit `reveal` geöffnet.
- **Kaufen und Verkaufen**: Eigentum geht per Signatur auf andere über und wird mit `swap` atomar gegen einen Preis übergeben.
- **Sammlungen und Zitate**: Ein Film verweist mit `-ref` auf viele Clips; so ist sichtbar, welcher Teil wem gehört.

**Wofür es nicht taugt:** Die Kette sagt nicht, dass eine Idee **originell** ist. Wer einen Ausschnitt aus dem Film eines anderen vor diesem in die Kette schreibt, wird nicht dessen Eigentümer; er hat nur gesagt „ich habe diese Bits zuerst in die Kette geschrieben“. Ein Eintrag in der Kette gewährt kein gesetzliches Urheber- oder Patentrecht; er ist ein starker **Beleg**, entscheiden muss weiterhin ein Gericht. Am besten nutzen Sie ihn also, um eigene Werke vor der Veröffentlichung festzuhalten.

## Beispiel: Text, Audio und Clip in einer Idee

Das Beispiel auf dieser Seite ist `walk_away`: eine Idee mit **Text** (lateinischer „Lorem ipsum“-Platzhaltertext), **Audio** (ein Stück von 110 Sekunden) und **Bild** (ein Clip von 11,7 Sekunden). Die Quelldateien sind `walk_away.mp3` und `walk_away.mp4`. Die Kette akzeptiert nur Ogg/Opus- oder WAV-Audio und WebM-Clips, deshalb wird zuerst konvertiert:

```
ffmpeg -i walk_away.mp3 -c:a libopus -b:a 48k walk_away.ogg
ffmpeg -i walk_away.mp4 -an -c:v libvpx-vp9 -b:v 300k walk_away.webm
```

Das Audio hat danach 730 KB, der Clip 779 KB (Grenzen: 1 MiB und 12 MiB). Eine Transaktion dieser Größe liegt über 64 KiB und zahlt daher eine **Gebühr**: mindestens 1 Einheit pro Byte, etwa 0,016 TELIF. Der Text steht in `lorem.txt`:

```
Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat.
```

```
fkm mint -public -fee 0.02 -note "Beispiel: Text + Audio + Clip" -audio walk_away.ogg -image walk_away.webm < lorem.txt
```

Der Befehl gibt eine **Ideen-Kennung** aus. Diese Idee wurde geschrieben und ging in Block 102 ein; ihre Kennung ist `667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac`. Unten wird sie direkt aus der Kette gelesen und abgespielt:

> Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat.

<video controls preload="metadata" src="/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/image#t=0.001"></video>

<audio controls preload="none" src="/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/audio"></audio>

- Text: [/text](/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/text)
- Clip: [/image](/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/image)
- Audio: [/audio](/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/audio)

Die Abfragen in den folgenden Abschnitten verwenden diese Idee.

## Abfragen: im Browser, in der Kommandozeile, mit eigenem Knoten

Zum Lesen braucht man weder Konto noch Schlüssel. Die öffentliche API liegt unter `https://fikrimdir.com/api/v1`:

| Was Sie möchten | Adresse |
|---|---|
| Zustand der Kette (Höhe, Anzahl Ideen, Peers) | `/chain/status` |
| Ein Block und seine Transaktionen | `/blocks/<Höhe>` |
| Eintrag einer Idee (Modus, Zähler, Block) | `/fikirler/<Kennung>` |
| Inhalt (Hex) und was die Idee enthält | `/fikirler/<Kennung>/content` |
| PUBLIC-Klartext | `/fikirler/<Kennung>/text` |
| Audio oder Bild/Clip | `/fikirler/<Kennung>/audio`, `/fikirler/<Kennung>/image` |
| Beweispaket | `/fikirler/<Kennung>/proof` |
| Guthaben und Ideen einer Adresse | `/addresses/<fkm1…-Adresse>` |
| Bitcoin-Anker | `/anchors` |

Beispiele:

```
curl https://fikrimdir.com/api/v1/chain/status
curl https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/text
```

`/content` liefert den Text als Hex und sagt, ob die Idee Audio, Bild oder Verweise hat. Die Antwort hat diese Form (lange Felder gekürzt):

```
{ "mode": "public", "revealed": false, "content_hash": "1c81c608…", "note": "c396726e…",
  "content": "4c6f72656d20697073756d20…", "has_image": true, "image_bytes": 779163,
  "has_audio": true, "audio_bytes": 730381, "refs": [] }
```

Hex in Text umwandeln:

```
curl -s https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/content | jq -r .content | xxd -r -p
```

Welche Idee in welchem Block liegt, zeigt das Feld `fikir_id` in den Transaktionsausgaben von `/blocks/<Höhe>`. Beträge in den Antworten sind in der kleinsten Einheit: 1 TELIF = 100.000.000 Einheiten, eine Belohnung erscheint also als `4750000000000`, das sind 47.500 TELIF.

Wenn Sie der API nicht vertrauen wollen, betreiben Sie **einen eigenen Knoten** (siehe [Download](/indir.html)): Er lädt und prüft alle Blöcke selbst und beantwortet Abfragen lokal unter `127.0.0.1:7718`. Zum Ausprobieren ohne Knoten hängen Sie `-rpc https://fikrimdir.com/api/rpc` an die `fkm`-Befehle an (die Ausgabe ist türkisch beschriftet):

```
fkm status -rpc https://fikrimdir.com/api/rpc
yükseklik 75, fikir 1, mempool 0, eş 5
```

## Prüfen: steht diese Idee wirklich in der Kette

Ein **Beweispaket** zeigt ohne Vertrauen in einen Server, dass eine Idee geschrieben wurde: Es enthält die Transaktion der Idee, den Merkle-Pfad, die Blöcke dazwischen und den Bitcoin-Zeitstempel. Laden Sie es herunter und prüfen Sie es auf Ihrem Rechner:

```
curl -o proof.json https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/proof
fkm verify-proof proof.json
```

Die echte Ausgabe für diese Idee steht unten (türkisch beschriftet; das Paket wurde heruntergeladen, nachdem der Bitcoin-Anker für diesen Block hinzugefügt war). Die Zeile `çıpa` (Anker) zeigt, dass die Kette bis zu diesem Block in Bitcoin gestempelt wurde; mit `ots verify` prüfen Sie den Stempel unabhängig im Bitcoin-Netz. Bei einer neuen Idee ohne Anker steht dort "YOK" (keiner): Anker werden alle 36 Blöcke gesetzt und brauchen einige Stunden bis zur Bestätigung; laden Sie das Paket später erneut herunter, enthält es den Stempel. Der Kettenbeweis (durch Proof-of-Work verbundene Blöcke) wird auch ohne Anker geprüft.

```
GEÇERLİ zincir kanıtı
  fikir:   667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac
  kayıt:   YENİ fikir
  işlem:   dc0ec98cf5c58d23479bef364f18c0bd98a97f2d25a271ab070dd291f3bcaef9
  blok:    #102 f0107f7fc96510e29454dfc0d46aac8fc7a83b1d6f8ddb4d3d67384fa423015a (başlık zamanı 1797915199, madenci beyanı)
  bağlı:   #108 çıpa bloğuna kadar 6 blok, her başlıkta Argon2id PoW doğrulandı
  çıpa:    #108 (7e652a314183a173eaf3bf0e1f50dd87679bcbf9c829a238e325f256eb090d52) damgası Bitcoin #981148 içinde; doğrulamak için: ots verify
```

<p class="live" data-live-idea="667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac"></p>

Der Befehl braucht keinen Knoten, keine Wallet und kein Internet. Er beweist: Diese Bits wurden mit diesem Schlüssel in dem Block geschrieben, in den sie einging, und die Kette mit diesem Block wurde später in Bitcoin zeitgestempelt. Er beweist nicht, dass die Idee originell ist oder ein Recht begründet; die Kette zeigt nur **eingetragenes Eigentum und Zeit**. Die Browser-Wallet hat dasselbe Feld: „Paket herunterladen und prüfen“ auf der [Wallet](/de/wallet.html)-Seite.

## Eigentum: wem gehört die Idee?

Der **Eigentümer** jeder Idee steht im Eintrag als öffentlicher Schlüssel. So fragen Sie den Eigentümer der Beispielidee ab und listen, welche Ideen er hält:

```
curl -s https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac | jq -r .owner
b561775533fba3bd05ca0273a5943858a28a0ba60709482b0486b70aa4d28319

curl -s https://fikrimdir.com/api/v1/addresses/fkm1k4shw4fnlw3m6pw2qfe6t9pctz3g5zaxquy5s2cys6ms4fxjsvvshwk9pc | jq '.outputs[] | select(.fikir) | .fikir.id'
```

Der erste Befehl liefert den 64-stelligen **öffentlichen Schlüssel**. Die lesbare Form desselben Schlüssels ist die **Adresse** (`fkm1…`): Eigentümer dieser Idee ist die Adresse `fkm1k4shw4fnlw3m6pw2qfe6t9pctz3g5zaxquy5s2cys6ms4fxjsvvshwk9pc`. `/addresses/<Adresse oder öffentlicher Schlüssel>` akzeptiert beides; die Antwort zeigt das Guthaben (TELIF und PATENT) und jede Ausgabe dieses Schlüssels, bei Ausgaben mit Idee ist das Feld `fikir` gefüllt. Diese Adresse ist ein Miner-Konto, das im Netzwerk Blöcke findet: Mining-Belohnungen und Idee liegen an derselben Adresse. Das Feld [Adresse abfragen](/de/explorer.html) im Explorer zeigt dieselben Angaben.

Eigentum wechselt durch eine **Signatur**: Nur der Schlüsselinhaber kann die Idee mit `fkm transfer` übergeben oder mit `fkm reveal` öffnen; nach einer Übertragung zeigt `owner` in der Antwort von `/fikirler/<Kennung>` auf den neuen Schlüssel, und der Zähler der Idee steigt um eins. `fkm list` listet die Ideen Ihrer eigenen Wallet. Eigentum ist kein Rechtsanspruch, sondern **in der Kette eingetragenes Eigentum**: Nur der Schlüsselinhaber kann den Eintrag ändern.

### In welcher Wallet liegt sie?

Ob eine Idee **in Ihrer Wallet** liegt, prüfen Sie so: Nehmen Sie die Adresse Ihrer Wallet und vergleichen Sie sie mit dem Eigentümer der Idee. Eine Wallet besteht aus Schlüsseln, die aus Ihren 24 Wörtern abgeleitet werden; die Idee liegt in der Wallet, die den zugehörigen Schlüssel hält.

```
fkm addr                                                  # Adresse Ihrer Wallet
fkm list | grep 667ac34b6da59e89          # liegt die Idee in dieser Wallet?
curl -s https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac | jq -r .owner
curl -s https://fikrimdir.com/api/v1/addresses/$(fkm addr) | jq -r '.outputs[] | select(.fikir) | .fikir.id'   # alle Ideen, die diese Adresse hält
```

`fkm list` gibt die Zeile aus, wenn die Idee in dieser Wallet liegt, sonst nichts. Ist der Eigentümer der Idee die Adresse `fkm1k4shw4fnlw3m6pw2qfe6t9pctz3g5zaxquy5s2cys6ms4fxjsvvshwk9pc` und ist Ihre `fkm addr`-Ausgabe dieselbe Adresse, liegt die Idee in Ihrer Wallet. In der Browser-Wallet erscheint dasselbe im Abschnitt „Guthaben“ der [Wallet](/de/wallet.html)-Seite: oben Ihre Adresse, darunter eine Tabelle der Ideen, die Sie halten (Kennung, Modus, Zähler). Um nur die Ideen einer Adresse zu sehen, ohne eine Wallet zu öffnen, nutzen Sie das Feld [Adresse abfragen](/de/explorer.html) im Explorer.

## Loslegen: Wallet und erstes telif

1. Holen Sie `fkm` von der [Download](/indir.html)-Seite und prüfen Sie die Prüfsumme.
2. Wallet anlegen: `fkm new`. Es fragt nach einer Passphrase und gibt eine **Wiederherstellungsphrase aus 24 Wörtern** aus; schreiben Sie sie auf Papier, teilen Sie sie mit niemandem, auch wir können sie nicht wiederherstellen. Ihre Adresse beginnt mit `fkm1…` (`fkm addr`).
3. Im Browser erledigt die [Wallet](/de/wallet.html)-Seite dasselbe; Schlüssel verlassen den Browser nie.
4. Guthaben: `fkm balance`. Eine neue Wallet ist leer.

**Zum Schreiben einer Idee brauchen Sie kein telif:** Text und ein kleines Bild (Transaktion bis 64 KiB) lösen nur einen kleinen Proof-of-Work. Audio, Clips und große Bilder zahlen eine **Gebühr**: mindestens 1 Einheit je Transaktionsbyte, etwa 0,01 TELIF für 1 MiB und etwa 0,13 TELIF für 12 MiB. Das erste telif erhält man durch Mining (`fkmd -mine`, siehe [Download](/indir.html)); danach können Sie Coins senden:

```
fkm pay fkm1…empfaenger 1.5
fkm pay -asset patent fkm1…empfaenger 10
```

## Idee schreiben: vier Beispiele

Ohne `-public` wird die Idee verschlüsselt geschrieben. Die folgenden Beispiele sind PUBLIC; Geschriebenes ist dauerhaft, lesen Sie es vor dem Senden. Der Befehl gibt eine **Ideen-Kennung** aus; sie wird final, sobald der Block gefunden ist, und ist dann über die obigen Adressen lesbar.

**1. Ein Gedicht** (nur Text; kein telif nötig)

```
fkm mint -public -note "Herbstgedicht" -text "Das Blatt fiel, ich blieb."
```

Ein langes Gedicht geben Sie aus einer Datei: `fkm mint -public -note "Herbstgedicht" < gedicht.txt` (der Text wird von der Standardeingabe gelesen).

**2. Ein Lied** (Text + Audio)

Wandeln Sie das Audio zuerst nach Ogg/Opus um (unter 1 MiB bleiben; für etwa 1 Minute genügen 32 kbit/s):

```
ffmpeg -i lied.mp3 -t 60 -c:a libopus -b:a 32k lied.ogg
fkm mint -public -fee 0.02 -note "Lied, Strophe 1" -audio lied.ogg < text.txt
```

**3. Die erste Minute eines Films** (Clip + Verweis)

Der Clip muss WebM sein und unter 12 MiB bleiben; passen Sie die Bitrate an:

```
ffmpeg -i film.mp4 -t 60 -c:v libvpx-vp9 -b:v 1200k -c:a libopus -b:a 48k clip.webm
fkm mint -public -fee 0.2 -note "Filmtitel, erste Minute" -image clip.webm -text "Anmerkung der Regie und Szenenbeschreibung."
```

Teilen Sie einen Film in Abschnitte, ist jeder Abschnitt eine eigene Idee; die letzte Idee verweist mit `-ref` auf die Abschnitte (bis zu 16): `-ref kennung1,kennung2,…`. Ein Verweis trägt nicht, er **zeigt**.

**4. Ein Social-Media-Beitrag** (Bild + Text + Zitat)

```
fkm mint -public -fee 0.01 -note "Beitrag, 22. Dezember 2026" -image beitrag.webp -text "Text des Beitrags und seine Hashtags." -ref 667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac
```

Dieses Beispiel verweist mit `-ref` auf eine früher geschriebene Idee. Den Beitrag in die Kette zu schreiben beweist, dass er an diesem Tag mit diesem Schlüssel existierte; löscht die Plattform Sie oder den Beitrag, ändert das nichts daran.

Dasselbe geht auf der [Wallet](/de/wallet.html)-Seite: Text schreiben, Bild-, Clip- oder Audiodatei wählen; Konvertierung und EXIF-Entfernung passieren im Browser.

## Idee verwalten: lesen, übertragen, öffnen, verkaufen

```
fkm list                              # Ideen in Ihrer Wallet (Kennung, Modus, Zähler)
fkm show <ideen-kennung>              # gibt den Text aus; schreibt Bild und Audio in Dateien
fkm transfer <ideen-kennung> fkm1…    # übergibt die Idee an eine andere Adresse
fkm reveal <ideen-kennung>            # öffnet eine PRIVATE-Idee für alle (nicht umkehrbar)
```

Zum Verkaufen gibt es den **atomaren Tausch**: Entweder passiert beides oder nichts. Der Käufer macht ein Angebot, der Verkäufer signiert, der Käufer schließt ab:

```
fkm swap-bid <ideen-kennung> 5            # Käufer: Angebot über 5 TELIF (angebot.json)
fkm swap-accept angebot.json              # Verkäufer: erzeugt eine teilsignierte Transaktion (Hex)
fkm swap-finish angebot.json verkaeufer.hex   # Käufer: signiert und sendet
```

Jede Idee hat einen **Zähler**; die Kette erhöht ihn bei Aktionen wie Übertragung und Öffnung um eins. Lesen und Anhören berühren den Zähler nicht.

## Erfindungs-Ideen und die patent-Münze

`fkm mint -bulus …` schreibt die Idee in der Klasse **Erfindung**; das verbrennt 1 PATENT und fügt eine 20-Jahres-Frist-Markierung hinzu. patent und telif sind nur Einheitsnamen: Sie begründen keine rechtliche Patent- oder Urheberrechtseintragung. Wenn Sie eine echte Patentanmeldung erwägen, schreiben Sie die Idee nicht als PUBLIC; Einzelheiten im [Patent-Whitepaper](/whitepaper-patent.html).

## Ehrliche Grenzen

- Eine geschriebene Idee kann weder gelöscht noch geändert werden. Eine PUBLIC-Idee ist ein Eintrag, den alle dauerhaft lesen können.
- Der Schlüssel einer PRIVATE-Idee gehört Ihnen: Verlieren Sie die Wiederherstellungsphrase, kommt niemand mehr an die Idee, und wir können sie nicht wiederherstellen. Niemand fragt Sie nach dieser Phrase; wer es tut, ist ein Betrüger.
- Das Netzwerk ist neu; in den ersten Tagen kann die Blockzeit länger sein als das Ziel von 10 Minuten. Eine Kennung ist final, wenn ihr Block bestätigt ist.
- Die Kette führt einen Eigentums- und Zeitnachweis; sie sagt nicht, ob eine Idee originell oder rechtlich geschützt ist.
- Probleme und Rückmeldungen: [iletisim@fikrimdir.com](mailto:iletisim@fikrimdir.com). Quellcode: [GitHub](https://github.com/tucibeyin/fikrimdir) (MIT).
