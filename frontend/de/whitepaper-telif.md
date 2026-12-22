# telif coin: whitepaper

**Fuli** · fikrimdir.com · Version 1.0 · 21. Dezember 2026

**Zusammenfassung.** telif (Kürzel **TELIF**) ist die frei zirkulierende Einheit des **Ideen**-Netzwerks: Transaktionsgebühr, Minerbelohnung und Zahlungsmittel beim Kauf und Verkauf von Ideen. Die Menge ist **unbegrenzt**: Die Blockbelohnung halbiert sich alle 210.000 Blöcke und bleibt, sobald sie 100 TELIF erreicht, für immer konstant (Tail-Emission). Dieses Dokument gibt alle Regeln der Einheit mit Gleichungen, Sätzen und Diagrammen an: Werterhaltung mit linearer Algebra, die Menge mit Reihen und Grenzwerten, die Schwierigkeitsanpassung mit einer Differenzengleichung, die Sicherheit mit Wahrscheinlichkeit. telif und patent sind nur Einheitennamen; **die Chain bietet keine gesetzliche Urheberrechts- oder Patenteintragung**, sie führt einen Nachweis von Eigentum und Zeitpunkt. Zum zweiten Coin siehe das [patent-Coin-Whitepaper](whitepaper-patent.html), zum gesamten Netzwerk das [Protokolldokument](whitepaper.html).

## 1. Notation

| Symbol | Bedeutung | Wert |
|---|---|---|
| $h$ | Blockhöhe | $0,1,2,\dots$ |
| $N$ | Halbierungsintervall | $210\,000$ Blöcke ($\approx 4$ Jahre) |
| $S_0$ | anfängliche Blockbelohnung | $47\,500$ TELIF |
| $T$ | Tail-Belohnung (Untergrenze) | $100$ TELIF |
| $F_0$ | Gründeranteil (Genesis) | $1\,050\,000\,000$ TELIF, in 4 Tranchen gesperrt |
| $u$ | Einheit | $1\ \text{TELIF}=10^8$ Einheiten |
| $\Delta$ | Ziel-Blockzeit | $600$ s |
| $b_y$ | Blöcke pro Jahr | $\approx 52\,560$ |

## 2. Output-Modell und Werterhaltung

Der Zustand der Chain ist die Menge der nicht ausgegebenen Outputs (UTXO). Eine Transaktion bezeichnet ihre $m$ Input-Werte mit $x\in\mathbb{N}^{m}$ und ihre $n$ Output-Werte mit $y\in\mathbb{N}^{n}$. Der Zustandsübergang lautet

$$U_{h+1} = \bigl(U_h \setminus I\bigr)\ \cup\ O,$$

wobei $I$ die ausgegebenen und $O$ die erzeugten Outputs sind. Eine gültige Transaktion in telif erfüllt eine **lineare Ungleichung**:

$$\mathbf{1}^{\top}x \;=\; \mathbf{1}^{\top}y \;+\; \varphi,\qquad \varphi\ \ge\ 0,$$

das heißt, die Summe der Inputs ist gleich oder größer als die Summe der Outputs; die Differenz $\varphi$ ist die **Gebühr** und geht an den Miner, der den Block findet. Für einen Block $B$ ist die Gebührensumme $\Phi_B=\sum_{t\in B}\varphi_t$.

**Satz 1 (Mengenerhaltung).** Für die Gesamtmenge telif $S(h)$ bei Höhe $h$ gilt

$$S(h)\;=\;F_0+\sum_{j=1}^{h}R(j).$$

*Beweis.* In jeder gewöhnlichen Transaktion gilt $\mathbf{1}^\top y=\mathbf{1}^\top x-\varphi$, und die Gebühr fließt im selben Block als $R(h)+\Phi_B$ in die Coinbase zurück; Gebühren wechseln nur den Besitzer. Die Gesamtmenge wächst allein um den frischen Anteil $R(h)$ der Coinbase. Im Genesis-Block gibt es nur $F_0$. Das Ergebnis folgt per Induktion. ∎

Die Form der linearen Algebra: Schreiben wir die Transaktion als Vektor $z=(x;\,-y)\in\mathbb{Z}^{m+n}$, lautet die Bedingung $\mathbf{1}^{\top}z=\varphi\ge 0$. Gebührenfreie Tausche ($\varphi=0$) liegen in der Hyperebene $\mathbf{1}^{\top}z=0$; gebührenpflichtige Transaktionen im Halbraum auf einer Seite davon. Wert zu erzeugen ($\mathbf{1}^{\top}z<0$) ist in keiner gewöhnlichen Transaktion möglich.

## 3. Ausgabe: Halbierung und Tail

Die Blockbelohnung ist eine stückweise Funktion:

$$R(h)\;=\;\max\!\Bigl(\Bigl\lfloor \dfrac{S_0}{2^{\lfloor h/N\rfloor}}\Bigr\rfloor,\ T\Bigr).$$

Da $S_0/2^{8}=185{,}5>T>S_0/2^{9}=92{,}8$ gilt, greift die Untergrenze ab der **9. Halbierungsperiode** ($h\ge 9N\approx 36$ Jahre).

> *Abbildung: TELIF-Blockbelohnung. Sie halbiert sich alle 210.000 Blöcke (≈ 4 Jahre) und bleibt, sobald die Untergrenze (T) erreicht ist, für immer konstant.*

**Satz 2 (kumulierte Ausgabe).** Für $h\ge 9N$ beträgt die insgesamt als Blockbelohnung ausgegebene Menge

$$E(h)\;=\;\underbrace{N S_0\sum_{k=0}^{8}2^{-k}}_{N S_0\,(2-2^{-8})\ \approx\ 19{,}91\ \text{milyar}}\ +\ (h-9N)\,T .$$

*Beweis.* Die ersten neun Perioden bilden eine endliche geometrische Reihe: $\sum_{k=0}^{8}2^{-k}=2-2^{-8}$. Jeder spätere Block prägt genau $T$. Ganzzahliges Abschneiden und die Tatsache, dass die Belohnung des Genesis-Blocks nicht geprägt wird, verkleinern $E$ nur. ∎

**Folgerung 1 (unbegrenzte Menge).** $S(h)=F_0+E(h)\to\infty$ und $S(h)\sim T\,h$ ist linear; das Wachstum ist jedoch **langsam**:

$$\lim_{h\to\infty}\dfrac{S(h)}{T\,h}=1,\qquad \dfrac{dS}{dh}=T\ \ (h\ge 9N).$$

> *Abbildung: TELIF-Gesamtmenge. In den ersten 36 Jahren werden ≈ 19,9 Milliarden als Blockbelohnung ausgegeben; danach wächst die Menge linear und sehr langsam, eine feste Obergrenze gibt es nicht.*

### 3.1 Inflation

Das relative Mengenwachstum pro Block ist $\iota(h)=R(h)/S(h)$; die Jahresrate ist $\iota_y\approx b_y\,R/S$. In der Tail-Phase gilt in der Näherung kontinuierlicher Zeit $S(t)\approx S_{36}+T\,b_y\,(t-t_{36})$, also

$$\iota_y(t)\;=\;\dfrac{\dot S}{S}\;=\;\dfrac{T\,b_y}{S_{36}+T\,b_y\,(t-t_{36})}\ \xrightarrow[t\to\infty]{}\ 0,\qquad \iota_y(t)\sim\dfrac{1}{t}.$$

Im Jahr 36 ist $\iota_y\approx 5{,}256\cdot10^{6}/2{,}096\cdot10^{10}\approx 0{,}025\,\%$; die Menge ist also unbegrenzt, die Inflation geht jedoch hyperbolisch gegen null.

> *Abbildung: jährliche Inflation von TELIF. Sie sinkt mit jeder Halbierung rasch; in der Tail-Phase beginnt sie bei 0,03 % pro Jahr und nähert sich null.*

### 3.2 Der Gründeranteil als Quote

Der Gründeranteil ist ein fester **Betrag**, keine Quote. Seine Quote ist $\theta(h)=F_0/S(h)$:

| Zeitpunkt | Gesamtmenge | Gründerquote $\theta$ |
|---|---|---|
| ≈ Jahr 36 nach Genesis | 20,96 Mrd. | 5,01 % |
| Jahr 100 | 21,30 Mrd. | 4,93 % |
| Jahr 1000 | ≈ 26,0 Mrd. | 4,03 % |

Mit der Zeit gilt $\theta(t)\to 0$: Der Anteil bleibt fest, die Menge wächst. Die Sperre ist eine Stufenfunktion: Tranche $k\in\{1,2,3,4\}$ ist ab Höhe $h\ge 52\,500\,k$ ausgebbar; der freigegebene Betrag ist

$$V(h)\;=\;\dfrac{F_0}{4}\,\min\!\bigl(\lfloor h/52\,500\rfloor,\ 4\bigr).$$

## 4. Miner-Ökonomie (Modell)

Die Hashrate eines Miners sei $H_i$, die des Netzwerks insgesamt $H=\sum_i H_i$ und der Anteil des Miners $\alpha=H_i/H$. Jeder Block fällt unabhängig mit der Wahrscheinlichkeit $\alpha$ an diesen Miner; das erwartete Tageseinkommen ist

$$G_i\;=\;\alpha\cdot\dfrac{86400}{\Delta}\cdot\bigl(R+\bar\Phi\bigr)\cdot P,$$

wobei $P$ der telif-Preis und $\bar\Phi$ die durchschnittliche Gebühr in einem Block ist. Sind die Kosten pro Hash pro Sekunde $c$, betragen die Tageskosten $C_i=H_i\,c\cdot 86400$. Bei Nullgewinn (Gleichgewicht bei freiem Marktzutritt) gilt

$$H^{\ast}\;=\;\dfrac{(R+\bar\Phi)\,P}{\Delta\,c}.$$

Das tägliche **Sicherheitsbudget** ist $B=144\,(R+\bar\Phi)\,P$. In der Tail-Phase gilt, da die Belohnung $T=100$ konstant bleibt, $B\ge 14\,400\,P$ pro Tag; die Sicherheit ist also proportional zum Preis, **fällt aber nie auf null**. Bei Bitcoin bleibt die Sicherheit, wenn die Belohnung gegen null geht, allein den Gebühren überlassen; bei telif löst die Tail-Belohnung dieses Problem strukturell.

## 5. Schwierigkeit und Lebendigkeit

### 5.1 Der Poisson-Prozess

Bei Ziel $\tau_{\text{hedef}}$ und Gesamt-Hash $H$ ist die Erfolgswahrscheinlichkeit eines Versuchs $p=\tau_{\text{hedef}}/2^{256}$; das Finden von Blöcken ist ein Poisson-Prozess, und das Blockintervall ist exponentialverteilt:

$$f(t)\;=\;\dfrac{1}{\Delta}\,e^{-t/\Delta},\qquad \mathbb{E}[t]=\Delta=600\ \text{sn},\quad \mathrm{Var}[t]=\Delta^{2}.$$

Der PoW ist **Argon2id** ($t=1$, $m=16$ MiB, $p=1$): Da er speicherintensiv ist, ist der Vorteil von Spezialhardware begrenzt.

### 5.2 Anpassung in jedem Block mit ASERT

Ab Block 2 wird das Ziel des nächsten Blocks anhand des absoluten Zeitplans berechnet:

$$\tau(h)\;=\;\tau(A)\cdot 2^{\,[(t_p-t_{a}^{-})\;-\;\Delta\,(h_p-h_A+1)]\,/\,\tau_{1/2}},\qquad \tau_{1/2}=14\,400\ \text{sn (4 saat)}.$$

Dabei ist $A$ der Ankerblock, $t_p,h_p$ sind Zeit und Höhe des Elternblocks und $t_a^{-}$ ist die Zeit des Elternblocks des Ankers. Die Rechnung erfolgt in ganzzahliger Festkommaarithmetik; der gebrochene Teil von $2^x$ wird mit einem Polynom dritten Grades bestimmt, der relative Fehler beträgt $<0{,}013\,\%$.

**Satz 3 (Zeitplan-Invarianz).** Liegen alle Blöcke exakt im Zeitplan ($t_p-t_a^{-}=\Delta\,(h_p-h_A+1)$), ist das Ziel gleich dem des Ankers; liegt der Zeitplan um $\tau_{1/2}$ zurück, ist das Ziel doppelt so leicht, liegt er voraus, halb so leicht. *Beweis:* Ist der Exponent $0$, ist der Faktor $1$; ist er $\pm1$, ist der Faktor $2^{\pm1}$. ∎

**Satz 4 (Stabilität).** Der Rückstand gegenüber dem Zeitplan sei $L_n=t_n-\Delta n$. Bei konstanter Hashleistung beträgt die mittlere Blockzeit $\Delta\,2^{-(L_n-L^\ast)/\tau_{1/2}}$, also

$$\mathbb{E}\bigl[L_{n+1}-L_n\mid L_n\bigr]\;=\;\Delta\bigl(2^{-(L_n-L^\ast)/\tau_{1/2}}-1\bigr)\ \approx\ -\dfrac{\Delta\ln 2}{\tau_{1/2}}\,(L_n-L^\ast).$$

Dies ist eine **Differenzengleichung** erster Ordnung; der stabile Rückkopplungskoeffizient ist $\lambda=1-\Delta\ln2/\tau_{1/2}\approx 0{,}97$, die Zeitkonstante beträgt $\approx 35$ Blöcke ($\approx 6$ Stunden). Fällt die Hashleistung um den Faktor $k$, werden die Blöcke langsamer, bis der Zeitplan um $\tau_{1/2}\log_2 k$ zurückgefallen ist: Für $k=10$ sind das $\approx 13$ Stunden.

> *Abbildung: Fällt die Hashleistung plötzlich auf ein Viertel, erleichtert ASERT das Ziel mit jedem Block exponentiell; die Blockzeit kehrt in etwa einem Tag zum Ziel zurück.*

Die Halbwertszeit ist ein Kompromiss: Wird sie lang gewählt, sinken der Hebel des Zeitstempels und das Rauschen, aber die Erholung eines kleinen Netzwerks nach dem Verlust von Minern verlangsamt sich.

## 6. Sicherheit: Doppelausgabe

Die Wahrscheinlichkeit, dass das ehrliche Netzwerk einen Block findet, sei $p$, die des Angreifers $q$ ($p+q=1$). Die Wahrscheinlichkeit, dass ein Angreifer, der $z$ Blöcke zurückliegt, aufholt (Ruin des Spielers):

$$P_{\text{yakala}}(z)\;=\;\Bigl(\dfrac{q}{p}\Bigr)^{z}\quad(q<p),\qquad =1\quad(q\ge p).$$

Wird der Fortschritt des Angreifers, während das ehrliche Netzwerk $z$ Blöcke findet, als Poisson-Variable mit Mittelwert $\lambda=z\,q/p$ angesetzt (Nakamoto), beträgt die Erfolgswahrscheinlichkeit

$$P(z,q)\;=\;1-\sum_{k=0}^{z}\dfrac{\lambda^{k}e^{-\lambda}}{k!}\Bigl(1-\bigl(\tfrac{q}{p}\bigr)^{z-k}\Bigr).$$

> *Abbildung: Nakamotos Berechnung (Satz). Mit wachsendem Anteil q an der Hashleistung steigt die für Sicherheit nötige Zahl der Bestätigungen z rasch an.*

Für $q=0{,}1$ beträgt die Wahrscheinlichkeit bei $z=6$ Bestätigungen $\approx 2{,}4\cdot10^{-4}$ (deckt sich mit Nakamotos Tabelle). Bei großen Beträgen muss man mehr als 100 Bestätigungen abwarten. Solange das Netzwerk klein ist (wenige Miner), ist diese Wahrscheinlichkeit eine **optimistische** Schätzung: Dass ein Miner die Mehrheit erlangt, ist ein realistisches Risiko. Deshalb **verankert** die Chain ihren Zustand alle 36 Blöcke in Bitcoin (OpenTimestamps), und die Reorganisationstiefe ist standardmäßig auf 144 Blöcke begrenzt.

## 7. Gebühr, Spam und Hashcash

Damit es nicht billig ist, das Register mit Müll zu füllen, verlangt eine Transaktion entweder **Hashcash** (ein Präfix von $b=20$–$24$ Bit in SHA-256, erwartet $2^{b}$ Hashes) oder eine **Gebühr** ($\varphi\ge \mu\cdot\text{bayt}$, $\mu=1$ Einheit/Byte). Über 64 KiB reicht Hashcash nicht, eine Gebühr ist Pflicht. Die lebenslange Aufzeichnungsgebühr einer vollen 12-MB-Idee beträgt

$$12\cdot10^{6}\ \text{tane}\;=\;0{,}12\ \text{TELIF}.$$

Die Zahl gebührenfreier (nur Hashcash-)Transaktionen pro Block ist $\le 32$: Ohne Kontingent könnte ein Angreifer Blöcke mit kostenlosen Transaktionen füllen.

## 8. Quantencomputer

Auf der PoW-Seite: Der Grover-Algorithmus braucht für eine Hash-Suche $\approx 2^{b/2}$ statt $2^{b}$ Schritte (Quadratwurzel-Beschleunigung); beim sequenziellen, speicherintensiven Argon2id ist seine Anwendung teuer und wird durch Anpassung der Schwierigkeit aufgefangen. Auf der Signaturseite: Ed25519 kann mit dem **Shor**-Algorithmus gebrochen werden; deshalb hat jeder Output ein Feld für das **Signaturverfahren** (heute ist nur Ed25519 gültig), und ein quantenresistentes Verfahren kann später einfach durch Hinzufügen einer Regel eingeführt werden.

## 9. Konstanten

| Konstante | Wert |
|---|---|
| Netzwerkname | fikir (5 Byte) |
| Blockzeit | 600 s, ASERT-Halbwertszeit 4 Stunden |
| Header / maximaler Blockkörper | 92 Byte / 16 MiB |
| PoW | Argon2id ($t=1$, 16 MiB, $p=1$) |
| Belohnung | 47.500, halbiert sich alle 210.000 Blöcke, konstant bei 100 |
| Reifezeit | 100 Blöcke |
| Kontingent gebührenfreier Transaktionen | 32/Block |
| Gründeranteil | 1,05 Mrd., 4 Tranchen, Freigabe bei Block 52.500·$k$ |
| Bitcoin-Anker | alle 36 Blöcke (OpenTimestamps) |

## 10. Ehrliche Grenzen

- **Der Wert ist nicht garantiert.** Den Wert von telif bestimmt der Markt; das Protokoll vertraut keinem Preis (auch nicht dem Dollar) und gibt kein Wertversprechen ab.
- **Eine unbegrenzte Menge** schwächt das Knappheitsversprechen; im Gegenzug geht das Sicherheitsbudget nie zur Neige, und die Inflation geht hyperbolisch gegen null.
- **Es ist keine gesetzliche Urheberrechts- oder Patenteintragung.** Die Chain führt einen Nachweis von Eigentum und Zeitpunkt.
- **PoW ist in einem kleinen Netzwerk schwach.** Die Wahrscheinlichkeiten in Abschnitt 6 beruhen auf der Annahme, dass die Mehrheit ehrlich ist.
