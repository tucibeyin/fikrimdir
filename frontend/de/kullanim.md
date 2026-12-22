# Anleitung: Idee schreiben, abfragen, prüfen

Diese Seite zeigt am Beispiel der **ersten Idee im Netzwerk**, wie fikrimdir benutzt wird: wie man eine Idee liest, anhört und abfragt, wie man beweist, dass sie in der Kette steht, wie man ein eigenes Gedicht, Lied, einen Film oder einen Beitrag schreibt und wie man die Münze verwendet. Alle Abfragen in den Beispielen wurden gegen das laufende Netzwerk ausgeführt.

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

## Die erste Idee im Netzwerk

Die erste Idee ist die [Gründungsidee](/kurucu-fikir.html): in Block 3 geschrieben, **PUBLIC**, mit Text und Audio. Ihre Kennung:

```
e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132
```

Hier können Sie das Audio anhören; der Browser spielt es direkt aus der Kette ab:

<audio controls preload="none" src="/api/v1/fikirler/e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132/audio"></audio>

Adressen (im Browser aufrufbar):

- Text: [/api/v1/fikirler/e1add59e…14132/text](/api/v1/fikirler/e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132/text)
- Audio: [/api/v1/fikirler/e1add59e…14132/audio](/api/v1/fikirler/e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132/audio)
- Im Explorer: Kennung in das Feld auf [explorer.html](/de/explorer.html) einfügen; Text, Audio-Link und Beweis erscheinen.

Der Text der Gründungsidee ist auf Türkisch geschrieben; das Netzwerk selbst ist sprachneutral.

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
curl https://fikrimdir.com/api/v1/fikirler/e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132/text
```

`/content` liefert den Text als Hex und sagt, ob die Idee Audio, Bild oder Verweise hat. Bei der Gründungsidee hat die Antwort diese Form (lange Felder gekürzt):

```
{ "mode": "public", "revealed": false, "content_hash": "0cd1fc1d…13c8", "note": "",
  "content": "4b55525543552046c4b04bc4…", "has_image": false, "has_audio": true,
  "audio_bytes": 53102, "refs": [] }
```

Hex in Text umwandeln:

```
curl -s https://fikrimdir.com/api/v1/fikirler/e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132/content | jq -r .content | xxd -r -p
```

Welche Idee in welchem Block liegt, zeigt das Feld `fikir_id` in den Transaktionsausgaben von `/blocks/<Höhe>`. Die Gründungsidee liegt in Block 3. Beträge in den Antworten sind in der kleinsten Einheit: 1 TELIF = 100.000.000 Einheiten, eine Belohnung erscheint also als `4750000000000`, das sind 47.500 TELIF.

Wenn Sie der API nicht vertrauen wollen, betreiben Sie **einen eigenen Knoten** (siehe [Download](/indir.html)): Er lädt und prüft alle Blöcke selbst und beantwortet Abfragen lokal unter `127.0.0.1:7718`. Zum Ausprobieren ohne Knoten hängen Sie `-rpc https://fikrimdir.com/api/rpc` an die `fkm`-Befehle an (die Ausgabe ist türkisch beschriftet):

```
fkm status -rpc https://fikrimdir.com/api/rpc
yükseklik 75, fikir 1, mempool 0, eş 5
```

## Prüfen: steht diese Idee wirklich in der Kette

Ein **Beweispaket** zeigt ohne Vertrauen in einen Server, dass eine Idee geschrieben wurde: Es enthält die Transaktion der Idee, den Merkle-Pfad, die Blöcke dazwischen und den Bitcoin-Zeitstempel. Laden Sie es für die Gründungsidee herunter und prüfen Sie es auf Ihrem Rechner:

```
curl -o proof.json https://fikrimdir.com/api/v1/fikirler/e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132/proof
fkm verify-proof proof.json
```

Echte Ausgabe (nicht gekürzt, türkisch beschriftet; „GEÇERLİ zincir kanıtı“ heißt „GÜLTIGER Kettenbeweis“):

```
GEÇERLİ zincir kanıtı
  fikir:   e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132
  kayıt:   YENİ fikir
  işlem:   fb817b65d55fc33beb40bac72c3a01ec4e51e26347fae0cf4c474cfce551c50e
  blok:    #3 8d2b19a3a16040f6c40c7f4b57634479c2489543c20ee65a27840fb78a850a87 (başlık zamanı 1797862833, madenci beyanı)
  bağlı:   #36 çıpa bloğuna kadar 33 blok, her başlıkta Argon2id PoW doğrulandı
  çıpa:    #36 (23ac01a9…2acf) damgası Bitcoin #981106 içinde; doğrulamak için: ots verify
```

Der Befehl braucht keinen Knoten, keine Wallet und kein Internet. Er beweist: Diese Bits wurden mit diesem Schlüssel in Block 3 geschrieben, und die Kette mit diesem Block wurde später in Bitcoin zeitgestempelt. Er beweist nicht, dass die Idee originell ist oder ein Recht begründet; die Kette zeigt nur **eingetragenes Eigentum und Zeit**. Die Browser-Wallet hat dasselbe Feld: „Paket herunterladen und prüfen“ auf der [Wallet](/de/wallet.html)-Seite.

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

Die Gründungsidee wurde genauso geschrieben: Text und etwa 53 KB Audio.

**3. Die erste Minute eines Films** (Clip + Verweis)

Der Clip muss WebM sein und unter 12 MiB bleiben; passen Sie die Bitrate an:

```
ffmpeg -i film.mp4 -t 60 -c:v libvpx-vp9 -b:v 1200k -c:a libopus -b:a 48k clip.webm
fkm mint -public -fee 0.2 -note "Filmtitel, erste Minute" -image clip.webm -text "Anmerkung der Regie und Szenenbeschreibung."
```

Teilen Sie einen Film in Abschnitte, ist jeder Abschnitt eine eigene Idee; die letzte Idee verweist mit `-ref` auf die Abschnitte (bis zu 16): `-ref kennung1,kennung2,…`. Ein Verweis trägt nicht, er **zeigt**.

**4. Ein Social-Media-Beitrag** (Bild + Text + Zitat)

```
fkm mint -public -fee 0.01 -note "Beitrag, 22. Dezember 2026" -image beitrag.webp -text "Text des Beitrags und seine Hashtags." -ref e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132
```

Dieses Beispiel verweist auf die erste Idee im Netzwerk. Den Beitrag in die Kette zu schreiben beweist, dass er an diesem Tag mit diesem Schlüssel existierte; löscht die Plattform Sie oder den Beitrag, ändert das nichts daran.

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
