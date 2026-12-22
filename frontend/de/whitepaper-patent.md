# patent coin: whitepaper

**Fuli** · fikrimdir.com · Version 1.0 · 21. Dezember 2026

**Zusammenfassung.** patent (Symbol **PATENT**) ist die zweite Münze des **Ideen**-Netzwerks: die Einheit für Ideen der Klasse **Erfindung**. Das Urheberrecht entsteht von selbst, ist reichlich vorhanden und frei umlauffähig; ein Patent ähnelt dagegen einem befristeten Privileg, das eine Anmeldung verlangt und gegen Offenlegung gewährt wird. PATENT ist deshalb eine Einheit für **Gebühr und Frist**: Das Schreiben einer Idee der Klasse Erfindung **verbrennt 1 PATENT**, und der Eintrag trägt eine **Fristmarke** von 20 Jahren. Das Angebot ist wie bei telif **unbegrenzt** (Tail-Emission), aber im Maßstab ein Zehntel. Dieses Dokument legt die Regeln mit Gleichungen, Sätzen und Diagrammen dar. PATENT und telif sind nur Einheitennamen; **die Kette bietet weder eine rechtliche Patenteintragung noch ein Urheberrecht**, sie führt einen Nachweis über eingetragenes Eigentum und Zeit. Zu telif siehe das [Whitepaper der Münze telif](whitepaper-telif.html), zum gesamten Netzwerk das [Protokolldokument](whitepaper.html).

## 1. telif und patent: warum zwei Münzen

| | **telif** (Werk) | **patent** (Erfindung) |
|---|---|---|
| Entsprechung im Recht | entsteht von selbst mit dem Werk | erfordert Prüfung und Eintragung durch eine Behörde |
| Dauer | Leben + 70 Jahre | $\approx 20$ Jahre |
| Gegenstand | Text, Musik, Bild, Ton, Code | technische Lösung, Verfahren, Gerät |
| Rolle in der Kette | freies Geld: Gebühren und Zahlung | **Anmeldegebühr** und Fristmarke |
| Angebot | unbegrenzt, Belohnung 47.500 → 100 | unbegrenzt, Belohnung 4.750 → 10 |
| Umtausch | **keiner** (kein Tausch zwischen beiden) | **keiner** |

Die Kette selbst ist keine Institution; sie kann weder „Neuheit“ noch „erfinderische Tätigkeit“ prüfen. Die Aufgabe der Patentmünze ist daher keine rechtliche Eintragung, sondern ein **wirtschaftlicher und zeitlicher Nachweis**: das Eintragungsdatum (Priorität), eine Gebühr und eine Fristmarke.

## 2. Notation

| Symbol | Bedeutung | Wert |
|---|---|---|
| $N$ | Halbierungsintervall | $210\,000$ Blöcke |
| $S_P$ | erste patent-Belohnung | $4\,750$ PATENT |
| $T_P$ | Tail-Belohnung (Untergrenze) | $10$ PATENT |
| $F_P$ | Gründeranteil (Genesis) | $105\,000\,000$ PATENT |
| $\beta$ | Anmeldegebühr | $1$ PATENT / Erfindung |
| $L$ | Fristmarke | $1\,051\,200$ Blöcke ($20$ Jahre) |
| $f(t)$ | Schreibrate für Erfindungen | Erfindungen / Block |

## 3. Werterhaltung je Asset (lineare Algebra)

Jede Ausgabe trägt eine **Asset-Kennung**: $a=0$ telif, $a=1$ patent. Sind die Eingabewerte des Assets $a$ in einer Transaktion $x_a$ und die Ausgabewerte $y_a$, so gilt:

$$\mathbf{1}^{\top}x_0 = \mathbf{1}^{\top}y_0+\varphi,\qquad \mathbf{1}^{\top}x_1 = \mathbf{1}^{\top}y_1 + \beta\,n_{\text{buluş}} .$$

Hier ist $\varphi\ge 0$ die telif-Gebühr und $n_{\text{buluş}}$ die Zahl neuer **Erfindungs**-Ideen in der Transaktion. In Matrixform, mit $z=(x_0;-y_0;\,x_1;-y_1)$ und der Asset-Selektormatrix

$$M=\begin{pmatrix}\mathbf{1}^{\top} & \mathbf{1}^{\top}&0&0\\ 0&0&\mathbf{1}^{\top}&\mathbf{1}^{\top}\end{pmatrix},\qquad M\,z=\begin{pmatrix}\varphi\\ \beta\,n_{\text{buluş}}\end{pmatrix}.$$

Die beiden Zeilen der Gleichung sind voneinander unabhängig; das heißt, die **Saldenvektoren der beiden Assets trennen sich linear**.

**Satz 1 (Nichtkonvertierbarkeit).** Keine gültige Transaktion wandelt telif in patent um (oder umgekehrt); patent entsteht nur durch Blockbelohnungen (und den Genesis-Anteil) und verschwindet nur durch Erfindungsgebühren.

*Beweis.* Da die Zeilen unabhängig sind, gilt $\mathbf{1}^\top y_1=\mathbf{1}^\top x_1-\beta n_{\text{buluş}}\le\mathbf{1}^\top x_1$. Eine Transaktion kann die patent-Summe also nur verringern (Verbrennung). Die telif-Eingabe $x_0$ kann die patent-Ausgabe $y_1$ nicht speisen, weil $y_1$ nur aus $x_1$ stammen kann. ∎

Folglich bildet sich das Preisverhältnis von patent und telif frei; die Kette erzwingt keinen festen Kurs zwischen beiden, der Umtausch findet an der Börse statt.

## 4. Emission

Die patent-Belohnung beträgt genau ein Zehntel der telif-Belohnung und folgt derselben Halbierung:

$$R_P(h)\;=\;\max\!\Bigl(\Bigl\lfloor \dfrac{S_P}{2^{\lfloor h/N\rfloor}}\Bigr\rfloor,\ T_P\Bigr),\qquad \dfrac{R_P(h)}{R_T(h)}=\dfrac{1}{10}.$$

In jedem Block erhält der Miner zwei Belohnungen zugleich: eine telif-Ausgabe und eine patent-Ausgabe (die Coinbase hat zwei Ausgaben).

> *Abbildung: PATENT-Blockbelohnung. Sie halbiert sich alle 210.000 Blöcke (≈ 4 Jahre) und bleibt, sobald die Untergrenze (T) erreicht ist, für immer konstant.*

**Satz 2 (kumulative Ausgabe).** Für $h\ge 9N$ beträgt die insgesamt als Blockbelohnung ausgegebene Menge

$$E_P(h)\;=\;N S_P\,(2-2^{-8})\;+\;(h-9N)\,T_P\;\approx\;1{,}991\ \text{milyar}\;+\;(h-9N)\cdot 10 .$$

*Beweis.* Die ersten neun Perioden bilden eine geometrische Reihe, $\sum_{k=0}^{8}2^{-k}=2-2^{-8}$. Danach sind die Schritte konstant $T_P$. ∎

Im Genesis beträgt der Gründeranteil $F_P=105$ Millionen PATENT (ein Zehntel des telif-Anteils), in denselben vier Tranchen gesperrt: Tranche $k$ öffnet sich bei Höhe $h\ge 52\,500\,k$. Das Gesamtangebot ist $S_P(h)=F_P+E_P(h)-\mathcal{B}(h)$, wobei $\mathcal{B}$ die insgesamt verbrannten Gebühren sind.

## 5. Nettoangebot: Ausgabe und Verbrennung

Ist $f(h)$ die Zahl der pro Block geschriebenen Erfindungen, so lautet die Nettoänderung des Angebots in der Näherung kontinuierlicher Zeit

$$\dfrac{dS_P}{dh}\;=\;R_P(h)\;-\;\beta\,f(h).$$

Die **Schwelle**, ab der das Nettoangebot schrumpft:

$$f^{\ast}(h)\;=\;\dfrac{R_P(h)}{\beta}\ \Longrightarrow\ f^{\ast}\big|_{h<N}=4750,\qquad f^{\ast}\big|_{h\ge 9N}=10\ \ \text{buluş/blok}\ (\approx 1440\ \text{buluş/gün}).$$

> *Abbildung: Schwelle, ab der die Nettomenge schrumpft (deflationär). Enthält ein Block mehr als f*(h) Erfindungen, übersteigt das Verbrennen in diesem Block die Ausgabe. In der Tail-Phase beträgt die Schwelle nur 10 Erfindungen pro Block.*

In der Tail-Phase beträgt die jährliche Nettoänderung $\Delta S_P/\text{Jahr}=52\,560\,\bigl(T_P-\beta f\bigr)$. Nimmt man die weltweite Patentanmeldungsrate ($\approx 9\,300$ Erfindungen/Tag, rund $64{,}6$ Erfindungen/Block), sinkt das Angebot um $\approx 2{,}9$ Millionen pro Jahr; das sind $0{,}14\,\%$ eines Angebots von $\approx 2{,}1$ Milliarden: **leichte Deflation**. Bei intensiver Nutzung schrumpft das patent-Angebot also, bei geringer Nutzung wächst es langsam.

> *Abbildung: Nettoänderung der PATENT-Menge in der Tail-Phase. Werden mehr als 1.440 Erfindungen pro Tag eingetragen, übersteigt das Verbrennen die Ausgabe und die Menge schrumpft (bei der weltweiten Anmeldungsrate ≈ 2,9 Millionen pro Jahr, rund 0,14 % der Menge).*

**Folgerung 1.** Das Angebot hat keine feste Obergrenze: Die Blockbelohnung $T_P>0$ wird für immer geprägt. Bei intensiver Nutzung ($f>f^{\ast}$) schrumpft das Nettoangebot, kann aber nicht unter null fallen, weil nur vorhandenes PATENT verbrannt werden kann (wer kein Guthaben zum Verbrennen hat, kann die Erfindungsgebühr nicht zahlen). Bei geringer Nutzung ($f<f^{\ast}$) wächst das Angebot langsam.

## 6. Anmeldegebühr und Priorität

Die Entscheidung einer Erfinderin oder eines Erfinders, eine Idee einzutragen, lässt sich mit einem einfachen Erwartungsmodell beschreiben. Sei $v$ der erwartete Wert aus dem Prioritätsdatum des Eintrags (der Beleg „das habe ich zuerst eingetragen“ im Streitfall), $p_\beta$ der Wert eines PATENT und $c$ die übrigen Kosten des Eintrags (telif-Gebühr, Vorbereitung). Der Eintrag erfolgt nur, wenn

$$v\;>\;\beta\,p_\beta+c .$$

Daraus folgt: **Steigt der patent-Preis**, werden nur wertvollere Erfindungen eingetragen; sinkt er, vermehren sich billige Einträge. Die Gebühr ist ein natürlicher Spamfilter, der sich mit dem Preis anpasst (das patent-Gegenstück zur Hashcash-/Gebührenlogik bei telif).

**Satz 3 (Prioritätsreihenfolge).** Von zwei Einträgen mit derselben Verpflichtung ($C=\mathrm{SHA}\text{-}256(\text{salt}\,\Vert\,\text{metin})$) ist der auf der Kette **zuerst** bestätigte derjenige, der in der lexikographischen Ordnung $(h,\text{sıra})$ kleiner ist; diese Ordnung ist strikt (keine Gleichheit).

*Beweis.* Die Position jeder Transaktion im Block und die Höhe des Blocks sind eindeutig; das Paar $(h,i)$ ist auf der Kette total geordnet. Zwei verschiedene Einträge mit derselben Verpflichtung können nicht dasselbe $(h,i)$ teilen. ∎

Der Bitcoin-Anker (alle 36 Blöcke) bindet diese Reihenfolge an die Zeit von Bitcoin; die Priorität bleibt also auch gegenüber einem Angreifer beweisbar, der die Kette nachträglich neu schreibt.

## 7. Fristmarke

Wurde eine Idee der Klasse Erfindung bei Höhe $h_0$ geschrieben, so liegt ihre **Fristmarke** bei Höhe $h_0+L$ ($L=20\cdot 52\,560=1\,051\,200$ Blöcke). Die Restfrist ist

$$\rho(h)\;=\;\max\bigl(0,\ h_0+L-h\bigr)\ \text{blok}.$$

> *Abbildung: Laufzeitmarke eines Erfindungseintrags. Nach 20 Jahren (1.051.200 Blöcke) erscheint der Eintrag im Explorer als „abgelaufen“; das ist nur eine Markierung, keine gesetzliche Schutzfrist.*

Das ist eine **Marke**: Der Konsens löscht den Eintrag nicht und verhindert keine Übertragung; der Explorer zeigt lediglich „Fristmarke abgelaufen“. **Es ist keine gesetzliche Patentschutzdauer.**

## 8. Offenlegung und Neuheit: ein wichtiger Hinweis

Für alle, die eine echte Patentanmeldung erwägen, ist dieser Punkt entscheidend: Das öffentliche Schreiben (PUBLIC) der Erfindung kann als **öffentliche Offenlegung** gelten und in vielen Ländern die für ein Patent geforderte „Neuheit“ zerstören. Deshalb gibt es zwei Modi:

- **PRIVATE (Standard):** Der Text wird verschlüsselt; auf der Kette bleiben nur die Verpflichtung $C=\mathrm{SHA}\text{-}256(\text{salt}\Vert\text{metin})$ und ein Zeitstempel. Die Verpflichtung ist **verbergend** (mit dem Salt) und **bindend**: Ein anderer Text kann später nicht dasselbe $C$ ergeben (Kollisionsresistenz von SHA-256).
- **PUBLIC:** Der Text wird für alle lesbar geschrieben; der Prioritätsnachweis ist am stärksten, aber die Offenlegung ist erfolgt.

Fazit: Wer ein Patent erwägt, schreibt die Erfindung **PRIVATE**, reicht die rechtliche Anmeldung ein und öffnet sie erst danach, wenn gewünscht, mit REVEAL. Dieser Hinweis steht in der Wallet neben der Erfindungsoption.

## 9. Sicherheit und Quantencomputer

PATENT wird **auf derselben Kette, im selben Block und durch dasselbe PoW** geschützt wie telif; die Analyse von Double-Spend, Schwierigkeit und ASERT ist mit den Abschnitten 5 und 6 des [telif-Dokuments](whitepaper-telif.html) identisch. Gegen Quantencomputer: Auf der PoW-Seite bringt Grover nur eine Quadratwurzel-Beschleunigung; auf der Signaturseite kann Ed25519 durch Shor gebrochen werden, daher hat jede Ausgabe ein Feld für das **Signaturschema**, und ein quantenresistentes Schema kann später einfach durch eine zusätzliche Regel eingeführt werden. Die Ausgabe hat außerdem ein Feld **Asset-Kennung**; eine dritte Einheit kann künftig hinzukommen.

## 10. Konstanten

| Konstante | Wert |
|---|---|
| Asset-Kennung | 0 telif, 1 patent |
| Anfangsbelohnung | 4.750 PATENT/Block, halbiert sich alle 210.000 Blöcke |
| Tail-Belohnung | 10 PATENT/Block, für immer |
| Gründeranteil | 105 Millionen PATENT, 4 Tranchen, öffnen bei Block 52.500·$k$ |
| Anmeldegebühr | 1 PATENT (verbrannt) je Erfindungsidee |
| Fristmarke | 1.051.200 Blöcke (20 Jahre), nur Marke |
| Transaktionsgebühr | in telif zu zahlen (keine Gebühr in PATENT) |

## 11. Ehrliche Grenzen

- **Es ist keine rechtliche Patenteintragung.** Die Kette kann weder Neuheit noch erfinderische Tätigkeit prüfen; sie führt nur einen Nachweis über eingetragenes Eigentum und Zeit. Für ein echtes Patent muss man sich gesondert an die zuständige Behörde wenden.
- **PUBLIC zu schreiben ist Offenlegung** und kann die Neuheit zerstören; verwenden Sie für Erfindungen PRIVATE.
- **Die Fristmarke ist keine gesetzliche Schutzdauer.**
- **Wert ist nicht garantiert.** Den Wert von PATENT bestimmt der Markt. Ohne Nutzung gibt es auch keine Verbrennung, und patent bleibt eine nur langsam wachsende Einheit.
- **Zwei Münzen teilen die Aufmerksamkeit.** telif ist die Haupteinheit der Kette; patent gewinnt nur Bedeutung, wenn Erfindungseinträge tatsächlich genutzt werden.
