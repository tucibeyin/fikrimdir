# patent coin: whitepaper

**Fuli** · fikrimdir.com · Version 1.0 · 21 December 2026

**Abstract.** patent (symbol **PATENT**) is the second coin of the **idea** network: the unit for ideas of the **invention** class. Copyright arises automatically and is abundant and freely circulating; a patent is closer to a term-limited privilege that requires an application and is granted in exchange for disclosure. PATENT is therefore a **fee-and-term** unit: writing an invention-class idea **burns 1 PATENT** and the record carries a 20-year **term marker**. Its supply is **unlimited** like telif's (tail emission) but at one tenth of the scale. This document states the rules with equations, theorems and charts. PATENT and telif are only unit names; **the chain does not offer legal patent registration or copyright**, it keeps a record of registered ownership and time. For telif see the [telif coin whitepaper](whitepaper-telif.html), for the whole network the [protocol document](whitepaper.html).

## 1. Telif and patent: why two coins

| | **telif** (work) | **patent** (invention) |
|---|---|---|
| Legal counterpart | arises automatically with the work | requires examination and registration by an office |
| Term | life + 70 years | $\approx 20$ years |
| Subject | text, music, image, audio, code | technical solution, method, device |
| Role on the chain | free money: fees and payments | **filing fee** and term marker |
| Supply | unlimited, reward 47,500 → 100 | unlimited, reward 4,750 → 10 |
| Conversion | **none** (no swap between them) | **none** |

The chain itself is not an institution; it cannot examine "novelty" or "inventive step". The function of the patent coin is therefore not a legal registration but an **economic and temporal record**: the record date (priority), a fee and a term marker.

## 2. Notation

| Symbol | Meaning | Value |
|---|---|---|
| $N$ | halving interval | $210\,000$ blocks |
| $S_P$ | initial patent reward | $4\,750$ PATENT |
| $T_P$ | tail (floor) reward | $10$ PATENT |
| $F_P$ | founder share (genesis) | $105\,000\,000$ PATENT |
| $\beta$ | filing fee | $1$ PATENT / invention |
| $L$ | term marker | $1\,051\,200$ blocks ($20$ years) |
| $f(t)$ | invention writing rate | inventions / block |

## 3. Per-asset conservation of value (linear algebra)

Every output carries an **asset id**: $a=0$ telif, $a=1$ patent. If the input values of asset $a$ in a transaction are $x_a$ and the output values $y_a$:

$$\mathbf{1}^{\top}x_0 = \mathbf{1}^{\top}y_0+\varphi,\qquad \mathbf{1}^{\top}x_1 = \mathbf{1}^{\top}y_1 + \beta\,n_{\text{buluş}} .$$

Here $\varphi\ge 0$ is the telif fee and $n_{\text{buluş}}$ is the number of new **invention** ideas in the transaction. In matrix form, with $z=(x_0;-y_0;\,x_1;-y_1)$ and the asset selector matrix

$$M=\begin{pmatrix}\mathbf{1}^{\top} & \mathbf{1}^{\top}&0&0\\ 0&0&\mathbf{1}^{\top}&\mathbf{1}^{\top}\end{pmatrix},\qquad M\,z=\begin{pmatrix}\varphi\\ \beta\,n_{\text{buluş}}\end{pmatrix}.$$

The two rows of the equation are independent; that is, the **balance vectors of the two assets separate linearly**.

**Theorem 1 (non-convertibility).** No valid transaction converts telif into patent (or the reverse); patent arises only from block rewards (and the genesis share) and disappears only through invention fees.

*Proof.* Since the rows are independent, $\mathbf{1}^\top y_1=\mathbf{1}^\top x_1-\beta n_{\text{buluş}}\le\mathbf{1}^\top x_1$. A transaction can therefore only decrease the patent total (burn). The telif input $x_0$ cannot feed the patent output $y_1$, because $y_1$ can only come from $x_1$. ∎

Consequently the price ratio of patent and telif forms freely; the chain imposes no fixed rate between the two, and conversion happens on an exchange.

## 4. Emission

The patent reward is exactly one tenth of the telif reward and follows the same halving:

$$R_P(h)\;=\;\max\!\Bigl(\Bigl\lfloor \dfrac{S_P}{2^{\lfloor h/N\rfloor}}\Bigr\rfloor,\ T_P\Bigr),\qquad \dfrac{R_P(h)}{R_T(h)}=\dfrac{1}{10}.$$

In every block the miner receives two rewards at once: a telif output and a patent output (the coinbase has two outputs).

> *Figure: PATENT block reward. It halves every 210,000 blocks (≈ 4 years) and, once it reaches the floor (T), stays constant forever.*

**Theorem 2 (cumulative issuance).** For $h\ge 9N$ the total issued as block rewards is

$$E_P(h)\;=\;N S_P\,(2-2^{-8})\;+\;(h-9N)\,T_P\;\approx\;1{,}991\ \text{milyar}\;+\;(h-9N)\cdot 10 .$$

*Proof.* The first nine periods form a geometric series, $\sum_{k=0}^{8}2^{-k}=2-2^{-8}$. After that, the steps are constant at $T_P$. ∎

At genesis the founder share is $F_P=105$ million PATENT (one tenth of the telif share), locked in the same four tranches: tranche $k$ opens at height $h\ge 52\,500\,k$. The total supply is $S_P(h)=F_P+E_P(h)-\mathcal{B}(h)$, where $\mathcal{B}$ is the total burned fees.

## 5. Net supply: issuance and burn

If $f(h)$ is the number of inventions written per block, then in the continuous-time approximation the net change in supply is

$$\dfrac{dS_P}{dh}\;=\;R_P(h)\;-\;\beta\,f(h).$$

The **threshold** at which net supply shrinks:

$$f^{\ast}(h)\;=\;\dfrac{R_P(h)}{\beta}\ \Longrightarrow\ f^{\ast}\big|_{h<N}=4750,\qquad f^{\ast}\big|_{h\ge 9N}=10\ \ \text{buluş/blok}\ (\approx 1440\ \text{buluş/gün}).$$

> *Figure: the threshold at which net supply shrinks (deflationary). If a block contains more than f*(h) inventions, burning exceeds issuance in that block. In the tail period the threshold is only 10 inventions per block.*

In the tail period the annual net change is $\Delta S_P/\text{year}=52\,560\,\bigl(T_P-\beta f\bigr)$. Taking the world patent filing rate ($\approx 9\,300$ inventions/day, about $64{,}6$ inventions/block), supply falls by $\approx 2{,}9$ million a year; that is $0{,}14\,\%$ of a supply of $\approx 2{,}1$ billion: **mild deflation**. In other words, under heavy use the patent supply shrinks, and under light use it grows slowly.

> *Figure: net change in PATENT supply in the tail period. If more than 1,440 inventions are written per day, burning exceeds issuance and supply shrinks (at the world's patent filing rate, ≈ 2.9 million per year, about 0.14% of supply).*

**Corollary 1.** The supply has no fixed upper limit: the block reward $T_P>0$ is minted forever. Under heavy use ($f>f^{\ast}$) the net supply shrinks but cannot fall below zero, because burning is only possible from PATENT already held (nobody without a balance to burn can pay the invention fee). Under light use ($f<f^{\ast}$) the supply grows slowly.

## 6. Filing fee and priority

An inventor's decision to record an idea can be written with a simple expectation model. Let $v$ be the expected value from the record's priority date (the proof "I recorded this first" in a dispute), $p_\beta$ the value of one PATENT, and $c$ the other cost of the record (telif fee, preparation). The record is made only if

$$v\;>\;\beta\,p_\beta+c .$$

Hence **as the patent price rises** only more valuable inventions are recorded; when the price falls, cheap records multiply. The fee is a natural spam filter that adjusts with the price (the patent counterpart of hashcash/fee logic in telif).

**Theorem 3 (priority order).** Of two records carrying the same commitment ($C=\mathrm{SHA}\text{-}256(\text{salt}\,\Vert\,\text{metin})$), the one confirmed **first** on the chain is the one that is smaller in the lexicographic order $(h,\text{sıra})$; this order is strict (no ties).

*Proof.* The position of each transaction in the block and the height of the block are unique; the pair $(h,i)$ is totally ordered on the chain. Two different records with the same commitment cannot share the same $(h,i)$. ∎

The Bitcoin anchor (every 36 blocks) ties this order to Bitcoin's time; that is, priority remains provable even against an attacker who later rewrites the chain.

## 7. Term marker

If an invention-class idea was written at height $h_0$, its **term marker** height is $h_0+L$ ($L=20\cdot 52\,560=1\,051\,200$ blocks). The remaining term is

$$\rho(h)\;=\;\max\bigl(0,\ h_0+L-h\bigr)\ \text{blok}.$$

> *Figure: term marker of an invention record. After 20 years (1,051,200 blocks) the record shows as 'expired' in the explorer; this is only a marker, not a legal protection term.*

This is a **marker**: consensus does not delete the record or prevent transfer; the explorer merely shows "term marker elapsed". **It is not a legal patent protection term.**

## 8. Disclosure and novelty: an important warning

For anyone considering a real patent application the critical point is this: writing your invention publicly (PUBLIC) may count as **public disclosure** and in many countries can destroy the "novelty" required for a patent. There are therefore two modes:

- **PRIVATE (default):** the text is encrypted; only the commitment $C=\mathrm{SHA}\text{-}256(\text{salt}\Vert\text{metin})$ and a timestamp remain on the chain. The commitment is **hiding** (with the salt) and **binding**: a different text cannot later produce the same $C$ (SHA-256 collision resistance).
- **PUBLIC:** the text is written so that everyone can read it; the priority proof is strongest but disclosure has been made.

Conclusion: someone considering a patent writes the invention as **PRIVATE**, files the legal application, and only afterwards, if they wish, opens it with REVEAL. This warning appears in the wallet next to the invention option.

## 9. Security and quantum computers

PATENT is protected **on the same chain, in the same block and by the same PoW** as telif; the double-spend, difficulty and ASERT analysis is identical to Sections 5 and 6 of the [telif document](whitepaper-telif.html). Against quantum computers: on the PoW side Grover gives only a square-root speed-up; on the signature side Ed25519 can be broken by Shor, so every output has a **signature scheme** field and a quantum-resistant scheme can later be introduced simply by adding a rule. The output also has an **asset id** field; a third unit may be added in the future.

## 10. Constants

| Constant | Value |
|---|---|
| Asset id | 0 telif, 1 patent |
| Initial reward | 4,750 PATENT/block, halves every 210,000 blocks |
| Tail reward | 10 PATENT/block, forever |
| Founder share | 105 million PATENT, 4 tranches, open at block 52,500·$k$ |
| Filing fee | 1 PATENT (burned) per invention idea |
| Term marker | 1,051,200 blocks (20 years), marker only |
| Transaction fee | paid in telif (no fees in PATENT) |

## 11. Honest limits

- **It is not a legal patent registration.** The chain cannot examine novelty or inventive step; it only keeps a record of registered ownership and time. For a real patent you must apply separately to the relevant office.
- **Writing PUBLIC is disclosure** and can destroy novelty; use PRIVATE for inventions.
- **The term marker is not a legal protection term.**
- **Value is not guaranteed.** The market determines the value of PATENT. Without use there is no burn, and patent remains a slowly growing unit.
- **Two coins divide attention.** Telif is the main unit of the chain; patent gains meaning only if invention records are actually used.
