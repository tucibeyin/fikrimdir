# fikrimdir: Ein Peer-to-Peer-Register für Ideen

**Fuli** · fikrimdir.com · Entwurf 0.6 · 20. Dezember 2026

---

## Zusammenfassung

Die Art, wie ein Mensch einen Gedanken ausdrückt, ist für einen Augenblick Text, Bild und Klang: ein Gedicht, Worte und Melodie eines Liedes, ein Foto mit einigen begleitenden Sätzen, eine Zeichnung, die Beschreibung einer Erfindung. Diese Bitfolgen (Text, eine Seite Bild, ein kurzer Klang) ergänzen einander zu einer Bedeutung; Bild und Klang sind optional und können leer bleiben. Wir wollen diesen Ausdruck **selbst** in die digitale Welt schreiben, ohne von einer Institution oder Autorität abhängig zu sein, und zwar so, dass er auch Jahre später vorgezeigt werden kann. Dazu schlagen wir ein Peer-to-Peer-Register ohne zentralen Schreiber vor, in dem die Idee (höchstens 10 KiB Text, ein Bild bis 12 MiB oder ein Clip von etwa einer Minute und 1 MiB Audio) in eine durch Proof of Work geschützte Kette geschrieben wird. Der Eintrag kann zusammen mit der telif-Ausgabe, die ihn trägt, übertragen und verkauft werden. Eine Idee wird **privat** (verschlüsselt; nur der Besitzer öffnet sie) oder **öffentlich** geschrieben; ein privater Eintrag kann später unwiderruflich offengelegt werden. Die Köpfe des Registers werden täglich in Bitcoin gestempelt, sodass der Zeitpunkt eines Eintrags unabhängig überprüfbar ist. Protokoll und Regeln sind dokumentiert.

---

## 1. Einleitung

Die Menschheit hat ihre Ideen schon immer mit etwas ausgedrückt: einem Wort, einer Melodie, einem Bild, einer Zeichnung, einem Rezept. Im digitalen Zeitalter teilen sie alle eine Eigenschaft: **Sie sind Bits.** Der augenblickliche Ausdruck einer Idee in einem Menschen besteht aus einem **Text** (einem Gedicht, einem Liedtext, einer Erklärung, der Beschreibung einer Erfindung) und dem begleitenden **Bild einer Seite** (einem Foto, einer Zeichnung, einem Schema) sowie einem **kurzen Klang** (einer Melodie, einer Lesung, einer Aufnahme). Sie ergänzen einander: Ein Foto aus der wirklichen Welt wird mit einigen beschreibenden Sätzen zu einem Bedeutungsganzen; ein Gedicht wird durch seinen Vortrag vollständig. Werden Bild und Klang nicht gebraucht, bleiben sie leer; auch bloßer Text ist eine Idee.

Eines Tages wollen wir diesen Ausdruck vielleicht zeigen, samt dem Wann und in wessen Hand. Die heutigen Wege fallen in drei Gruppen, und jede hat eine Schwachstelle.

- **Institutionelle Register** (Notar, Registerbehörde, Plattform): Der Eintrag hängt vom Bestand, vom guten Willen und von der Lebensdauer des Archivs der Institution ab. Die Institution kann schließen, Fehler machen, unter Druck geraten, den Zugang sperren; Zustimmen wie Ablehnen liegt in ihrer Hand.
- **Aufzeichnungen in der eigenen Hand** (Dateidatum, E-Mail, Cloud-Dokument): Das Datum ist eine Aussage des Besitzers oder des Dienstes und kann nachträglich geändert werden.
- **Zeitstempeldienste, die nur einen Hash stempeln:** Sie beweisen die Zeit gut, doch der Inhalt liegt anderswo. Geht er verloren, bleibt ein bedeutungsloser Hash; Übertragung und Datenschutz fehlen ebenfalls.

Bitcoin [1] hat die vertrauenswürdige dritte Partei aus dem Besitzwechsel des Geldes entfernt: Niemandes Erlaubnis ist nötig, niemandes Zustimmung wird erwartet, die Regel gilt für alle gleich. Wir wenden dieselbe Methode auf die schlichteste Form einer Idee an: **Eine Idee ist eine Bitfolge aus einem Text, einer Seite Bild und einem kurzen Klang.** Schreiben wir diese Folge in ein gemeinsames Register, liegen Inhalt, Eigentum und Zeit an einem Ort unter einer Regel; da das Register niemandem gehört, bleibt der Eintrag bestehen, auch wenn die Institution, die es gestartet hat, schließt.

Die Beiträge dieses Dokuments sind:

1. **Die Idee selbst steht im Register**, nicht nur ihr Hash: Text, Bild und Klang sind in der Transaktion, dauerhaft.
2. **Private oder öffentliche Schreibweise und spätere Offenlegung:** Ein privater Eintrag bleibt verschlüsselt; sein Besitzer kann ihn jederzeit offenlegen und alle überprüfen lassen, dass der Inhalt *an jenem Tag* geschrieben wurde.
3. **Übertragung und atomarer Verkauf:** Eine Idee wechselt mit der Ausgabe, die sie trägt, den Besitzer; Idee und Zahlung geschehen in derselben Transaktion, ohne Vermittler.
4. **Bitcoin-Anker und tragbares Beweispaket:** Die Schwäche eines kleinen Netzwerks wird behoben, indem das Register täglich an Bitcoin gebunden wird; ein Eintrag wird mit einer einzigen Datei unabhängig überprüft.

Wie Bitcoin stützt sich das System auf keine Autorität und braucht keine Anerkennung durch eine Autorität: Ein Eintrag kann von jedem überprüft werden, der die Regeln erfüllt. Auch unsere Grenze ist klar: Das Register beweist, *wann ein Inhalt erstmals ins Register geschrieben wurde* und welcher Schlüssel ihn besitzt; es zeigt nicht, wer die Idee zuerst dachte. Der Wert der Münze telif ist nicht garantiert. Diese Grenzen werden in §12 ausgeführt. Protokoll und Regeln sind dokumentiert.

Der Rest des Dokuments besteht aus zwei Teilen. **Teil I** (§2–§12) beschreibt das Protokoll: Ideen-Ausgaben, Blöcke, Proof of Work, Netzwerk und Anreiz (§2–§5), Privatsphäre und Übertragung (§6–§7), Bitcoin-Anker und Beweispaket (§8–§9), Spam, Kosten und Schlüssel (§10–§11), Bedrohungsmodell und Grenzen (§12). **Teil II** (§13–§22) modelliert und beweist dasselbe Protokoll mathematisch: Zustandsmodell und Invarianten, den Proof-of-Work-Prozess, Schwierigkeitsanpassung und Lebendigkeit, den Angebotsplan, die Double-Spend-Wahrscheinlichkeit, die Sicherheitsreduktion des Ankers, Privatsphäre, atomaren Tausch und Speicherökonomie. Wer sich nur für das Protokoll interessiert, dem genügt Teil I. Die Parameter gelten für die Startversion (Protokollversion 2).

## 2. Ideen-Ausgaben

**Name und Symbole.** Der Name des Netzwerks ist **Idee** (fikir); die native Münze der Kette ist **telif**, das Börsensymbol **TELIF**. Was Menschen sich vorstellen, denken und ausdrücken (Text, Bild, Klang), wird in das Ideen-Netzwerk geschrieben, bleibt im Schlüssel seines Besitzers verzeichnet und wechselt mit der Münze telif den Besitzer. Im Netzwerk gibt es **zwei Münzen**: telif (Symbol TELIF; die frei umlaufende Einheit werkartiger Ideen, Transaktionsgebühr und Zahlung) und **patent** (Symbol PATENT; die Einheit erfindungsartiger Ideen). Das Schreiben einer erfindungsartigen Idee **verbrennt eine Anmeldegebühr von 1 PATENT**, und der Eintrag trägt eine 20-jährige **Fristmarke** (nur eine Marke; keine gesetzliche Schutzdauer). Wer eine echte Patentanmeldung erwägt, sollte seine Erfindung nicht öffentlich (PUBLIC) schreiben: Eine öffentliche Offenlegung kann die Neuheit zerstören; ein PRIVATE-Eintrag hinterlässt nur eine Verpflichtung und einen Zeitstempel. Dies ist ein **digitaler Nachweis von Eigentum und Zeit**; er ersetzt weder ein gesetzliches Urheberrecht noch eine Patenteintragung (§12).

Wie Bitcoin ist die native Münze **telif** der Kette eine Kette von **Ausgaben** (UTXO): Jede Transaktion gibt frühere Ausgaben aus und erzeugt neue. Der Unterschied: Jede Ausgabe trägt **Wert + Besitzer + einen optionalen Ideeneintrag**.

```
Ausgabe = { Wert, Besitzer (Ed25519-Public-Key), [Ideeneintrag] }
```

Ein Ideeneintrag hat vier Arten (UPDATE ist deaktiviert):

| Art | Bedeutung |
|---|---|
| **NEW** | Schreibt eine neue Idee zum ersten Mal. Der Inhalt (Notiz + Text + Bild + Audio) steht in der Transaktion. |
| **KEEP** | Die Idee bleibt unverändert. Wird beim Besitzerwechsel der Ausgabe (Übertragung) verwendet. |
| **UPDATE** | **Deaktiviert.** Der Vorgang, eine neue Version einer Idee zu schreiben; jede Transaktion mit UPDATE ist ab Genesis ungültig. |
| **REVEAL** | Öffnet eine private Idee für alle (siehe §6). |

Beim ersten Schreiben erhält eine Idee eine unveränderliche Kennung:

```
idee_id = SHA-256("FKM-FIKIR-1" ‖ transaktions_id ‖ ausgabe_index)
```

**Unveränderlichkeit: Eine Idee wird einmal geschrieben und bleibt.** Geschriebener Inhalt kann nicht geändert oder durch eine neue Version überschrieben werden. Wer eine Idee berichtigen oder erweitern will, schreibt eine neue Idee und verweist auf die alte (`refs`); die Zeit beider Einträge wird getrennt geschützt. Der Grund ist einfach: Der Leser, der Käufer und wer im Streitfall den Eintrag ansieht, sollen nicht fragen müssen „Welche Version ist das?“. In einem Eintrag können sich nur der Besitzer und (bei PRIVATE) der Offenlegungsstatus ändern; der Inhalt nicht.

**Ideenerhaltung:** Jede Idee in den Eingaben muss in den Ausgaben an genau einer Stelle fortbestehen. Eine Idee kann nicht zerstört, nicht in zwei geteilt und dieselbe Kennung nicht ein zweites Mal erzeugt werden. So ist der Besitzer einer Idee jederzeit einzeln und unbestritten: der Besitzer der Ausgabe, die sie trägt.

**Grenzen.** Eine Idee besteht aus höchstens drei Teilen: Klartext ≤ **10 KiB** (UTF-8; eine eng beschriebene volle A4-Seite), Audio ≤ **1 MiB** (etwa eine Minute guter Klang) und Bildfeld ≤ **12 MiB** (ein einzelnes Bild oder ein Clip von etwa einer Minute in 1080p); offene Notiz ≤ 512 Byte. Der Text darf nicht leer sein, Bild und Audio schon. Diese Grenzen sind bewusst: Sie tragen den augenblicklichen Ausdruck einer Idee (Wort, Klang und Bild). Größere Werke (ein Buch, ein Quellcode-Baum, ein Spielfilm) bleiben an ihrem Ort; in das Register wird ihre **Zusammenfassung und Vorstellungsseite** geschrieben.

**Verweise.** Eine Idee kann auf höchstens 16 andere Ideen **verweisen**, die bereits auf der Kette existieren (`refs`). So verbinden sich Ideen: Ein Film, eine Serie, ein Kurzfilm, ein Porträt, eine kommerzielle Idee kann selbst eine Komposition vieler Ideen sein. Man muss die referenzierte Idee nicht besitzen; ein Verweis ist eine Verbindung und verleiht kein Eigentum. Ein Verweis, der doppelt ist, auf sich selbst oder auf eine nicht auf der Kette vorhandene Idee zeigt, ist ungültig.

**Zähler.** Jede Idee hat einen auf der Kette geführten **Zähler**: Bei neuem Schreiben ist er 0; bei jeder Übertragung und Offenlegung steigt er regelgemäß um eins. Niemand kann den Zähler von Hand ändern. (Das Ansehen oder Anhören einer Idee wird nicht in die Kette geschrieben; das sind Ereignisse, die das Register nicht kennen kann.)

Das Bildfeld kann auf Wallet-Ebene statt eines einzelnen Bildes auch einen **Clip von etwa einer Minute** (WebM; AV1/VP9) tragen. Eine Minute 1080p ergibt mit AV1 etwa 11 MB. So kann eine Idee als **Text, Bild (oder Bildfolge) und Klang** in einer Ganzheit geschrieben werden, die der Art nahekommt, wie ein Mensch die Welt wahrnimmt. Die Kette sieht nicht darauf, was Bild, Clip und Klang sind; sie begrenzt nur ihre Längen. **Audio**: Auf Wallet-Ebene werden **Opus** im Ogg-Container (ein offener Standard, RFC 6716) und als primitivstes Format **WAV** akzeptiert. Die Empfehlung zu Format und Auflösung (1080p, WebP/AV1, Metadaten entfernt) liegt bei der Wallet; so wird verhindert, dass das Register von Sicherheitslücken einer Bilddekodierungs-Bibliothek betroffen ist. Eine typische Idee mit vollen Medien umfasst etwa 12 MB.

## 3. Das Zeitstempelregister: Blöcke

Um die Ausgaben zu ordnen und Double Spending zu verhindern, nutzen wir die Lösung von Bitcoin: Transaktionen werden in **Blöcken** gesammelt, jeder Block ist an die Kennung seines Vorgängers gebunden, der Blockkopf trägt die Merkle-Wurzel der Transaktionen [2].

```
Kopf (92 Byte): Version | Höhe | vorheriger_Block | Merkle_Wurzel | Zeit | Schwierigkeit | Nonce
block_id = SHA-256(Kopf)
```

Der Merkle-Baum der Transaktionen hat die Form nach RFC 6962/9162: Blätter und Knoten erhalten verschiedene Präfixe, ein einzelner übrig bleibender Knoten wird nicht dupliziert. Das ermöglicht es, mit einem Prüfpfad von nur einigen hundert Byte zu zeigen, dass eine Transaktion in einem Block liegt (§9).

Ein Blockkörper umfasst höchstens 16 MiB; die Zielblockzeit beträgt 10 Minuten. Die Schwierigkeit wird in jedem Block mit ASERT angepasst (nach einem absoluten Zeitplan, Halbwertszeit 4 Stunden; Einzelheiten in §16.5): Schrumpft das Netzwerk plötzlich, wird das Ziel mit der Zeit von selbst leichter, wächst es, wird es schwerer; ein Miner kann die Schwierigkeit mit Zeitstempeln nicht dauerhaft senken (die Vorwärtsgrenze für Zeitstempel beträgt 2 Stunden). Nur die ersten beiden Blöcke (bis der ASERT-Anker vorhanden ist) verwenden das Anfangsziel.

**Härtungsregeln (ab Genesis).** Ab Block 2 wird die Schwierigkeit in jedem Block mit **ASERT** angepasst (das 144er-Fenster und die Stillstandsregel entfallen; §16.5), in einem Block dürfen höchstens 32 Transaktionen keine Gebühr zahlen (§10), und der Ausgabenbesitzer muss ein gültiger Ed25519-Schlüssel ohne kleine Ordnung sein. Die Regeln gelten ab dem Anfang der Kette; es gibt keine gesonderte Gabelung.

## 4. Proof of Work

Ein Block ist gültig, wenn der **Argon2id**-[3]-Hash seines Kopfes unter dem Schwierigkeitsziel liegt:

$$\mathrm{Argon2id}\bigl(\text{başlık};\ \text{tuz}=\texttt{fikrimdir-pow-v1},\ t=1,\ m=16\ \text{MiB},\ p=1\bigr)\ \le\ \text{hedef}$$

Argon2id ist eine speicherintensive Funktion: Jeder Versuch braucht 16 MiB Speicher. Das haben wir bewusst gewählt: Ziel ist ein Netzwerk, in dem nicht nur wenige Besitzer von Spezialhardware, sondern auch gewöhnliche Computerbesitzer minen können. Die Parameter sind absichtlich leicht (ein Versuch ≈ 50 ms); wir laden die Sicherheit des Registers nicht allein auf diese Parameter, sondern ergänzen sie durch eine zweite Schicht (§8, Bitcoin-Anker). Die Startschwierigkeit beträgt ≈ 63.000 Versuche pro Block und ist fest einkodiert.

Die beste Kette ist die mit der meisten kumulativen Arbeit. Als zusätzliche **Richtlinie** auf diesen Knoten wird eine Reorganisation (Reorg) tiefer als 144 Blöcke abgelehnt; das ist keine Konsensregel, sondern eine Selbstschutzeinstellung Ihres eigenen Knotens.

## 5. Netzwerk und Anreiz

Das Netzwerk arbeitet ähnlich wie das von Bitcoin:

1. Neue Transaktionen werden an alle Knoten verbreitet.
2. Jeder Miner sammelt gültige Transaktionen in einem Block und sucht nach einem Proof of Work.
3. Wer einen findet, verbreitet den Block; Knoten akzeptieren einen Block nur, wenn alle Transaktionen gültig sind.
4. Knoten bestätigen den akzeptierten Block, indem sie auf ihm nach dem nächsten Block suchen.

Niemand ist „Eigentümer“ des Netzwerks. fikrimdir.com beginnt lediglich als erster Seed-Knoten, erster Miner, Web-Wallet und Explorer des Netzwerks; jeder kann seinen eigenen Knoten, seine Wallet und seinen Miner betreiben.

**Anreiz.** Die erste Transaktion jedes Blocks (Coinbase) prägt dem Miner neue telif: **47.500 TELIF**, alle 210.000 Blöcke (≈ 4 Jahre) halbiert. Die Belohnung halbiert sich, bis sie auf **100 TELIF** fällt (9. Halbierung, ≈ 36 Jahre), und **bleibt danach für immer bei 100 TELIF/Block** (Tail-Emission): Die Miner-Belohnung endet nie, die Sicherheit der Kette ist nicht auf Gebühren angewiesen. Das Angebot hat keine feste Obergrenze; in den ersten 36 Jahren werden ≈ 19,91 Milliarden als Blockbelohnung ausgegeben, danach kommen ≈ 5,3 Millionen pro Jahr hinzu (die jährliche Inflation beginnt bei 0,03 % und nähert sich null). **1,05 Milliarden (≈ 5 %) sind der Gründeranteil.** Der Gründeranteil steht offen im Genesis-Block, gehört einer einzigen Adresse und ist in vier gleichen Tranchen **gesperrt**: Jede Tranche wird bei den Blöcken 52.500, 105.000, 157.500 und 210.000 ausgebbar (etwa einmal im Jahr). Im Genesis gibt es keine andere Münze. Belohnungen sind nach 100 Blöcken ausgebbar. Der Miner erhält zusätzlich die Gebühren der Transaktionen. Den Wert von telif bestimmt der Markt; das Protokoll vertraut keinem Preis (auch dem Dollar nicht) und gibt kein Wertversprechen.

## 6. Privatsphäre, Verpflichtung und Offenlegung

Jede Ideenversion wird in einem von zwei Modi geschrieben.

**PUBLIC.** Der Text wird offen geschrieben, alle lesen ihn. `inhalts_hash = SHA-256(Text)`.

**PRIVATE (Standard).** Der Text wird mit einem zufälligen Inhaltsschlüssel `K` mit **XChaCha20-Poly1305** verschlüsselt. Auf der Kette stehen nur die verschlüsselten Bytes, eine **Verpflichtung** und das an den Besitzer gewickelte `K`:

```
verpflichtung        = SHA-256("FKM-COMMIT-1" ‖ salt ‖ text)
verschluesselter_inhalt = nonce ‖ XChaCha20-Poly1305(K, salt ‖ text)
gewickelter_schluessel = ECIES-ähnlich(K, X25519-Schlüssel des Besitzers)   # 104 Byte
```

Bild und Audio werden mit getrennten, aus `K` abgeleiteten Schlüsseln verschlüsselt. Da der gewickelte Schlüssel ebenfalls in der Ausgabe liegt, erreicht **der Besitzer einer Idee allein mit der Wiederherstellungsphrase** (24 Wörter) die gesamte Idee, ohne einen Server oder eine Datei zu brauchen.

**Offene Notiz.** Optional, ≤ 512 Byte, auch bei PRIVATE offen: Sie lässt Sie einem Empfänger sagen „das ist ein Konferenzbeitragsentwurf, seine Kategorie ist diese“, ohne den Inhalt zu öffnen.

**REVEAL.** Der Besitzer kann eine private Idee **unwiderruflich** für alle öffnen. Die Transaktion schreibt `K` und das Salt in die Kette; die Knoten prüfen, dass `Verpflichtung` und verschlüsselter Inhalt zueinander passen. So wird folgender Ablauf möglich: Die Idee privat schreiben, sodass ihr Datum in der Kette verzeichnet ist; später, wenn nötig (eine Anmeldung, ein Streit, eine Veröffentlichung), offenlegen, und alle überprüfen, dass der Inhalt *an jenem Tag* geschrieben wurde.

**Ehrliche Grenze.** Bei PRIVATE-Inhalt können die Knoten nicht selbst prüfen, ob die Verpflichtung zum verschlüsselten Text passt (sie kennen den Schlüssel nicht); diese Prüfung geschieht beim REVEAL. Ein Käufer prüft die Verpflichtung vor dem Kauf einer privaten Idee mit seiner Wallet.

## 7. Übertragung und atomarer Handel

Die Übertragung einer Idee ist das Ausgeben der sie tragenden Ausgabe an einen neuen Besitzer. Bei einer PRIVATE-Idee wickelt die Transaktion `K` neu an den Schlüssel des neuen Besitzers; der gewickelte Schlüssel des alten Besitzers fällt aus der Ausgabe. Eine Idee ist keine knappe Sache: Der Verkäufer kennt die Idee weiter. Übertragen wird das **auf der Kette verzeichnete Recht und Prioritätsdatum**; jede darüber hinausgehende Bedeutung bestimmen die Parteien untereinander (per Vertrag).

**Atomarer Handel.** Eine Transaktion kann Eingaben mehrerer Besitzer vereinen, und jeder Besitzer signiert nur seine eigene Eingabe. Die Ideen-Ausgabe des Verkäufers und die telif-Ausgaben des Käufers stehen in derselben Transaktion: Entweder gilt alles oder nichts. Der Ablauf hat drei Schritte: Der Käufer bereitet ein **Angebot** vor; der Verkäufer baut die Transaktion und signiert die Ideen-Eingabe (bei PRIVATE wickelt er den Schlüssel an den Käufer); der Käufer prüft, dass die Transaktion seinem Angebot entspricht (keine Überzahlung, die Idee kommt wirklich zu ihm), signiert seine eigenen Eingaben und verbreitet sie. Weder hat der Verkäufer die Idee unbezahlt gegeben noch der Käufer bezahlt, ohne die Idee zu erhalten. Ein Vermittler oder Treuhänder ist nicht nötig.

## 8. Der Bitcoin-Anker

In einem kleinen Netzwerk ist Proof of Work allein schwach: In einem Netzwerk mit wenigen Minern kann, wer die Mehrheit erlangt, die Geschichte neu schreiben. Statt dies zu verbergen, fügen wir eine zweite Sicherungsschicht hinzu.

**Alle 36 Blöcke** (etwa alle sechs Stunden; auch die Vielfachen von 144 liegen in dieser Menge) wird die Blockkennung des Registers über **OpenTimestamps** [4] in Bitcoin gestempelt. Ein 32-Byte-Hash wird über Kalenderserver in einer Bitcoin-Transaktion gesammelt und innerhalb weniger Stunden in der Bitcoin-Kette fixiert. Das Ergebnis ist der Beweis, dass dieser Block (und damit alle früheren) **nicht später als jener Bitcoin-Block** ist. Der Beweis ist eine `.ots`-Datei, die jeder, der sie prüfen will, mit seinem eigenen Bitcoin-Knoten unabhängig kontrollieren kann; sie verlangt nicht, dass Sie uns vertrauen.

Das leistet zwei Dinge:

1. **Zeit:** Der Zeitstempel im Blockkopf ist eine Aussage des Miners (locker wie bei Bitcoin). Der starke Zeitbeweis kommt von Bitcoin, über den verankerten Block, an den der Eintrag gebunden ist.
2. **Widerstand gegen Neuschreiben:** Eine Geschichte, die den verankerten Block nicht enthält, gilt als ungültig, solange sie nicht die Arbeit von Bitcoin besiegt. Für die Geschichte des Registers bis zu diesem Punkt wird die Sicherheit von Bitcoin gemietet, nicht aus der eigenen kleinen Arbeit des Registers.

Der Anker ist Richtlinie, nicht Konsens: Er ist eine Brandmauer, aber keine Regel, die das Netzwerk bestimmt. In der Praxis werden die in Bitcoin bestätigten Anker in eine **Checkpoint**-Datei geschrieben; ein Knoten lehnt einen Block ab, der diesen Punkten widerspricht, oder eine Reorganisation, die einen Punkt rückgängig machen würde (selbst wenn sie mehr Arbeit trägt). So wird die verankerte Geschichte faktisch so solide wie Bitcoin; Blöcke nach dem Anker werden weiter nur durch Proof of Work geschützt.

## 9. Beweispaket und vereinfachte Verifikation

Um einen Eintrag zu prüfen, muss nicht die ganze Kette heruntergeladen werden. Das **Beweispaket** ist eine einzige JSON-Datei:

- die **Rohtransaktion**, die den Eintrag trägt,
- der **Merkle-Prüfpfad**, der zeigt, dass die Transaktion im Block liegt,
- die **Blockköpfe** von jenem Block bis zum nächsten verankerten Block (je 92 Byte; höchstens 144),
- der **Bitcoin-Stempel** (`.ots`) des verankerten Blocks.

Der Verifizierer (der weder das Netzwerk noch uns braucht) prüft: Die Transaktion trägt wirklich diese Idee; der Merkle-Pfad erreicht die Wurzel des ersten Kopfes; die Köpfe sind verkettet, und der Argon2id-Proof-of-Work jedes Kopfes erfüllt sein eigenes Ziel; der von der `.ots`-Datei gestempelte Hash entspricht der Kennung des verankerten Blocks. Der letzte Schritt ist die Bestätigung in Bitcoin selbst und wird mit einem unabhängigen `ots verify` durchgeführt.

Das Paket ist ein tragbares **Eintragszertifikat** in der Hand des Besitzers: Selbst wenn fikrimdir.com schließt, können Sie Ihren Eintrag beweisen, solange das Register auf anderen Knoten lebt und Sie das Paket besitzen. Leichte Clients verfolgen nur die Köpfe: etwa 5 MB pro Jahr.

## 10. Spam und Kosten

Ist das Schreiben ins Register kostenlos, wird das Register mit Müll gefüllt; ist eine Gebühr Pflicht, kommt ein Neuling ohne telif nicht hinein. Diese beiden Enden gleichen wir so aus: Eine Transaktion trägt **einen Hashcash-[5]-Beweis oder eine Gebühr**; einer genügt.

- **Hashcash:** ein kleiner Proof of Work von 20–24 Bit je nach Transaktionsgröße (eine Rechnung im Sekundenbereich auf einem gewöhnlichen Computer); gilt nur für Transaktionen **bis 64 KiB**. Ein Nutzer ganz ohne telif kann seine erste Idee mit einem **eingabelosen „freien Mint“** schreiben. Das ist die Tür ins Netzwerk.
- **Gebühr:** mindestens 1 Einheit pro Byte ($1\ \text{TELIF}=10^{8}$ Einheiten). **Transaktionen über 64 KiB (solche mit Audio und Video) werden nur mit Gebühr geschrieben**; eine volle 12-MB-Idee zahlt ≈ 0,12 TELIF. Wer eine Gebühr zahlt, löst kein Hashcash.
- **Quote:** Ab Block 2 können höchstens **32** Transaktionen (≈ 2 MiB) ohne Gebühr (nur mit Hashcash) in einen Block gelangen. Da Hashcash kurz und billig ist, könnte ein Angreifer ohne die Quote Blöcke mit kostenlosen Transaktionen füllen; Transaktionen mit Gebühr sind von dieser Quote nicht betroffen. Der Speicherpool der Knoten reserviert für kostenlose Transaktionen höchstens ein Zehntel und verdrängt, wenn er voll ist, die Transaktion mit der niedrigsten Gebühr pro Byte.
- **Adaptives Hashcash:** ab Block 300 steigt die von kostenlosen (nur Hashcash-)Transaktionen verlangte Arbeit mit der Last der letzten 144 Blöcke: über durchschnittlich 8 kostenlosen Transaktionen pro Block erhöht jede weiteren 288 im Fenster um 1 Bit, höchstens +12 Bit (bei voller Quote kostet eine kleine Transaktion einige CPU-Minuten). Sinkt die Last, fällt die Zusatzarbeit von selbst auf null. Transaktionen mit Gebühr sind nicht betroffen; es gibt keinen Inhaltsfilter.

**Wachstum.** Im schlimmsten Fall (alle Blöcke ganz voll) wächst das Register um ≈ 0,88 TB pro Jahr (≈ 820 GiB) (≈ 2,25 GiB pro Tag; etwa 190 Ideen mit vollen Medien). Gebühr pro Byte und Blockgrenze begrenzen dies. Das ist eine bewusste Grenze: Das Register trägt nicht allen Klang und alle Bilder der Welt, sondern **ausgewählte Ideen**. Übertragungen (≈ 300 Byte) sind billig. Da Pruning die Dauerhaftigkeit der Einträge beschädigt, behalten Archivknoten alles; um die Last des Knotenbetriebs zu mildern, kann künftig ein beschnittener Knotentyp hinzukommen.

## 11. Schlüssel, Wallet und Wiederherstellung

Die Identität ist ein **Ed25519**-Schlüssel. Die Wallet leitet aus einer **24-Wörter-BIP-39**-[6]-Wiederherstellungsphrase mit SLIP-0010 [7] Schlüssel ab; aus demselben Schlüssel entsteht ein X25519-Schlüssel zur Verschlüsselung. Adressen haben die Form `fkm1…` (Bech32m [8], mit Prüfsumme).

Die Wallet läuft als WebAssembly im Browser (Schlüssel verlassen die Seite nie) oder als Kommandozeilenwerkzeug; **der Server sieht nie den privaten Schlüssel, die Wiederherstellungsphrase oder entschlüsselte private Inhalte**. Die Wiederherstellung erfolgt aus dem Register: Der gewickelte Schlüssel einer Idee liegt in der Ausgabe; mit den 24 Wörtern findet man das gesamte Guthaben und alle Ideen. Wer die Wörter verliert, verliert den Zugang zu seiner Idee; niemand kann sie zurückbringen.

## 12. Bedrohungsmodell und offene Grenzen

Ein Register muss auch klar sagen, welche Ansprüche es **nicht** erhebt.

1. **Priorität zeigt den ersten Eintragenden, nicht den ersten Denkenden.** Das Register beweist, *wann ein Inhalt erstmals ins Register geschrieben wurde* und welcher Schlüssel ihn besitzt. Wer nach Ihrem Eintrag denselben Inhalt schreibt, kann keine Priorität gewinnen; aber wer die Idee von Ihnen gehört oder anderswo gelesen hat, kann sie vor Ihnen hier schreiben. Deshalb wird empfohlen, wertvolle und noch nicht geteilte Ideen **privat** zu schreiben und vor einem Leck einzutragen.
2. **Es ist nicht an eine Autorität gebunden und verspricht nichts von einer Autorität.** So wie Bitcoin nicht das Geld eines Staates ist, ist dieses Register nicht die Eintragung einer Institution: Es braucht die Zustimmung keiner Behörde und verspricht die Zustimmung keiner Behörde. Es erzeugt einen **Nachweis von Eigentum und Zeit**; welches Gewicht dieser in einem Umfeld trägt, entscheidet dieses Umfeld.
3. **Dauerhaftigkeit ist zweiseitig.** Was geschrieben ist, lässt sich nicht löschen. PUBLIC-Inhalt ist für immer offen für alle; PRIVATE-Inhalt ist verschlüsselt, liegt aber in verschlüsselter Form für immer in jedermanns Hand. Wird die heutige Verschlüsselung in Zukunft gebrochen, können verschlüsselte Einträge geöffnet werden. Für wirklich langlebige Geheimnisse ist es sicherer, den Hash statt des Inhalts selbst zu schreiben.
4. **Risiko des kleinen Netzwerks.** Beim Start beginnt das Netzwerk mit einem einzigen Miner (dem Gründer) und zwei Seed-Knoten. In diesem Fall beruht die Sicherheit des Registers hauptsächlich auf dem Bitcoin-Anker (§8); die Blöcke nach dem letzten Anker (höchstens 36 Blöcke plus Ankertiefe) sind hinsichtlich Proof of Work schwach. Für wichtige Übertragungen und Zahlungen wird empfohlen, 6 Bestätigungen abzuwarten. Mit wachsender Minerzahl lockert sich diese Grenze.
5. **Zeit.** Die Blockzeit ist eine Aussage des Miners; der starke Beweis kommt vom verankerten Block, der eine tägliche Auflösung hat.
6. **Ein verlorener Schlüssel ist eine verlorene Idee.** Für die Wiederherstellungsphrase gibt es keine zentrale Wiederherstellung.
7. **Der Wert des Netzwerks ist nicht garantiert.** Den Wert der Münze telif bestimmt der Markt.

---

**Teil II: Mathematisches Modell und Analyse**

Dieser Teil **beweist** die Eigenschaften des oben beschriebenen Protokolls. Die Beweise stützen sich auf die einkodierten Regeln des Protokolls (Anhang A) und auf die in §13 aufgeführten ausdrücklichen Annahmen; jeder Satz nennt, auf welcher Annahme er beruht. Stellen, an denen ein Beweis nur eine Skizze ist oder auf einem bekannten Ergebnis beruht, geben das an. Die Zahlenwerte wurden mit Rechnungen gefunden, die mit dem Dokument reproduzierbar sind.

## 13. Notation, Annahmen und Angreifermodell

**Notation.**

| Symbol | Bedeutung |
|---|---|
| $H$ | SHA-256 (mit Domänentrennung verwendet: $H(\text{etiket}\,\Vert\,\dots)$) |
| $\tau$ | Zielblockzeit $=600$ s |
| $T$ | Blockziel (aus `bits` im Kopf dekodiert); gültiger Block: $\mathrm{Argon2id}(\text{başlık})\le T$ |
| $W$ | erwartete Versuchszahl (Arbeit) für einen Block, $W = 2^{256}/(T+1)$ |
| $N$, $S_0$ | Halbierungsintervall $N=210\,000$ Blöcke; $S_0=47\,500$ TELIF $=47\,500\cdot 10^{8}$ Einheiten |
| $q$, $p$ | Anteile der Rechenleistung von Angreifer und ehrlichem Netzwerk, $p+q=1$ |
| $\Delta$ | Ausbreitungsverzögerung eines Blocks im Netzwerk |
| $\sigma_n$ | der **Zustand** nach Verarbeitung der ersten $n$ Blöcke (§14) |

**Annahmen.** Die folgenden Ergebnisse gelten unter diesen Annahmen; keine ist protokollspezifisch.

- **(V1) SHA-256 ist kollisions- und urbildresistent.** Eine Kollision zu finden braucht $\approx 2^{128}$, ein Urbild $\approx 2^{256}$ Operationen. In der Datenschutzanalyse (§19) wird $H$ zusätzlich als *Zufallsorakel* modelliert.
- **(V2) Ed25519-Signaturen sind unter Angriff mit gewählten Nachrichten nicht fälschbar (EUF-CMA)** [RFC 8032].
- **(V3) XChaCha20-Poly1305 ist ein AEAD** (IND-CPA-Vertraulichkeit und Chiffretext-Integrität); es wird eine zufällige 192-Bit-Nonce verwendet.
- **(V4) Argon2id** verhält sich für den Proof of Work wie ein Zufallsorakel: Jeder Versuch ist unabhängig, die Erfolgswahrscheinlichkeit hängt nur vom Ziel ab, und die Kosten eines Versuchs sind konstant ($\approx 50$ ms auf einem Kern, 16 MiB Speicher).
- **(V5) Synchronität:** Die Ausbreitungsverzögerung ist viel kleiner als die Blockzeit ($\Delta \ll \tau$). Das ist auch die Standardannahme der Bitcoin-Analyse [1][11].
- **(V6) Der Angreifer** besitzt den Anteil $q$ der gesamten Rechenleistung, kann das Netzwerk (die Netzwerkzeit) nicht beliebig stören und V1–V4 nicht brechen; die Uhren ehrlicher Knoten weichen von der wahren Zeit höchstens um einige Minuten ab.

**Ziel.** Unter diesen Annahmen wird gezeigt: (i) Zustandsübergänge erhalten Ideen und Wert, und ein einziger Besitzer wird bestimmt; (ii) der Proof-of-Work-Prozess ist ein messbarer Poisson-Prozess, und die Schwierigkeitsanpassung hält ihn am Ziel; (iii) auch wenn das Netzwerk schrumpft, schreitet die Kette fort (Lebendigkeit); (iv) die Wahrscheinlichkeit, dass ein Angreifer einen bestätigten Eintrag rückgängig macht, fällt exponentiell mit der Zahl der Bestätigungen; (v) der Bitcoin-Anker reduziert die Sicherheit alter Geschichte auf Bitcoin; (vi) die Ansprüche an Privatsphäre, Verpflichtung und atomaren Tausch reduzieren sich auf kryptografische Primitive.

## 14. Zustandsmodell und Invarianten

**Definition 1 (Zustand).** Der Zustand des Registers ist das Tripel $\sigma = (U, F, h)$:

- $U$: nicht ausgegebene Ausgaben. Jedes $u \in U$ wird durch einen *Ausgabepunkt* $(\text{işlem\_kimliği},\ \text{sıra})$ benannt und trägt $(\text{değer},\ \text{sahip},\ \text{kilit},\ [\text{kayıt}])$.
- $F$: die Ideentabelle. Für jede Ideenkennung $i$ wird $F(i) = (\text{sahip},\ \text{çıktı noktası},\ \text{mod},\ \text{sayaç},\ \text{açıklandı})$ geführt. **Die Schlüsselmenge von $F$ schrumpft nie:**

$$\operatorname{dom}F_{n} \subseteq \operatorname{dom}F_{n+1}.$$

- $h$: Höhe.

**Definition 2 (Übergang).** $\mathrm{Uygula}(\sigma, tx)$ wendet eine gültige Transaktion auf den Zustand an: Es entfernt die Eingaben aus $U$, fügt die Ausgaben hinzu und aktualisiert $F$ gemäß den Ideeneinträgen. Eine ungültige Transaktion ändert den Zustand nicht. Ein Block ist die Anwendung geordneter Transaktionen; die erste Transaktion ist die Belohnungstransaktion (Coinbase). Der Zustand $\sigma_n$ ist **nur** eine Funktion der Folge der ersten $n$ Blöcke:

$$\sigma_n \;=\; \mathrm{Uygula}\bigl(\cdots\mathrm{Uygula}(\sigma_0, B_1)\cdots,\ B_n\bigr).$$

Jeder Knoten, der dieselbe Blockfolge verarbeitet, findet dasselbe $\sigma_n$ (die Regel ist deterministisch und enthält weder Zufall noch lokale Uhr).

**Satz 1 (Ideenerhaltung).** In jeder gültigen Transaktion setzt sich jede von den Eingaben getragene Idee in **genau einer** der Ausgaben fort; eine Idee kann nicht zerstört und nicht in zwei Ausgaben geteilt werden.

*Beweis.* Regelgemäß markiert jeder Ausgabeneintrag $\mathrm{claimed}[i]$, und eine Transaktion, die eine Idee ein zweites Mal markiert, wird mit dem Fehler „Idee in zwei Ausgaben“ abgelehnt (keine Teilung). Ist am Ende der Transaktion $\mathrm{claimed}[i]$ für eine Idee in den Eingaben nicht wahr, wird die Transaktion mit dem Fehler „Idee kann nicht zerstört werden“ abgelehnt (kein Verschwinden). Da eine gültige Transaktion beide Prüfungen besteht, wird die Menge der Ideen in den Eingaben eineindeutig auf die Menge der fortbestehenden Ideen in den Ausgaben abgebildet. ∎

**Folgerung 1 (einziger Besitzer).** Zu jedem Zeitpunkt ist der Besitzer einer Idee der Besitzer der sie tragenden nicht ausgegebenen Ausgabe, und es gibt genau eine solche Ausgabe. Der einzige Weg, die Idee zu übertragen, ist, diese Ausgabe auszugeben; das erfordert die Ed25519-Signatur des Besitzers (V2). Folglich kann unter V2 ein Nicht-Besitzer die Idee ohne Zustimmung des Besitzers weder übertragen noch aktualisieren noch offenlegen.

**Satz 2 (Kennungs-Eindeutigkeit, Nicht-Wiederholbarkeit).** Eine Ideenkennung wird in der Geschichte der Kette höchstens einmal erzeugt; die Transaktion, in der sie erzeugt wurde, kann nicht erneut angewandt werden.

*Beweis.* Die Ideenkennung wird abgeleitet durch

$$i \;=\; H\bigl(\text{“FKM-FIKIR-1”}\,\Vert\,\text{işlem\_kimliği}\,\Vert\,\text{çıktı\_sırası}\bigr).$$

Ein NEW-Eintrag ist nur gültig, solange $i \notin F$ (die Regel „Idee existiert bereits“), und da die Schlüsselmenge von $F$ nicht schrumpft, liegt $i$ nach einmaliger Erzeugung für immer in $F$. Wird dieselbe Transaktion (einschließlich des eingabelosen freien Mints) erneut angewandt, leitet sie dieselbe Kennung ab und wird abgelehnt. Dass zwei verschiedene $(\text{işlem},\text{sıra})$-Paare dieselbe Kennung ergeben, hieße eine Kollision in $H$ (V1: mit Wahrscheinlichkeit $\approx 2^{-128}$). ∎

*Anmerkung.* Dieser Satz besagt, dass eine eingabelose Mint-Transaktion auch nach einem Besitzerwechsel nicht wiederholt und zurückgenommen werden kann (im Code gibt es einen Test, der das prüft).

**Satz 3 (Zähler).** Der Zähler einer Idee ist gleich der Zahl der auf der Kette an dieser Idee eingetretenen KEEP- und REVEAL-Ereignisse; bei NEW ist er $0$ und sinkt in keinem Übergang. Der Zähler ist eine deterministische Funktion der Kette; niemand kann ihn von Hand ändern.

*Beweis.* Der Zähler wird nur innerhalb von $\mathrm{Uygula}$ bei jedem Ausgeben der die Idee tragenden Ausgabe durch $c \leftarrow c+1$ erhöht; es gibt keinen anderen Schreibweg. Da $\sigma_n$ nur eine Funktion der Blockfolge ist (Definition 2), ist es auch der Zähler. ∎

**Satz 4 (Werterhaltung).** In jeder normalen Transaktion ist die Summe der Eingabewerte nicht kleiner als die Summe der Ausgabewerte; die Differenz ist die Minergebühr:

$$\sum_{a\,\in\,\text{girdi}} v_a \;\ge\; \sum_{b\,\in\,\text{çıktı}} v_b,\qquad \varphi \;=\; \sum v_a - \sum v_b \;\ge\; 0 .$$

Der Wert der Belohnungstransaktion muss genau $\text{Ödül}(h) + \Phi_B$ betragen ($\Phi_B$ = Summe der Gebühren in diesem Block). Keine Transaktion außer der Belohnungstransaktion kann den gesamten ausgebbaren Wert erhöhen.

*Beweis.* Direkt aus der Regel: Eine Gebühr kann nicht negativ sein; bei der Belohnungstransaktion prüft `ApplyCoinbase`, dass der Wert $\text{Ödül}(h)+\Phi_B$ ist, sonst wird der Block abgelehnt. ∎

**Folgerung 2 (kein Double Spending).** In einer gültigen Kette wird eine Ausgabe höchstens einmal ausgegeben; denn das Ausgeben entfernt die Ausgabe aus $U$, und eine Transaktion, die sich auf eine entfernte Ausgabe bezieht, wird mit „unbekannte Eingabe“ abgelehnt. Double Spending ist nur *zwischen zwei verschiedenen Ketten* möglich; das ist eine Wahrscheinlichkeitsfrage, die von der Kettenwahl abhängt (§15, §18), nicht vom Zustandsmodell.

## 15. Der Proof-of-Work-Prozess: ein Poisson-Modell

**Definition 3.** Ein Argon2id-Versuch ist ein unabhängiger Bernoulli-Versuch (V4) mit Erfolgswahrscheinlichkeit, für das Ziel $T$,

$$\pi \;=\; \frac{T+1}{2^{256}}.$$

$W = 1/\pi$ ist die erwartete Versuchszahl. Im Mainnet ist das Anfangsziel $W_0 = 63\,000$.

**Satz 5 (Blockintervall ist exponentiell).** Ist die gesamte Versuchsrate des Netzwerks $R$ (Versuche/s), ist die Zeit bis zum nächsten Block $\mathrm{Exp}(\mu)$-verteilt, $\mu = R/W$. Die erwartete Zeit ist $W/R$; die Zahl der Blöcke in einem Intervall $t$ ist Poisson-verteilt mit Mittel $\mu t$.

*Beweis.* In einem kleinen Intervall $dt$ werden $R\,dt$ Versuche gemacht; die Wahrscheinlichkeit, dass keiner gelingt, ist

$$(1-\pi)^{R\,dt} \;\longrightarrow\; e^{-\pi R\,dt}$$

(hier ist $\pi \approx 1{,}6\cdot 10^{-5}$ sehr klein). Da die Versuche unabhängig und ohne Vorgeschichte sind, ist die Wartezeit gedächtnislos; die gedächtnislose stetige Verteilung ist die Exponentialverteilung. Die Summe exponentieller Wartezeiten ergibt den Poisson-Zählprozess. ∎

**Folgerung 3.** Die Schwanzwahrscheinlichkeit eines Intervalls ist

$$P(\text{aralık} > t) \;=\; e^{-\mu t}.$$

Beim Ziel ($\mu = 1/\tau$): Bei einem Mittel von 10 Minuten sind $36{,}8\,\%$ ($e^{-1}$) der Blockintervalle länger als 10 Minuten, $13{,}5\,\%$ ($e^{-2}$) länger als 20 Minuten und $0{,}25\,\%$ ($e^{-6}$) länger als 1 Stunde. Das ist kein Fehler des Systems, sondern die Natur des Proof of Work.

**Kosten.** Mit $W_0 = 63\,000$ und $\approx 50$ ms pro Versuch muss für ein Mittel von 600 s die Gesamtrate des Netzwerks

$$R \;=\; \frac{W}{\tau} \;=\; \frac{63\,000}{600} \;=\; 105\ \text{deneme/sn}$$

betragen; das sind $\approx$ **5,25 Kerne** ($105 \times 0{,}05$). Die Startschwierigkeit ist also so gewählt, dass sie von wenigen gewöhnlichen Computern getragen werden kann.

**Satz 6 (Waisenblock-Rate).** Ist die Ausbreitungsverzögerung $\Delta$, so ist die Wahrscheinlichkeit, dass ein Block mit einem anderen Block kollidiert und verwaist,

$$1 - e^{-\Delta/\tau} \;\approx\; \frac{\Delta}{\tau}.$$

*Beweis.* Ein Block kollidiert, wenn innerhalb der Zeit $\Delta$ ein anderer Block gefunden wird; nach Satz 5 ist diese Wahrscheinlichkeit $1 - e^{-\Delta/\tau}$. ∎

*Beispiel:* Für $\Delta = 2,\,10,\,30$ s beträgt die Waisenrate $0{,}33\,\%$, $1{,}65\,\%$, $4{,}9\,\%$. Da die Proof-of-Work-Verifikation $\approx 50$ ms dauert, ist die Verifikationsverzögerung in dieser Rechnung vernachlässigbar.

## 16. Schwierigkeitsanpassung, Stillstandsregel und Lebendigkeit

*Die Regeln dieses Abschnitts vor ASERT (das 144er-Fenster, die Stillstandsregel) gelten nur für die Blöcke 0 und 1, also bis der ASERT-Anker vorhanden ist; ab Block 2 gilt §16.5.*

**Schwierigkeitsanpassung.** Alle 144 Blöcke ($h \equiv 0 \pmod{144}$) wird das neue Ziel wie folgt gefunden. $A$ ist die tatsächliche Zeit über das Fenster der vorherigen 144 Blöcke (Differenz der Zeitstempel von erstem und letztem Block, 143 Intervalle); $E = 143\cdot 600 = 85\,800$ s ist die erwartete Zeit:

$$T' \;=\; T\cdot\frac{\operatorname{clamp}\!\bigl(A,\ E/4,\ 4E\bigr)}{E}\qquad(\text{genesis hedefini aşamaz}).$$

**Satz 7 (Anpassung, Mittel).** Ist die Rate des Netzwerks über ein Fenster konstant und greift die Begrenzung nicht, ist das erwartete Blockintervall im ersten Fenster nach der Anpassung

$$\tau\cdot\frac{143}{142}\;\approx\;604{,}2\ \text{sn}.$$

*Beweis.* $A$ ist die Summe von 143 unabhängigen $\mathrm{Exp}(\mu)$-Variablen: $A \sim \mathrm{Gamma}(143,\,1/\mu)$. Da die neue Arbeit $W' = W\cdot E/A$ ist, ist das neue mittlere Intervall $W'/R = (E/A)/\mu$. Für die Gamma-Verteilung gilt $\mathbb{E}[1/A] = \mu/142$, also

$$\mathbb{E}\!\left[\frac{E/A}{\mu}\right] \;=\; \frac{E}{142} \;=\; 600\cdot\frac{143}{142}. \qquad ∎$$

*Kommentar.* Es gibt eine kleine systematische Verlangsamung ($0{,}7\,\%$); sie entsteht aus der Jensen-Ungleichung und ist der von Bitcoin ähnlich ($\approx 0{,}05\,\%$ mit dessen 2015-Intervall-Fenster). Da die Zahl der Intervalle im Fenster klein ist, ist auch das Anpassungsrauschen groß: Die relative Standardabweichung von $A$ beträgt $1/\sqrt{143}\approx 8{,}4\,\%$.

**Satz 8 (Änderungsgrenze).** In einer einzelnen Anpassung kann das Ziel höchstens um den Faktor 4 schwerer oder leichter werden. In einem Netzwerk, dessen Rate plötzlich auf den Anteil $f<1$ fällt, beträgt das erwartete Blockintervall bis zur nächsten Anpassung $\tau/f$; das 144-Block-Fenster dauert $144\,\tau/f$. (Beispiel: Bei $f = 0{,}1$ 10 Tage.)

*Beweis.* Der erste Teil folgt aus der Definition der Begrenzung, der zweite aus Satz 5. ∎

Diese Wartezeit kann für kleine Netzwerke inakzeptabel sein; deshalb gibt es die **Stillstandsregel**.

**Stillstandsregel (v2).** Ist ein Block $D = 24\cdot 600 = 14\,400$ s (240 min) oder später nach dem Zeitstempel $t_p$ seines Vorgängers gestempelt, wird sein Ziel für jedes volle Intervall $D$ um den Faktor zwei leichter:

$$T_{\text{eff}} \;=\; T\cdot 2^{\lfloor (t - t_p)/D\rfloor}\qquad(\text{genesis hedefini aşamaz}).$$

**Die Erleichterung gilt nur für diesen Block**; der nächste Block kehrt zum Basisziel zurück.

**Satz 9 (Lebendigkeit).** Angenommen, das Netzwerk fällt auf den $f>0$-fachen Teil der Rate, auf die es kalibriert war ($\mu = f/\tau$). Wenn seit dem Vorgänger $s$ Sekunden vergangen sind, ist die Blockfindungsrate

$$\lambda(s) \;=\; \mu\cdot 2^{\lfloor s/D\rfloor}.$$

Die Wahrscheinlichkeit, dass kein Block gefunden wird, ist für $k=\lfloor t/D\rfloor$

$$P(\text{bekleme} > t) \;=\; \exp\!\Bigl(-\mu\,\bigl[\,D\,(2^{k}-1) + (t-kD)\,2^{k}\,\bigr]\Bigr),$$

die mit wachsendem $t$ **doppelt exponentiell** gegen null geht. Folglich ist für jedes $f>0$ die erwartete Wartezeit endlich: Die Kette schreitet fort, wie klein das Netzwerk auch wird.

*Beweis.* Bei einem Prozess mit zeitabhängiger Gefahrenrate $\lambda(s)$ ist die Überlebenswahrscheinlichkeit $\exp\!\bigl(-\int_0^t \lambda(s)\,ds\bigr)$. Da $\lambda$ stückweise konstant ist, ergibt das Integral

$$\mu\Bigl[D\,\bigl(1+2+\dots+2^{k-1}\bigr) + (t-kD)\,2^{k}\Bigr] \;=\; \mu\bigl[D(2^{k}-1) + (t-kD)\,2^{k}\bigr].$$

Da der Term $2^{k}$ mit $t$ exponentiell wächst, konvergiert der Schwanz für alle $t$. ∎

*Zahlenergebnis* (mit der Regel, erwartetes Blockintervall, wenn die Anpassung noch nicht erfolgt ist):

| Netzwerkrate ($f$) | Ohne die Regel | Mit der Regel (erwartet) | Wahrscheinlichkeit, dass die Regel greift (pro Block) |
|---|---|---|---|
| $1$ (normal) | 10 Min. | 10 Min. | $e^{-24}\approx 3{,}8\cdot 10^{-11}$ |
| $0{,}5$ | 20 Min. | 20 Min. | $e^{-12}\approx 6\cdot 10^{-6}$ |
| $0{,}1$ | 100 Min. | 96 Min. | $9\,\%$ |
| $0{,}01$ | 16,7 Std. | 7,7 Std. | $79\,\%$ |
| $0{,}001$ | 6,9 Tage | 18,5 Std. | $98\,\%$ |

Im Normalbetrieb wird die Regel **so gut wie nie** ausgelöst ($e^{-24}$); sie greift nur, wenn sich der größte Teil des Netzwerks zurückzieht.

**Satz 10 (Schwierigkeit lässt sich nicht per Zeitstempel senken).** Ein Miner kann die Stillstandserleichterung nicht allein dadurch erhalten, dass er den Zeitstempel vorverlegt: Für die Erleichterung eines Blocks ist $t \ge t_p + D$ nötig, für die Annahme des Blocks aber $t \le \text{jetzt} + 7200$ s (Zukunftsgrenze). Beides zusammen ergibt

$$\text{şimdi} \;\ge\; t_p + D - 7200 \;=\; t_p + 7200:$$

Nach der eigenen Uhr des Verifizierers müssen seit dem Stempel des Vorgängers mindestens **2 Stunden** vergangen sein. Die Erleichterung gilt zudem nur in diesem Block.

*Beweis.* Die Kombination der Ungleichungen; die Wahl $D>7200$ ($D=14\,400$) garantiert dies. ∎

*Anmerkung.* In der alten (v1) Regel war $D=7200$, und das erleichterte Ziel wurde auf spätere Blöcke übertragen; das erlaubte einem Miner, der Zeitstempel vorverlegte, die Schwierigkeit schrittweise zu senken. v2 schließt beide Lücken (aktiviert bei Block 85; frühere werden nach der alten Regel verifiziert). Gegen Zeitrücksetzungsangriffe zusätzlich: Der Block an der Fenstergrenze kann höchstens 600 s hinter seinen Vorgänger gestempelt werden, und jeder Block muss strikt größer als der **Median** (MTP) der vorherigen 11 Blöcke gestempelt sein.

**16.5 ASERT (Block 2 und danach).** In einem kleinen Netzwerk ändert sich die Rechenleistung plötzlich (ein Miner kommt oder geht); das 144-Block-Fenster und die $\times 4$-Grenze erfassen diese Schwankungen spät. Ab Block 2 wird das Ziel des nächsten Blocks in jedem Block nach einem absoluten Zeitplan wie folgt berechnet:

$$\text{hedef}(h) \;=\; \text{hedef}(A)\cdot 2^{\,\frac{(t_p - t_a^{-})\;-\;600\,(h_p - h_A + 1)}{\tau_{1/2}}} .$$

Hier ist $A$ der Ankerblock (Block 1); $t_p,\,h_p$ sind Zeit und Höhe des Vorgängers des neuen Blocks; $t_a^{-}$ ist die Zeit des Vorgängers des Ankers; $\tau_{1/2} = 14\,400$ s (4 Stunden) ist die **Halbwertszeit** (eine von der Blockzeit $\tau=600$ s in §13 getrennte Konstante).

Die Berechnung ist ganzzahlig und Festkomma (der Bruchteil von $2^x$ mit einem Polynom 3. Grades, relativer Fehler $<0{,}013\,\%$), liefert auf allen Knoten exakt dasselbe Ergebnis und kann das Genesis-Ziel nicht überschreiten.

> *Abbildung: Fällt die Hashleistung plötzlich auf ein Viertel, erleichtert ASERT das Ziel mit jedem Block exponentiell; die Blockzeit kehrt in etwa einem Tag zum Ziel zurück.*

**Satz 16a (Zeitplan-Invarianz).** Liegen alle Blöcke genau im Zeitplan ($t_p - t_a^{-} = 600\,(h_p - h_A + 1)$), ist das Ziel gleich dem von $A$. Liegt der Zeitplan um $\tau_{1/2}$ zurück, ist das Ziel 2-mal leichter; liegt er um $\tau_{1/2}$ vor, halb so leicht.

*Beweis.* Ist der Exponent $0$, ist der Bruchteil $0$ und der Multiplikator $65\,536 = 2^{16}$; wird das Ziel mit $2^{16}$ multipliziert und um 16 Bit verschoben, bleibt es gleich. Ist der Exponent $\pm\tau_{1/2}/\tau_{1/2} = \pm 1$, ist die Verschiebung $\pm 1$. ∎

**Satz 16b (Fehler summiert sich nicht; ein Zeitstempel betrifft einen einzelnen Block).** Das Ziel eines Blocks hängt nur vom Zeitstempel seines Vorgängers, seiner Höhe und vom Anker ab. Ein Miner kann den Zeitstempel seines eigenen Blocks höchstens um $\mathrm{MaxFutureSeconds} = 2$ Stunden vorsetzen; das erleichtert das Ziel des *nächsten* Blocks höchstens um den Faktor

$$2^{7200/14\,400} \;=\; \sqrt{2} \;\approx\; 1{,}41,$$

und der nächste ehrliche Block kehrt zum Zeitplan zurück. Ein andauernder Angriff bringt keinen Gewinn: Da ASERT auf den absoluten Zeitplan sieht, erzeugt das ständige Voraushalten der Zeitstempel nur eine einmalige, feste Verschiebung (die Fortschrittsrate der Zeitstempel pendelt sich weiter bei 600 s pro Block ein), und der Zeitstempel ist an die Medianregel (§3) und die Vorwärtsgrenze gebunden. Außerdem ist auch die Arbeit des erleichterten Blocks klein; die Regel der meisten Arbeit (§15) bevorzugt diese Kette nicht, sodass bei der Gabelwahl kein Vorteil entsteht. Das beseitigt strukturell die Schwäche der alten v1-Stillstandsregel „die Erleichterung wurde auf spätere Blöcke übertragen“.

**Satz 16c (Stabilität).** Bei konstanter Rechenleistung gilt für den Rückstand zum Zeitplan $L_n$ (kumulative Verzögerung)

$$\mathbb{E}\bigl[L_{n+1}-L_n \mid L_n\bigr] \;=\; 600\Bigl(2^{-(L_n - L^{*})/\tau_{1/2}} - 1\Bigr)\;\approx\;-\frac{600\ln 2}{\tau_{1/2}}\,\bigl(L_n - L^{*}\bigr).$$

Das heißt, $L_n$ erholt sich um $L^{*}$ pro Block mit dem Faktor

$$1-\frac{600\ln 2}{\tau_{1/2}}\;\approx\;0{,}97$$

(Zeitkonstante $\approx 35$ Blöcke, $\approx 6$ Stunden); die stationäre Abweichung ist

$$\sigma_L \;\approx\; \sqrt{\frac{600^{2}}{2\cdot 0{,}029}}\;\approx\;2{,}5\cdot 10^{3}\ \text{sn},$$

das heißt, das Zielrauschen beträgt etwa $\pm 13\,\%$. Fällt die Rechenleistung um den Faktor $k$, muss der Zeitplan um $\tau_{1/2}\log_2 k$ zurückfallen: $\approx 13$ Stunden für $k=10$, $\approx 6{,}3$ Stunden für $k=3$. Die Halbwertszeit ist ein Kompromiss: Wird sie lang gewählt, sinken der Zeitstempel-Hebel und das Rauschen, aber die Erholung eines kleinen Netzwerks vom Minerverlust verlangsamt sich (Bitcoin Cash verwendet 48 Stunden, weil sein Netzwerk groß ist).

*Beweisskizze.* Das Ziel ist $T_n = T_0\cdot 2^{L_n/\tau_{1/2}}$, und die mittlere Blockzeit ist umgekehrt proportional zum Ziel; die Linearisierung liefert den obigen stabilen Rückkopplungskoeffizienten. ∎

Ab Block 2 ersetzt ASERT die Stillstandsregel: Da nach einem langen Stillstand der Zeitstempel des ersten Blocks weit hinter dem Zeitplan liegt, wird das Ziel von selbst exponentiell leichter.

## 17. Anreiz, Angebot und Zeitplan

**Definition 4.** Blockbelohnung und Tail-Belohnung sind definiert als

$$\text{Ödül}(h) \;=\; \max\!\Bigl(\Bigl\lfloor \frac{S_0}{2^{\lfloor h/N\rfloor}}\Bigr\rfloor,\ T_{\text{kuyruk}}\Bigr)\ \text{tane},\qquad T_{\text{kuyruk}} = 100\cdot 10^{8}$$

(da $S_0/2^{8} = 185{,}5 > 100 > S_0/2^{9} = 92{,}8$, ist die Belohnung ab der 9. Halbierungsperiode $T_{\text{kuyruk}}$). Der Gründeranteil ist $F_0 = 1\,050\,000\,000$ telif und im Genesis in vier gleichen Tranchen gesperrt: Tranche $k \in \{1,2,3,4\}$ ist bei Höhe $h \ge 52\,500\cdot k$ ausgebbar.

**Satz 11 (Angebotswachstum).** Für $h \ge 9N$ ist die bis zur Höhe $h$ als Blockbelohnung ausgegebene Gesamtmenge

$$E(h) \;\le\; N\,S_0\,\bigl(2 - 2^{-8}\bigr) + (h - 9N)\,T_{\text{kuyruk}}$$

($N S_0 (2-2^{-8}) \approx 19{,}91$ Milliarden telif). Das Gesamtangebot ist $E(h)+F_0$. Die jährliche Rate des neuen Angebots

$$\frac{T_{\text{kuyruk}}\cdot 52\,560}{E+F_0}$$

sinkt monoton und konvergiert gegen $0$; das Angebot hat keine feste Obergrenze. Da die Betragsdarstellung auf 63 Bit begrenzt ist (`MaxMoney`), wird diese Grenze in $\approx 13\,000$ Jahren erreicht.

*Beweis.* Nach Satz 4 wächst das Angebot nur durch Belohnungstransaktionen. In den ersten neun Perioden ($N$ Blöcke) ist die Belohnung $\lfloor S_0/2^k\rfloor \le S_0/2^k$; die Summe ist

$$\sum_{k=0}^{8} \frac{N S_0}{2^{k}} \;=\; N S_0\,\bigl(2 - 2^{-8}\bigr).$$

Da $N S_0 = 210\,000 \cdot 47\,500 = 9\,975\,000\,000$ telif ist, sind das $\approx 19{,}91$ Milliarden. Jeder weitere Block prägt genau $T_{\text{kuyruk}}$. Ganzzahlabschneiden und die nicht geprägte Belohnung der Höhe 0 (Genesis) verringern die Summe nur. Die Rate: Sie sinkt, wenn der Nenner wächst. ∎

> *Abbildung: TELIF-Blockbelohnung. Sie halbiert sich alle 210.000 Blöcke (≈ 4 Jahre) und bleibt, sobald die Untergrenze (T) erreicht ist, für immer konstant.*

> *Abbildung: TELIF-Gesamtmenge. In den ersten 36 Jahren werden ≈ 19,9 Milliarden als Blockbelohnung ausgegeben; danach wächst die Menge linear und sehr langsam, eine feste Obergrenze gibt es nicht.*

**Folgerung 4 (Ausgabeplan).** Bei $\approx 52\,560$ Blöcken pro Jahr ist die insgesamt als Blockbelohnung ausgegebene Menge (Milliarden TELIF):

| Jahr | 1 | 2 | 4 | 8 | 12 | 16 | 20 | 40 |
|---|---|---|---|---|---|---|---|---|
| Kumulativ | 2,50 | 4,99 | 9,98 | 14,97 | 17,46 | 18,71 | 19,33 | 19,93 |

Nach dem 36. Jahr fügt die Tail-Belohnung $\approx 0{,}005$ Milliarden pro Jahr hinzu (im 100. Jahr beträgt die Summe $\approx 20{,}25$ Milliarden).

**Die Münze patent.** In jedem Block wird dem Miner zusammen mit telif auch patent geprägt: Die Anfangsbelohnung ist $S_0/10 = 4\,750$, dieselbe Halbierung, mit einer Tail-Belohnung von $T_{\text{kuyruk}}/10 = 10$ PATENT für immer; das Angebot hat keine feste Obergrenze. Im Genesis erhält der Gründer 105 Millionen PATENT (ein Zehntel des telif-Anteils), in denselben vier Tranchen gesperrt. **Assetserhaltung:** In jeder Transaktion gilt für jedes Asset $a$ außer telif

$$\sum_{\text{girdi}} v^{(a)} \;=\; \sum_{\text{çıktı}} v^{(a)} \;+\; \text{yakılan}^{(a)};$$

die einzige Ausnahme ist das für jede neue erfindungsartige Idee verbrannte $1$ PATENT (**Satz 11a**). telif und patent lassen sich nicht ineinander umwandeln, und patent entsteht nur durch die Blockbelohnung. Die Transaktionsgebühr ist immer in telif.

(Der Gründeranteil sind zudem 1,05 Milliarden, geteilt in vier, die bei den Blöcken 52.500, 105.000, 157.500 und 210.000 geöffnet werden.) Die pro Jahr ausgegebene neue Menge beträgt in den ersten vier Jahren $\approx 2{,}50$ Milliarden, in den nächsten vier Jahren $\approx 1{,}25$ Milliarden, dann halbiert sie sich weiter. Die Halbierung erzeugt wie bei Bitcoin eine fallende Ausgaberate: Das jährliche Verhältnis **neues Angebot / aktuelles Angebot** sinkt monoton.

**Satz 12 (Sperrfestigkeit).** Keine Transaktion, die eine gesperrte Gründerausgabe vor der Sperrhöhe ausgibt, kann in einem gültigen Block stehen.

*Beweis.* $\mathrm{Uygula}$ vergleicht die Höhe, bei der die Ausgabe ausgegeben wird, mit $\text{Kilit}$ und lehnt bei $h<\text{Kilit}$ ab; die Sperre liegt in der Ausgabe und kann nicht geändert werden (eine Ausgabe ändert sich nur durch Ausgeben). ∎

**Mining-Ökonomie (ein Modell, kein Satz).** Betragen die Kosten eines Miners pro Versuch $e$ (Strom und Hardware-Abschreibung) und der Preis eines telif $P$, ist der erwartete Ertrag pro Versuch $\pi\cdot P\cdot(\text{Ödül}+\text{ücret})$. In einem Gleichgewicht freier Teilnahme wächst das Netzwerk, bis der Gewinn des Grenz-Miners null ist:

$$P\cdot\bigl(\text{Ödül}+\text{ücret}\bigr) \;=\; W\cdot e\qquad(\text{blok başına sıfır-kâr koşulu}).$$

Die rechte Seite sind die Gesamtkosten, einen Block zu finden; die linke Seite ist der Ertrag des Blocks. Daraus folgt: Das **Sicherheitsbudget** des Netzwerks beträgt pro Block $P\cdot(\text{Ödül}+\text{ücret})$, und mit fallendem Preis sinkt auch die Proof-of-Work-Sicherheit (Schwierigkeit). Deshalb wird in einem kleinen Netzwerk ein Teil der Sicherheit von außen, vom Bitcoin-Anker, gemietet (§18). Das bekannte Ergebnis zur Anreizverträglichkeit ehrlichen Minings lautet: Ist $q$ klein ($q<1/3$ für $\gamma=0$), ist ehrliches Mining die beste Antwort auf Selfish Mining [10]; dieses Ergebnis beweisen wir hier nicht neu.

## 18. Sicherheitsanalyse: Double Spending und Bitcoin-Anker

**Modell.** Ein Angreifer zeigt dem Empfänger eine Transaktion; der Empfänger liefert die Ware, nachdem er $z$ Bestätigungen abgewartet hat. Währenddessen gibt der Angreifer dieselbe Ausgabe auf einer geheimen Kette an sich selbst aus und versucht dann, die ehrliche Kette zu überholen. Jeder neue Block stammt unabhängig mit Wahrscheinlichkeit $p$ vom ehrlichen Netzwerk und mit $q$ vom Angreifer (Satz 5; $p+q=1$).

**Satz 13 (Aufholwahrscheinlichkeit).** Liegt der Angreifer $z$ Blöcke hinter der ehrlichen Kette und ist $q<p$, ist die Wahrscheinlichkeit, sie eines Tages einzuholen,

$$P_{\text{yakala}}(z) \;=\; \Bigl(\frac{q}{p}\Bigr)^{z}\qquad(q\ge p\ \text{ise}\ 1).$$

*Beweis.* Die Differenz $D_n$ ist ein Random Walk: $+1$ bei einem ehrlichen Block (Wahrscheinlichkeit $p$), $-1$ bei einem Angreiferblock (Wahrscheinlichkeit $q$). Sei $r$ die Wahrscheinlichkeit, dass die Differenz um eine Stufe sinkt. Im ersten Schritt findet entweder der Angreifer sofort ($q$) oder der Ehrliche ($p$), und die Differenz wächst um eins; dann muss sie um zwei Stufen fallen:

$$r \;=\; q + p\,r^{2}.$$

Die Wurzeln sind $r=1$ und $r=q/p$; für $q<p$ ist, da die Drift des Walks zur ehrlichen Seite zeigt, die gültige Wurzel die kleinere, $q/p$. Da $z$ Stufen $z$ voneinander unabhängige, nacheinander fallende Stufen sind, ist die Wahrscheinlichkeit $r^{z}$. Ist $q\ge p$, kehrt der Walk zwangsläufig zu null zurück. ∎

**Satz 14 (Nakamoto, Poisson-Behandlung).** Der Fortschritt des Angreifers auf der geheimen Kette, während das ehrliche Netzwerk $z$ Blöcke findet, wird als Poisson mit Mittel $\lambda = z\,q/p$ angenähert. Die Wahrscheinlichkeit, dass der Angreifer schließlich Erfolg hat, ist

$$P(z,q) \;=\; 1 - \sum_{k=0}^{z} \frac{e^{-\lambda}\lambda^{k}}{k!}\Bigl(1 - \Bigl(\frac{q}{p}\Bigr)^{z-k}\Bigr).$$

*Beweisskizze.* Die Wahrscheinlichkeit, dass der Angreifer $k$ Blöcke findet, ist Poisson; ist $k\ge z$, hat er bereits eingeholt, ist $k<z$, holt er nach Satz 13 mit $(q/p)^{z-k}$ ein. Die Regel der totalen Wahrscheinlichkeit liefert den obigen Ausdruck [1]. ∎

*Zahlenergebnis.* Unten sind die Werte von $P(z,q)$ angegeben (mit den Rechnungen dieses Dokuments erzeugt; für $q=0{,}1$, $z=6$ stimmt es mit dem Wert $0{,}0002428$ in Nakamotos Originaltabelle überein):

| $q$ ↓ / $z$ → | 1 | 3 | 6 | 12 | 24 |
|---|---|---|---|---|---|
| $0{,}10$ | $0{,}205$ | $0{,}0132$ | $0{,}000243$ | $9\cdot 10^{-8}$ | $1\cdot 10^{-14}$ |
| $0{,}20$ | $0{,}416$ | $0{,}103$ | $0{,}0143$ | $0{,}00029$ | $1{,}4\cdot 10^{-7}$ |
| $0{,}30$ | $0{,}628$ | $0{,}325$ | $0{,}132$ | $0{,}0236$ | $0{,}00081$ |
| $0{,}40$ | $0{,}829$ | $0{,}664$ | $0{,}504$ | $0{,}306$ | $0{,}120$ |
| $0{,}45$ | $0{,}920$ | $0{,}844$ | $0{,}766$ | $0{,}651$ | $0{,}490$ |

> *Abbildung: Nakamotos Berechnung (Satz). Mit wachsendem Anteil q an der Hashleistung steigt die für Sicherheit nötige Zahl der Bestätigungen z rasch an.*

Die nötige Zahl an Bestätigungen, um die Erfolgswahrscheinlichkeit unter $0{,}001$ zu drücken: $z=5$ für $q=0{,}10$, $11$ für $0{,}20$, $24$ für $0{,}30$, $89$ für $0{,}40$. **Kommentar:** Die von uns empfohlenen 6 Bestätigungen können als sicher gelten, wenn die Netzwerkstärke des Angreifers bis zu $10\,\%$ beträgt; bei $30\,\%$ genügen sie nicht. Ein Angreifer mit der Mehrheit ($q\ge 1/2$) hat immer Erfolg; in diesem Fall gibt Proof of Work keinerlei Sicherheit.

**Die Wirklichkeit des kleinen Netzwerks.** Beim Start liegt der größte Teil der Arbeit in der Hand einer einzigen Partei (des Gründers); es gibt also **keine** Garantie, dass $q$ klein ist. Deshalb verlassen wir uns nicht allein auf die Ergebnisse der beiden vorigen Sätze und fügen eine zweite Schicht hinzu.

**Definition 5 (Anker).** Anker werden alle 36 Blöcke gesetzt; die folgende Analyse verwendet die Vielfachen von 144, die eine Teilmenge davon sind (häufigeres Verankern liefert nur eine engere Schranke). Der $j$-te Anker ist die Sammlung der Kennung $B = \text{blok}_{144j}$ in einer Bitcoin-Transaktion mit OpenTimestamps und deren Aufnahme in den Bitcoin-Block $\beta_j$.

**Satz 15 (Anker).** Unter V1 erfordert es, wenn $\beta_j$ in der Bitcoin-Kette in der Tiefe $d$ Blöcke bestätigt ist, für einen von $B$ (bei Höhe $\le 144j$) verschiedenen Block $B'$ einen gültigen Ankerbeweis zu erzeugen entweder eine Kollision in SHA-256 ($\approx 2^{128}$) oder Bitcoin tiefer als $d$ Blöcke neu zu schreiben. Folglich ist die Kostenschranke für das Neuschreiben einer verankerten Geschichte gegenüber einem Verifizierer, der den Anker prüft, unabhängig von der eigenen Arbeit von fikrimdir durch die Sicherheit von Bitcoin begrenzt: Nach Satz 13 gilt für den eigenen Anteil $q_{\mathrm{BTC}}$ von Bitcoin

$$\Bigl(\frac{q_{\mathrm{BTC}}}{p_{\mathrm{BTC}}}\Bigr)^{d}.$$

*Beweis.* Der OpenTimestamps-Beweis ist eine $H$-Kette, die vom Hash von $B$ zur Bitcoin-Transaktion und zur Merkle-Wurzel von $\beta_j$ reicht. Denselben Beweis für ein anderes $B'$ zu erzeugen heißt entweder eine Kollision in einem Glied der Kette oder einen anderen Bitcoin-Block (mit anderem Inhalt) gültig zu machen. Letzteres erfordert, $\beta_j$ in der Tiefe von $d$ Blöcken zu ändern; seine Wahrscheinlichkeit ist Satz 13 angewandt auf Bitcoin. ∎

**Folgerung 5 (Zeit).** Jeder vor $B$ geschriebene Eintrag hat **vor** der Zeit von $\beta_j$ existiert ($\pm$ Zeitstempeltoleranz von Bitcoin, etwa zwei Stunden). Der Anker sagt nur „existierte spätestens zu dieser Zeit“; er sagt nicht „existierte vorher nicht“ und gibt keine Sicherheit für die letzten $\le 144$ Blöcke nach dem Anker; in diesem Bereich beruht die Sicherheit auf Proof of Work (Sätze 13–14) und der Richtlinie der 144-Block-Reorg-Grenze.

## 19. Privatsphäre, Verpflichtung und Offenlegung

**Definition 6 (Verpflichtung).** Die Verpflichtung ist

$$\text{taahhüt} \;=\; H\bigl(\text{“FKM-COMMIT-1”}\,\Vert\,\text{tuz}\,\Vert\,\text{metin}\bigr),$$

wobei $\text{tuz}$ ein gleichverteilt zufälliger 256-Bit-Wert ist. Bei einem PRIVATE-Eintrag wird in die Kette

$$C \;=\; \text{nonce}\,\Vert\,\mathrm{AEAD}_{K}\bigl(\text{tuz}\,\Vert\,\text{metin}\bigr),$$

die Verpflichtung und das an den X25519-Schlüssel des Besitzers gewickelte $K$ geschrieben.

**Satz 16 (Bindung).** Ein gültiges REVEAL zeigt, dass der verschlüsselte Inhalt auf der Kette **genau** zum offengelegten Text gehört und dass sich der offengelegte Text seit dem Block, in dem der verschlüsselte Inhalt geschrieben wurde, nicht geändert hat; andernfalls wäre unter V1 eine Kollision in $H$ zu finden.

*Beweis.* REVEAL schreibt $K$ und $\text{tuz}$ in die Kette, und die Knoten prüfen, dass der Inhalt von $C$ unter $K$ von $\mathrm{AEAD}$ erfolgreich entschlüsselt wird und dass das entschlüsselte $(\text{tuz}\,\Vert\,\text{metin})$ mit der verzeichneten Verpflichtung übereinstimmt. Ergäben zwei verschiedene $(\text{tuz}',\text{metin}')\ne(\text{tuz},\text{metin})$ dieselbe Verpflichtung, wäre das eine $H$-Kollision (V1: Wahrscheinlichkeit $\le 2^{-128}$). Die AEAD-Integrität (V3) verhindert, dass $C$ unter $K$ zu einem anderen Klartext entschlüsselt. Da $C$ und die Verpflichtung im Block liegen, in dem sie geschrieben wurden, hat sich der Text seit diesem Block nicht geändert und existierte in (oder vor) diesem Block. ∎

**Folgerung 6.** Ein Besitzer, der eine Idee PRIVATE schreibt und Jahre später offenlegt, beweist allen, dass der Inhalt an dem **Tag** existierte, an dem er geschrieben wurde (über Zeit, Block und Anker; Satz 15). Das Datum der Schlüsselofflegung beeinflusst das Datum des Entstehens des Inhalts nicht.

**Satz 17 (Privatsphäre).** Ein Angreifer, der weder $K$ noch den Schlüssel des Besitzers kennt, kann nicht mit einem größeren Vorteil als der Summe der folgenden drei Terme unterscheiden, welcher von zwei gewählten Texten gleicher Länge geschrieben wurde:

$$\text{Avantaj}\;\le\;\mathrm{Adv}_{\mathrm{AEAD}}^{\text{XChaCha20-Poly1305}} \;+\; q_H\cdot 2^{-256} \;+\; \mathrm{Adv}_{\mathrm{CDH}}^{\text{X25519}}.$$

*Skizze.* (i) Der verschlüsselte Inhalt ist unter einem zufälligen und unabhängigen $K$ AEAD-IND-CPA (V3). (ii) Die Verpflichtung ist $H(\dots\Vert\,\text{tuz}\,\Vert\,\text{metin})$; da das Salt 256 Bit lang, gleichverteilt und geheim ist, bedeutet das Unterscheiden der Verpflichtung vom Text bei einem Zufallsorakel $H$, das Salt zu erraten (höchstens $q_H\cdot 2^{-256}$, wobei $q_H$ die Zahl der Orakelanfragen ist). (iii) Die gewickelte Form von $K$ ist eine ECIES-Konstruktion (kurzlebiges X25519 + AEAD); ihre Vertraulichkeit reduziert sich auf die Computational-Diffie-Hellman-Annahme. Da die drei Komponenten mit unabhängigen Schlüsseln/Zufall verwendet werden, addieren sich die Vorteile durch ein hybrides Argument. ∎

**Ehrliche Grenzen (außerhalb des Beweisumfangs).** Die **Länge** des verschlüsselten Inhalts (abgesehen von einem festen Aufschlag von 72 Byte) und die offene Notiz leckt entwurfsbedingt. Gegen künftige Quantencomputer sind Ed25519 und X25519 nicht sicher (jede Ausgabe hat ein Feld **Asset-Kennung** (heute nur telif) und ein Feld **Signaturschema**: Heute ist nur Ed25519 gültig, ein quantenresistentes Schema kann später ohne Gabelung hinzugefügt werden); bei SHA-256 und AEAD halbiert sich nur der Sicherheitsabstand. Verschlüsselte Einträge liegen für immer in jedermanns Hand (§12-3).

**Satz 18 (schlüsselfreie Wiederherstellung).** Hat der Besitzer nur den 24-Wörter-Seed, werden die $K$-Schlüssel all seiner Ideen deterministisch aus den Ausgaben auf der Kette wiederhergestellt.

*Beweis.* Der Seed leitet mit SLIP-0010 die Ed25519- und X25519-Schlüssel ab; jede Ausgabe trägt die für den Besitzer gewickelte Form von $K$:

$$K \;=\; \mathrm{Çöz}\bigl(\text{sahibin gizli X25519 anahtarı},\ \text{sarılı anahtar}\bigr).$$

Kein weiterer Zustand ist nötig. ∎

## 20. Atomarer Tausch

**Satz 19 (Atomarität).** In einer Tauschtransaktion geschehen die Übertragung der Ideen-Ausgabe des Verkäufers und die Zahlung des Käufers entweder gemeinsam oder gar nicht; keine Partei kann die Transaktion nach der Signatur der anderen ändern.

*Beweis.* (1) *Alles oder nichts:* Eine Transaktion besteht die Gültigkeitsprüfung als Ganzes, und der Zustandsübergang wird in einem Schritt angewandt ($\mathrm{Uygula}$ macht bei einem Fehler rückgängig). (2) *Unveränderlichkeit:* Die Nachricht jeder Signatur ist

$$m_j \;=\; H\bigl(\text{“FKM-SIG-2”}\,\Vert\,\text{ağ}\,\Vert\,\text{işlem\_kimliği}\,\Vert\,\text{nonce}\,\Vert\,\text{girdi\_sırası}\bigr);$$

die Transaktionskennung deckt **alle** Eingaben und Ausgaben der Transaktion ab. Nachdem eine Signatur geleistet wurde, ändert die Änderung irgendeiner Eingabe oder Ausgabe die Transaktionskennung und damit die Signaturnachricht; unter V2 kann keine neue gültige Signatur erzeugt werden. (3) *Keine Kreuzverwendung:* Das Domänentrennungs-Etikett und die Netzwerkkennung verhindern, dass eine Signatur in einem anderen Kontext (z. B. einem Testnetz) wiederverwendet wird. ∎

**Folgerung 7 (was nicht garantiert wird).** Der Tausch garantiert die Übertragung des *auf der Kette verzeichneten Rechts*; er garantiert **nicht automatisch**, dass der Verkäufer den PRIVATE-Inhalt wirklich liefert, da Knoten die Verpflichtung ohne Kenntnis des Schlüssels nicht mit dem verschlüsselten Text vergleichen können (§6). Die Wallet des Käufers prüft vor der Zahlung, dass der gewickelte Schlüssel den Inhalt öffnet und mit der Verpflichtung übereinstimmt (`verifyHandoverKey` im Abschlussschritt des Tauschs).

## 21. Beweispaket, leichte Verifikation und Speicherökonomie

**Satz 20 (Größe des Beweispakets und Verifikationskosten).** Ein Beweispaket enthält die Transaktion, einen Merkle-Pfad, höchstens 144 Köpfe und eine `.ots`-Datei. Der Merkle-Pfad umfasst $\lceil \log_2 n\rceil\cdot 32$ Byte ($n$ ist die Zahl der Transaktionen im Block; bei einem 16-MiB-Block $n\le 2^{17}$ $\Rightarrow$ Pfad $\le 544$ Byte). Die Köpfe umfassen $\le 144\cdot 92 = 13\,248$ Byte. Die Verifikation sind $\le 144$ Argon2id-Berechnungen, also etwa 7 s.

*Beweis.* In einem Binärbaum ist die Pfadlänge gleich der Tiefe; Kopfgröße und -zahl sind Protokollkonstanten; der Proof of Work jedes Kopfes ist ein Argon2id-Aufruf ($\approx 50$ ms). ∎

**Satz 21 (Korrektheit).** Akzeptiert der Verifizierer ein Paket, liegt der Eintrag im Paket entweder wirklich in der verankerten Kette, oder der Angreifer hat (unter V1) eines der folgenden getan: eine Merkle-Kollision, den Proof of Work für bis zu 144 Köpfe neu erbringen ($\approx 144\cdot W$ Versuche) oder das Bitcoin-Neuschreiben aus Satz 15.

*Beweis.* Die Annahme ist das Bestehen dreier Prüfungen: (a) Der Merkle-Pfad erreicht die Wurzel des Kopfes (sonst eine Kollision in $H$); (b) die Köpfe sind verkettet, und der Proof of Work jedes Kopfes erfüllt sein eigenes Ziel (sonst wurde die Arbeit neu erbracht); (c) der `.ots`-Hash ist gleich der Kennung des verankerten Blocks und erreicht Bitcoin (Satz 15). ∎

**Leichter Client.** Ein Client, der nur die Köpfe verfolgt, lädt $52\,560\cdot 92 \approx 4{,}84$ MB pro Jahr herunter.

**Satz 22 (Speicherwachstum).** Da ein Blockkörper höchstens 16 MiB umfasst, wächst das Register im schlimmsten Fall um $144\cdot 16\ \text{MiB}\approx 2{,}25$ GiB pro Tag, $\approx 820$ GiB ($\approx 0{,}88$ TB) pro Jahr. Bei normaler Nutzung (Übertragung $\approx 300$ Byte; Text $\approx 10$ KiB) liegt das Wachstum weit darunter.

*Beweis.* $16\ \text{MiB}\cdot 144\cdot 365 \;=\; 8{,}82\cdot 10^{11}$ Byte. ∎

**Spam-Ökonomie.** Die für die Annahme einer Transaktion nötige **Hashcash**-Arbeit sind $2^{b}$ SHA-256-Berechnungen ($b=20$ Bit bei Transaktionen $\le$ 16 KiB, $b=22$ Bit bei Transaktionen von 16–64 KiB); also $\approx 10^{6}$ und $\approx 4\cdot 10^{6}$ Hashes. Eine CPU schafft das in Sekunden, eine GPU in Millisekunden. Hashcash ist daher **keine** starke Spam-Sperre, sondern eine Eingangsschwelle, die versehentliches oder simpelstes Massenschreiben verhindert. Die wirkliche Obergrenze ziehen zwei Dinge: (i) die Blockkapazität (Satz 22) und (ii) dass jede Transaktion über 64 KiB mindestens 1 Einheit pro Byte Gebühr zahlt ($1\ \text{GiB}\approx 10{,}7$ TELIF). Transaktionen mit Gebühr kann per Minerrichtlinie Vorrang eingeräumt werden; das ist keine Konsensregel.

*Die wirtschaftliche Bedeutung der Speicherung:* Der lebenslange Speicherpreis einer Idee ist direkt proportional zur Größe und hat eine feste Untergrenze (12 MB $\approx 0{,}12$ TELIF). Steigt der Wert von telif, steigen die realen Kosten pro Idee; das Protokoll passt das nicht automatisch an (die Gebührenuntergrenze ist in Einheiten/Byte fest). Das ist eine bewusste Entscheidung für Einfachheit; sie kann künftig mit einer Konsensversion geändert werden.

## 22. Übersicht der Sätze und Ehrlichkeit über den Maßstab

| # | Aussage | Grundlage |
|---|---|---|
| T1 | Ideenerhaltung (verschwindet nicht, teilt sich nicht) | Zustandsregel |
| T2 | Ideenkennung eindeutig, Transaktion nicht wiederholbar | V1 |
| T3 | Zähler deterministisch und nicht fallend | Zustandsregel |
| T4 | Werterhaltung; Belohnung $=$ Belohnung $+$ Gebühr | Zustandsregel |
| T5 | Blockintervall exponentiell, Blockzahl Poisson | V4 |
| T6 | Waisenrate $\approx \Delta/\tau$ | T5, V5 |
| T7 | Erwartetes Intervall nach Anpassung $604{,}2$ s | Gamma-Verteilung |
| T8 | Höchstens $\times 4$ pro Anpassung; bei Rückzug des Netzwerks $144\,\tau/f$ | Regel |
| T9 | Lebendigkeit: doppelt exponentieller Schwanz | T5 |
| T10 | Schwierigkeit lässt sich nicht per Zeitstempel senken | $D>7200$ |
| T11 | Angebot: $\approx 19{,}91$ Mrd. in den ersten 36 Jahren, danach $\approx 5{,}3$ Mio. pro Jahr (Tail-Emission); keine feste Obergrenze | T4 |
| T12 | Sperrfestigkeit | Zustandsregel |
| T13 | Aufholwahrscheinlichkeit $(q/p)^{z}$ | Walk-Analyse |
| T14 | Nakamoto-Poisson-Formel | T5, T13 |
| T15 | Anker: Sicherheit alter Geschichte reduziert sich auf Bitcoin | V1, Bitcoin |
| T16 | Bindung der Verpflichtung | V1, V3 |
| T17 | Privatsphäre | V3, V1 (RO), CDH |
| T18 | Schlüsselfreie Wiederherstellung | SLIP-0010 |
| T19 | Atomarität des Tauschs | V2, Zustandsregel |
| T20–21 | Paketgröße, Verifikationskosten, Korrektheit | V1, T15 |
| T22 | Obergrenze des Speicherwachstums | Blockgrenze |

**Ehrlichkeit über den Maßstab.** Diese Sätze zeigen, dass das *Protokoll* korrekt arbeitet; sie zeigen nicht, dass das *Netzwerk* sicher ist. Die Sicherheit hängt von $q$ ab, dem Anteil ehrlicher Rechenleistung, und beim Start ist **nicht bekannt**, dass $q$ klein ist; deshalb wurde ein Teil der Sicherheit dem Anker (T15) aufgeladen, und der Anker schützt nicht die letzten $\le 144$ Blöcke (Folgerung 5). Wir messen unsere Erwartungen an diesen Sätzen: Mit wachsendem Netzwerk schrumpft das $q$ von T13–T14, und die Zahlen in den Tabellen gelten tatsächlich.

## 23. Schluss

Der Wert einer Aussage hängt oft davon ab, zeigen zu können, *wann und in wessen Hand sie geschrieben wurde*. Hier haben wir ein System vorgeschlagen, das diese beiden Angaben (den Inhalt und die Zeit des Eintrags) ohne dritte Partei in einem durch Proof of Work geschützten gemeinsamen Register mit dem Schlüssel des Besitzers verschließt; das privat oder öffentlich geschrieben, übertragen, verkauft und Jahre später unabhängig überprüft werden kann. Das Register beginnt, indem es die eigene Sicherheit des Netzwerks auf Bitcoin stützt, und steht mit wachsender Teilnehmerzahl auf eigenen Füßen.

Dies ist ein Anfang: Die Bits in fikrimdir sind der Boden dafür, dass die Art, wie ein Mensch eine Idee ausdrückt, in Schrift, Bild und Klang, in der digitalen Welt existiert, ohne verloren zu gehen.

---

## Anhang A. Protokollparameter (Version 2)

| | |
|---|---|
| Netzwerk | Mainnet, Netzwerkkennung `FKMD`; P2P TCP 7717 |
| Signatur / Hash | Ed25519 / SHA-256 (domänengetrennt) |
| Block-Proof-of-Work | Argon2id, t=1, m=16 MiB, p=1 |
| Blockzeit | Ziel 600 s; 144er-Fensterregel für Blöcke 0–1; **ab Block 2 in jedem Block ASERT** (Halbwertszeit 4 Stunden) |
| Blockkörper | ≤ 16 MiB |
| Minerbelohnung | 47.500 TELIF, halbiert alle 210.000 Blöcke; die Belohnung wird bei 100 TELIF fixiert und währt für immer (keine feste Angebotsgrenze); ≈ 5 % Gründeranteil im Genesis gesperrt (vier Tranchen, etwa einmal im Jahr geöffnet) |
| Coinbase-Reife | 100 Blöcke |
| Unveränderlichkeit | UPDATE ungültig: Eine Idee wird einmal geschrieben und bleibt |
| Idee | Text ≤ 10 KiB UTF-8; offene Notiz ≤ 512 Byte; Bild/Clip ≤ 12 MiB; Audio ≤ 1 MiB; ≤ 16 Verweise; Zähler uint64 |
| Transaktion | ≤ 12 MiB + 1 MiB + 96 KiB; ≤ 128 Eingaben; ≤ 64 Ausgaben |
| Spam-Regel | ≤ 64 KiB: Hashcash (20–24 Bit) **oder** Gebühr ≥ 1 Einheit/Byte; über 64 KiB: nur Gebühr; ab Block 2 gebührenfreie Transaktionen pro Block ≤ 32 |
| Bestätigung | 1 = in einen Block aufgenommen; 6 = endgültig (für Übertragungen und Zahlungen empfohlen) |
| Anker | alle 36 Blöcke, OpenTimestamps (Bitcoin) |
| Adresse / Wiederherstellung | Bech32m `fkm1…` / BIP-39 24 Wörter, SLIP-0010 `m/7717'/0'/i'` |

## Anhang B. Genesis

Der Genesis-Block wurde am **21. Dezember 2026** festgelegt. Die Nachricht des Blocks ist ein Satz von 170 Byte (auf der Kette selbst lesbar); als Bitcoin-Referenz sind **Block 981060** und sein Hash (`000000000000000000019564838255ae372a00476ebf2b1872f7915a8f8e10ff`) enthalten. Da ein Bitcoin-Block-Hash nicht im Voraus bekannt sein kann, ist er der Beweis, dass die Kette nicht vor diesem Datum aufgesetzt werden konnte. Im Genesis gibt es nur den Gründeranteil (5 % des Angebots, in vier Tranchen gesperrt). Genesis-Blockkennung: `77de00a700290cf877dc798a5bba9d225243d8595ed7edf9f6741c2556203b47`.

## Quellen

[1] S. Nakamoto, *Bitcoin: A Peer-to-Peer Electronic Cash System*, 2008.
[2] RFC 6962 / RFC 9162, *Certificate Transparency* (Merkle-Baum und Prüfpfade).
[3] RFC 9106, *Argon2 Memory-Hard Function*.
[4] *OpenTimestamps*, Peter Todd, opentimestamps.org.
[5] A. Back, *Hashcash: A Denial of Service Counter-Measure*, 2002.
[6] BIP-39, *Mnemonic code for generating deterministic keys*.
[7] SLIP-0010, *Universal private key derivation from master private key*.
[8] BIP-350, *Bech32m*; RFC 8032, *Ed25519*; RFC 8439 / XChaCha20-Poly1305.
[9] C. Decker, R. Wattenhofer, *Information Propagation in the Bitcoin Network*, 2013.
[10] I. Eyal, E. G. Sirer, *Majority is not Enough: Bitcoin Mining is Vulnerable*, 2014.
[11] J. Garay, A. Kiayias, N. Leonardos, *The Bitcoin Backbone Protocol: Analysis and Applications*, 2015.
[12] M. Rosenfeld, *Analysis of Hashrate-Based Double Spending*, 2014.
