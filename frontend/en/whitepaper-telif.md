# telif coin: whitepaper

**Fuli** · fikrimdir.com · Version 1.0 · 21 December 2026

**Abstract.** telif (ticker **TELIF**) is the freely circulating unit of the **idea** network: the transaction fee, the miner reward and the means of payment when ideas are bought and sold. Its supply is **unlimited**: the block reward halves every 210,000 blocks and, once it reaches 100 TELIF, stays constant forever (tail emission). This document gives all the rules of the unit with equations, theorems and charts: value conservation with linear algebra, supply with series and limits, difficulty adjustment with a difference equation, and security with probability. telif and patent are only unit names; **the chain offers no legal copyright or patent registration**, it keeps a record of ownership and time. For the second coin see the [patent coin whitepaper](whitepaper-patent.html), and for the whole network the [protocol document](whitepaper.html).

## 1. Notation

| Symbol | Meaning | Value |
|---|---|---|
| $h$ | block height | $0,1,2,\dots$ |
| $N$ | halving interval | $210\,000$ blocks ($\approx 4$ years) |
| $S_0$ | initial block reward | $47\,500$ TELIF |
| $T$ | tail (floor) reward | $100$ TELIF |
| $F_0$ | founder allocation (genesis) | $1\,050\,000\,000$ TELIF, locked in 4 tranches |
| $u$ | unit | $1\ \text{TELIF}=10^8$ units |
| $\Delta$ | target block time | $600$ s |
| $b_y$ | blocks per year | $\approx 52\,560$ |

## 2. Output model and value conservation

The state of the chain is the set of unspent outputs (UTXO). A transaction denotes its $m$ input values by $x\in\mathbb{N}^{m}$ and its $n$ output values by $y\in\mathbb{N}^{n}$. The state transition is

$$U_{h+1} = \bigl(U_h \setminus I\bigr)\ \cup\ O,$$

where $I$ are the spent and $O$ the produced outputs. A valid transaction in telif satisfies a **linear inequality**:

$$\mathbf{1}^{\top}x \;=\; \mathbf{1}^{\top}y \;+\; \varphi,\qquad \varphi\ \ge\ 0,$$

that is, the sum of the inputs equals or exceeds the sum of the outputs; the difference $\varphi$ is the **fee** and goes to the miner who finds the block. For a block $B$ the sum of fees is $\Phi_B=\sum_{t\in B}\varphi_t$.

**Theorem 1 (supply conservation).** For the total telif $S(h)$ at height $h$,

$$S(h)\;=\;F_0+\sum_{j=1}^{h}R(j).$$

*Proof.* In every ordinary transaction $\mathbf{1}^\top y=\mathbf{1}^\top x-\varphi$, and the fee returns to the coinbase in the same block as $R(h)+\Phi_B$; fees merely change hands. The total grows only by the fresh $R(h)$ part of the coinbase. At genesis there is only $F_0$. The result follows by induction. ∎

The linear-algebra form of this: if we write the transaction as the vector $z=(x;\,-y)\in\mathbb{Z}^{m+n}$, the condition becomes $\mathbf{1}^{\top}z=\varphi\ge 0$. Fee-free exchanges ($\varphi=0$) lie on the hyperplane $\mathbf{1}^{\top}z=0$; fee-paying transactions lie in the half-space on one side of it. Creating value ($\mathbf{1}^{\top}z<0$) is impossible in any ordinary transaction.

## 3. Issuance: halving and the tail

The block reward is a piecewise function:

$$R(h)\;=\;\max\!\Bigl(\Bigl\lfloor \dfrac{S_0}{2^{\lfloor h/N\rfloor}}\Bigr\rfloor,\ T\Bigr).$$

Since $S_0/2^{8}=185{,}5>T>S_0/2^{9}=92{,}8$, the floor is in force from the **9th halving period** on ($h\ge 9N\approx 36$ years).

> *Figure: TELIF block reward. It halves every 210,000 blocks (≈ 4 years) and, once it reaches the floor (T), stays constant forever.*

**Theorem 2 (cumulative issuance).** For $h\ge 9N$ the total issued as block rewards is

$$E(h)\;=\;\underbrace{N S_0\sum_{k=0}^{8}2^{-k}}_{N S_0\,(2-2^{-8})\ \approx\ 19{,}91\ \text{milyar}}\ +\ (h-9N)\,T .$$

*Proof.* The first nine periods form a finite geometric series: $\sum_{k=0}^{8}2^{-k}=2-2^{-8}$. Every later block mints exactly $T$. Integer truncation and the fact that the genesis block's reward is not minted only make $E$ smaller. ∎

**Corollary 1 (unbounded supply).** $S(h)=F_0+E(h)\to\infty$ and $S(h)\sim T\,h$ is linear; but its growth is **slow**:

$$\lim_{h\to\infty}\dfrac{S(h)}{T\,h}=1,\qquad \dfrac{dS}{dh}=T\ \ (h\ge 9N).$$

> *Figure: total TELIF supply. About 19.9 billion are issued as block rewards in the first 36 years; afterwards supply grows linearly and very slowly, and there is no fixed cap.*

### 3.1 Inflation

The relative supply growth per block is $\iota(h)=R(h)/S(h)$; the annual rate is $\iota_y\approx b_y\,R/S$. In the tail period, with the continuous-time approximation $S(t)\approx S_{36}+T\,b_y\,(t-t_{36})$,

$$\iota_y(t)\;=\;\dfrac{\dot S}{S}\;=\;\dfrac{T\,b_y}{S_{36}+T\,b_y\,(t-t_{36})}\ \xrightarrow[t\to\infty]{}\ 0,\qquad \iota_y(t)\sim\dfrac{1}{t}.$$

In year 36, $\iota_y\approx 5{,}256\cdot10^{6}/2{,}096\cdot10^{10}\approx 0{,}025\,\%$; that is, even though supply is unbounded, inflation goes to zero hyperbolically.

> *Figure: annual inflation of TELIF. It falls quickly with each halving; in the tail-reward period it starts at 0.03% per year and approaches zero.*

### 3.2 The founder allocation as a share

The founder allocation is a fixed **amount**, not a ratio. Its ratio is $\theta(h)=F_0/S(h)$:

| Time | Total supply | Founder share $\theta$ |
|---|---|---|
| ≈ year 36 after genesis | 20.96 bn | 5.01 % |
| year 100 | 21.30 bn | 4.93 % |
| year 1000 | ≈ 26.0 bn | 4.03 % |

Over time $\theta(t)\to 0$: the allocation stays fixed while supply grows. The lock is a step function: tranche $k\in\{1,2,3,4\}$ becomes spendable at height $h\ge 52\,500\,k$; the unlocked amount is

$$V(h)\;=\;\dfrac{F_0}{4}\,\min\!\bigl(\lfloor h/52\,500\rfloor,\ 4\bigr).$$

## 4. Miner economics (model)

Let a miner's hash rate be $H_i$, the network's total $H=\sum_i H_i$, and the miner's share $\alpha=H_i/H$. Each block falls to this miner independently with probability $\alpha$; the expected daily income is

$$G_i\;=\;\alpha\cdot\dfrac{86400}{\Delta}\cdot\bigl(R+\bar\Phi\bigr)\cdot P,$$

where $P$ is the price of telif and $\bar\Phi$ the average fee in a block. If $c$ is the cost per hash per second, the daily cost is $C_i=H_i\,c\cdot 86400$. At zero profit (equilibrium under free entry)

$$H^{\ast}\;=\;\dfrac{(R+\bar\Phi)\,P}{\Delta\,c}.$$

The daily **security budget** is $B=144\,(R+\bar\Phi)\,P$. In the tail period, because the reward $T=100$ stays constant, $B\ge 14\,400\,P$ per day; so security is proportional to the price but **never falls to zero**. In Bitcoin, when the reward goes to zero security is left to fees alone; in telif the tail reward solves this problem structurally.

## 5. Difficulty and liveness

### 5.1 The Poisson process

With target $\tau_{\text{hedef}}$ and total hash $H$, the success probability of one attempt is $p=\tau_{\text{hedef}}/2^{256}$; finding blocks is a Poisson process and the block interval is exponentially distributed:

$$f(t)\;=\;\dfrac{1}{\Delta}\,e^{-t/\Delta},\qquad \mathbb{E}[t]=\Delta=600\ \text{sn},\quad \mathrm{Var}[t]=\Delta^{2}.$$

The PoW is **Argon2id** ($t=1$, $m=16$ MiB, $p=1$): because it is memory-hard, the advantage of special hardware is limited.

### 5.2 Adjustment every block with ASERT

From block 2 onward, the target of the next block is computed against the absolute schedule:

$$\tau(h)\;=\;\tau(A)\cdot 2^{\,[(t_p-t_{a}^{-})\;-\;\Delta\,(h_p-h_A+1)]\,/\,\tau_{1/2}},\qquad \tau_{1/2}=14\,400\ \text{sn (4 saat)}.$$

Here $A$ is the anchor block, $t_p,h_p$ are the parent's time and height, and $t_a^{-}$ is the time of the anchor's parent. The computation is integer fixed-point; the fractional part of $2^x$ is found with a cubic polynomial, with relative error $<0{,}013\,\%$.

**Theorem 3 (schedule invariance).** If all blocks are exactly on schedule ($t_p-t_a^{-}=\Delta\,(h_p-h_A+1)$) the target equals the anchor's; if the schedule has fallen $\tau_{1/2}$ behind, the target is twice as easy, and if ahead, half as easy. *Proof:* when the exponent is $0$ the factor is $1$, and when it is $\pm1$ the factor is $2^{\pm1}$. ∎

**Theorem 4 (stability).** Let the lag behind the schedule be $L_n=t_n-\Delta n$. At constant hash power the mean block time is $\Delta\,2^{-(L_n-L^\ast)/\tau_{1/2}}$, so

$$\mathbb{E}\bigl[L_{n+1}-L_n\mid L_n\bigr]\;=\;\Delta\bigl(2^{-(L_n-L^\ast)/\tau_{1/2}}-1\bigr)\ \approx\ -\dfrac{\Delta\ln 2}{\tau_{1/2}}\,(L_n-L^\ast).$$

This is a first-order **difference equation**; the stable feedback coefficient is $\lambda=1-\Delta\ln2/\tau_{1/2}\approx 0{,}97$, and the time constant is $\approx 35$ blocks ($\approx 6$ hours). If hash power falls by a factor $k$, blocks slow down until the schedule has fallen back by $\tau_{1/2}\log_2 k$: for $k=10$ that is $\approx 13$ hours.

> *Figure: when hash power suddenly falls to a quarter, ASERT eases the target exponentially with every block; the block time returns to the target in about a day.*

The half-life is a compromise: if chosen long, the timestamp leverage and the noise shrink, but recovery of a small network from the loss of miners slows down.

## 6. Security: double spending

Let the honest network's probability of finding a block be $p$ and the attacker's $q$ ($p+q=1$). The probability that an attacker who is $z$ blocks behind catches up (gambler's ruin):

$$P_{\text{yakala}}(z)\;=\;\Bigl(\dfrac{q}{p}\Bigr)^{z}\quad(q<p),\qquad =1\quad(q\ge p).$$

If the attacker's progress while the honest network finds $z$ blocks is taken as a Poisson variable with mean $\lambda=z\,q/p$ (Nakamoto), the success probability is

$$P(z,q)\;=\;1-\sum_{k=0}^{z}\dfrac{\lambda^{k}e^{-\lambda}}{k!}\Bigl(1-\bigl(\tfrac{q}{p}\bigr)^{z-k}\Bigr).$$

> *Figure: Nakamoto's calculation (Theorem). As the attacker's share q of the hash power grows, the number of confirmations z needed for safety rises quickly.*

For $q=0{,}1$ the probability at $z=6$ confirmations is $\approx 2{,}4\cdot10^{-4}$ (consistent with Nakamoto's table). For large amounts one must wait for more than 100 confirmations. As long as the network is small (few miners), this probability is an **optimistic** estimate: a single miner obtaining the majority is a realistic risk. For this reason the chain **anchors** its state into Bitcoin every 36 blocks (OpenTimestamps), and the reorganization depth is limited to 144 blocks by default.

## 7. Fee, spam and hashcash

So that filling the ledger with junk is not cheap, a transaction requires either **hashcash** (a $b=20$–$24$ bit prefix in SHA-256, expected $2^{b}$ hashes) or a **fee** ($\varphi\ge \mu\cdot\text{bayt}$, $\mu=1$ unit/byte). Above 64 KiB hashcash is not enough and a fee is mandatory. The lifetime recording cost of a full 12 MB idea is

$$12\cdot10^{6}\ \text{tane}\;=\;0{,}12\ \text{TELIF}.$$

The number of fee-free (hashcash-only) transactions per block is $\le 32$: without a quota an attacker could fill blocks with free transactions.

## 8. Quantum computers

On the PoW side: Grover's algorithm needs $\approx 2^{b/2}$ steps instead of $2^{b}$ for a hash search (a square-root speedup); it is expensive to apply to the sequential, memory-hard Argon2id and is closed by adjusting the difficulty. On the signature side: Ed25519 can be broken by **Shor's** algorithm; this is why every output has a **signature scheme** field (today only Ed25519 is valid), and a quantum-resistant scheme can later be introduced simply by adding a rule.

## 9. Constants

| Constant | Value |
|---|---|
| Network name | fikir (5 bytes) |
| Block time | 600 s, ASERT half-life 4 hours |
| Header / maximum block body | 92 bytes / 16 MiB |
| PoW | Argon2id ($t=1$, 16 MiB, $p=1$) |
| Reward | 47,500, halves every 210,000 blocks, constant at 100 |
| Maturity | 100 blocks |
| Fee-free transaction quota | 32/block |
| Founder allocation | 1.05 billion, 4 tranches, unlocking at block 52,500·$k$ |
| Bitcoin anchor | every 36 blocks (OpenTimestamps) |

## 10. Honest limits

- **Value is not guaranteed.** The market determines the value of telif; the protocol trusts no price (the dollar included) and makes no promise of value.
- **Unlimited supply** weakens the promise of scarcity; in return the security budget never runs out and inflation goes to zero hyperbolically.
- **It is not a legal copyright or patent registration.** The chain keeps a record of ownership and time.
- **PoW is weak in a small network.** The probabilities in Section 6 rely on the assumption that the majority is honest.
