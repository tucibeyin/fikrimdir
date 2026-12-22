# fikrimdir: A Peer-to-Peer Ledger for Ideas

**Fuli** · fikrimdir.com · Draft 0.6 · 20 December 2026

---

## Abstract

For a moment, the way a person expresses an idea is text, image and sound: a poem, the words and melody of a song, a photograph with a few sentences that accompany it, a drawing, the description of an invention. These bit strings (text, one page of image, a short sound) complete one another to form meaning; the image and the sound are optional and may be left empty. We want to write this expression **itself** into the digital world, without depending on any institution or authority, in a form that can still be shown years later. To do so we propose a peer-to-peer ledger with no central writer, in which the idea (at most 10 KiB of text, an image of up to 12 MiB or a clip of about one minute, and 1 MiB of audio) is written into a chain protected by proof of work. The record can be transferred and sold together with the telif output that carries it. An idea is written **private** (encrypted; only its owner opens it) or **public**; a private record can later be disclosed, irreversibly. The ledger's headers are stamped into Bitcoin daily, so the time of a record can be verified independently. The protocol and its rules are documented.

---

## 1. Introduction

Humanity has always expressed its ideas with something: a word, a melody, a picture, a drawing, a recipe. In the digital age all of these share one property: **they are bits**. The momentary expression of an idea in a person consists of a **text** (a poem, a song lyric, an explanation, the description of an invention) and the **one-page image** that accompanies it (a photograph, a drawing, a diagram) and a **short sound** (a melody, a reading, a recording). They complete each other: a photograph from the real world becomes a whole meaning with a few sentences describing it; a poem is completed by its recitation. If the image and sound are not needed they can be left empty; text alone is also an idea.

One day we may want to show this expression, together with when it was made and in whose hands. Today's routes fall into three groups, and each has a weak point.

- **Institutional records** (notary, registry office, platform): the record depends on the institution's existence, good faith and the lifetime of its archive. The institution can close, make mistakes, come under pressure, shut off access; both approving and refusing are in its hands.
- **Records in our own hands** (file date, e-mail, cloud document): the date is a statement by the owner or the service and can be changed afterwards.
- **Timestamp services that stamp only a hash:** they prove time well, but the content lives somewhere else. If it is lost, a meaningless digest is all that remains; there is also no transfer or privacy management.

Bitcoin [1] removed the trusted third party from the transfer of money: nobody's permission is needed, nobody's approval is awaited, the rule is the same for everyone. We apply the same method to the simplest form of an idea: **an idea is a bit string consisting of a text, a page of image and a short sound.** If we write this string into a shared ledger, content, ownership and time live in one place under one rule; because the ledger belongs to nobody, the record remains even if the institution that started it closes.

The contributions of this document are:

1. **The idea itself is in the ledger**, not just its digest: text, image and sound are inside the transaction, permanent.
2. **Private or public writing and later disclosure:** a private record stays encrypted; its owner can disclose it at any time, letting everyone verify that the content was written *on that day*.
3. **Transfer and atomic sale:** an idea changes hands with the output that carries it; idea and payment happen in the same transaction, with no intermediary.
4. **Bitcoin anchor and portable proof bundle:** the weakness of a small network is remedied by binding the ledger to Bitcoin daily; a record is verified independently with a single file.

Like Bitcoin, the system relies on no authority and needs no authority's recognition: a record can be verified by anyone who satisfies the rules. Our limit is also clear: the ledger proves *when a content was first written* into the ledger and which key owns it; it does not identify who first thought of the idea. The value of the telif coin is not guaranteed. These limits are detailed in §12. The protocol and its rules are documented.

The rest of the document has two parts. **Part I** (§2–§12) describes the protocol: idea outputs, blocks, proof of work, network and incentive (§2–§5), privacy and transfer (§6–§7), the Bitcoin anchor and proof bundle (§8–§9), spam, cost and keys (§10–§11), the threat model and limits (§12). **Part II** (§13–§22) models and proves the same protocol mathematically: the state model and invariants, the proof-of-work process, difficulty adjustment and liveness, the supply schedule, double-spend probability, the security reduction of the anchor, privacy, atomic swap and storage economics. A reader who is only curious about the protocol needs Part I. The parameters are for the launch version (protocol version 2).

## 2. Idea outputs

**Name and symbols.** The name of the network is **idea** (fikir); the chain's native coin is **telif**, with exchange symbol **TELIF**. What people imagine, think and express (text, image, sound) is written into the idea network, stays recorded under its owner's key, and changes hands with the telif coin. The network has **two coins**: telif (symbol TELIF; the freely circulating unit of work-type ideas, transaction fee and payment) and **patent** (symbol PATENT; the unit of invention-type ideas). Writing an invention-type idea **burns a filing fee of 1 PATENT** and the record carries a 20-year **term marker** (a marker only; not a legal protection term). Someone considering a real patent application should not write the invention publicly (PUBLIC): public disclosure can destroy novelty; a PRIVATE record leaves only a commitment and a timestamp. This is a **digital record of ownership and time**; it does not replace a legal copyright or patent registration (§12).

Like Bitcoin, the chain's native coin **telif** is a chain of **outputs** (UTXO): every transaction spends earlier outputs and creates new ones. The difference is that every output carries **value + owner + an optional idea record**.

```
output = { value, owner (Ed25519 public key), [idea record] }
```

An idea record is of four kinds (UPDATE is disabled):

| Kind | Meaning |
|---|---|
| **NEW** | Writes a new idea for the first time. The content (note + text + image + audio) is inside the transaction. |
| **KEEP** | The idea continues unchanged. Used when the output changes hands (transfer). |
| **UPDATE** | **Disabled.** It is the operation of writing a new version of an idea; any transaction containing UPDATE is invalid from genesis. |
| **REVEAL** | Opens a private idea to everyone (see §6). |

On first writing an idea is given an identity that never changes:

```
idea_id = SHA-256("FKM-FIKIR-1" ‖ transaction_id ‖ output_index)
```

**Immutability: an idea is written once and stays.** Written content cannot be changed or overwritten with a new version. Whoever wants to correct or extend an idea writes a new idea and refers to the old one (`refs`); the time of the two records is protected separately. The reason is simple: the reader, the buyer and whoever looks at a record in a dispute should not have to ask "which version is this?". In a record only the owner and (for PRIVATE) the disclosure status can change; the content does not.

**Idea conservation:** every idea in the inputs must continue in exactly one place in the outputs. An idea cannot be destroyed, cannot be split in two, and the same identity cannot be created a second time. Thus the owner of an idea is always single and undisputed: the owner of the output that carries it.

**Limits.** An idea consists of at most three parts: plain text ≤ **10 KiB** (UTF-8; a full A4 page, tightly written), audio ≤ **1 MiB** (about one minute of good-quality sound) and an image field ≤ **12 MiB** (a single image or a clip of about one minute of 1080p); public note ≤ 512 bytes. Text cannot be empty; image and audio can. These limits are deliberate: they carry the momentary expression of an idea (word, sound and image). Larger works (a book, a source-code tree, a feature film) stay where they are; what is written in the ledger is their **summary and presentation page**.

**References.** An idea may **refer** to at most 16 other ideas that already exist on the chain (`refs`). Thus ideas combine: a film, a series, a short film, a portrait, a commercial idea can itself be a composition of many ideas. You need not own the referenced idea; a reference is a link and does not give ownership. A reference that is duplicated, refers to itself or to an idea not on the chain is invalid.

**Counter.** Every idea has a **counter** kept on the chain: it is 0 when the idea is newly written; by rule it increases by one at every transfer and disclosure. Nobody can change the counter by hand. (Viewing or listening to an idea is not written to the chain; these are events the ledger cannot know.)

At the wallet level the image field can carry, instead of a single image, a **clip of about one minute** (WebM; AV1/VP9). One minute of 1080p takes about 11 MB with AV1. Thus an idea can be written as **text, image (or frame sequence) and sound**, in a wholeness close to the way a person perceives the world. The chain does not look at what the image, clip and sound are; it only limits their lengths. **Audio**: at the wallet level **Opus** in an Ogg container (an open standard, RFC 6716) and, as the most primitive format, **WAV** are accepted. The format and resolution recommendation (1080p, WebP/AV1, metadata stripped) belongs to the wallet; this prevents the ledger from being affected by the security flaws of an image-decoding library. A typical idea with full media takes about 12 MB.

## 3. The timestamp ledger: blocks

To order the outputs and prevent double spending we use Bitcoin's solution: transactions are gathered into **blocks**, every block is bound to the identity of the previous one, and the block header carries the Merkle root of the transactions [2].

```
header (92 bytes): version | height | previous_block | merkle_root | time | difficulty | nonce
block_id = SHA-256(header)
```

The Merkle tree of transactions is in the RFC 6962/9162 form: leaves and nodes take different prefixes, and a lone remaining node is not duplicated. This makes it possible to show that a transaction is in a block with an audit path of only a few hundred bytes (§9).

A block body is at most 16 MiB; the target block time is 10 minutes. Difficulty is adjusted in every block with ASERT (against an absolute schedule, half-life 4 hours; details in §16.5): if the network suddenly shrinks the target gradually eases by itself, if it grows it hardens; a miner cannot permanently lower difficulty with timestamps (the forward limit for timestamps is 2 hours). Only the first two blocks (until the ASERT anchor exists) use the initial target.

**Hardening rules (from genesis).** From block 2 the difficulty is adjusted in every block with **ASERT** (the 144-block window and the stall rule are dropped; §16.5), at most 32 transactions in a block may pay no fee (§10), and the output owner must be a valid Ed25519 key without small order. The rules apply from the start of the chain; there is no separate fork.

## 4. Proof of work

A block is valid if the **Argon2id** [3] digest of its header is below the difficulty target:

$$\mathrm{Argon2id}\bigl(\text{başlık};\ \text{tuz}=\texttt{fikrimdir-pow-v1},\ t=1,\ m=16\ \text{MiB},\ p=1\bigr)\ \le\ \text{hedef}$$

Argon2id is a memory-hard function: every attempt needs 16 MiB of memory. We chose this deliberately: the aim is a network where ordinary computer owners, and not just a few owners of specialised hardware, can mine. The parameters are intentionally light (an attempt ≈ 50 ms); we do not load the ledger's security on these parameters alone but complete it with a second layer (§8, the Bitcoin anchor). The launch difficulty is ≈ 63,000 attempts per block and is hard-coded.

The best chain is the one with the most cumulative work. As an additional **policy** on these nodes, a reorganisation (reorg) deeper than 144 blocks is rejected; this is not a consensus rule but a self-protection setting of your own node.

## 5. Network and incentive

The network works in a way similar to Bitcoin's:

1. New transactions are broadcast to all nodes.
2. Each miner gathers valid transactions into a block and searches for proof of work.
3. Whoever finds one broadcasts the block; nodes accept a block only if all its transactions are valid.
4. Nodes confirm the block they accepted by moving on to look for the next block on top of it.

Nobody is the "owner" of the network. fikrimdir.com begins merely as the network's first seed node, first miner, web wallet and explorer; anyone can run their own node, wallet and miner.

**Incentive.** The first transaction of every block (the coinbase) mints new telif for the miner: **47,500 TELIF**, halving every 210,000 blocks (≈ 4 years). The reward halves until it falls to **100 TELIF** (9th halving, ≈ 36 years) and then **stays fixed forever at 100 TELIF/block** (tail emission): the miner reward never ends, and the chain's security does not depend on fees. The supply has no fixed upper limit; in the first 36 years ≈ 19.91 billion are issued as block rewards, after that ≈ 5.3 million a year are added (annual inflation starting at 0.03 % and approaching zero). **1.05 billion (≈ 5 %) is the founder share.** The founder share is written openly in the genesis block, belongs to a single address and is **locked** in four equal tranches: each tranche becomes spendable at blocks 52,500, 105,000, 157,500 and 210,000 (about once a year). There is no other coin in genesis. Rewards are spendable after 100 blocks. The miner also receives the transactions' fees. The market determines the value of telif; the protocol trusts no price (the dollar included) and makes no promise of value.

## 6. Privacy, commitment and disclosure

Every idea version is written in one of two modes.

**PUBLIC.** The text is written in the clear, and everyone reads it. `content_digest = SHA-256(text)`.

**PRIVATE (default).** The text is encrypted with a random content key `K` using **XChaCha20-Poly1305**. On the chain there are only the encrypted bytes, a **commitment** and `K` wrapped to its owner:

```
commitment      = SHA-256("FKM-COMMIT-1" ‖ salt ‖ text)
encrypted_content = nonce ‖ XChaCha20-Poly1305(K, salt ‖ text)
wrapped_key     = ECIES-like(K, owner's X25519 key)   # 104 bytes
```

Image and audio are encrypted with separate keys derived from `K`. Because the wrapped key also sits inside the output, **the owner of an idea reaches the whole idea with only the recovery phrase** (24 words), without needing any server or file.

**Public note.** Optional, ≤ 512 bytes, open even in PRIVATE: it lets you tell a recipient "this is a draft paper, its category is this" without opening the content.

**REVEAL.** The owner can open a private idea to everyone, **irreversibly**. The transaction writes `K` and the salt to the chain; nodes verify that the `commitment` and the encrypted content agree. This makes the following workflow possible: write an idea privately, so that its date is recorded on the chain; later, when needed (an application, a dispute, a publication), disclose it and let everyone verify that the content was written *on that day*.

**Honest limit.** For PRIVATE content, nodes cannot themselves verify that the commitment agrees with the encrypted text (they do not know the key); this verification happens at REVEAL time. Before buying a private idea, a buyer checks the commitment with their wallet.

## 7. Transfer and atomic exchange

The transfer of an idea is the spending of the output that carries it to a new owner. For a PRIVATE idea the transaction re-wraps `K` to the new owner's key; the old owner's wrapped key drops out of the output. An idea is not a scarce thing: the seller continues to know the idea. What is transferred is the **right and priority date recorded on the chain**; beyond that, the parties determine any further meaning among themselves (by contract).

**Atomic exchange.** A transaction can combine inputs of several owners and each owner signs only their own input. The seller's idea output and the buyer's telif outputs are in the same transaction: either all pass or none. The flow has three steps: the buyer prepares an **offer**; the seller builds the transaction and signs the idea input (in PRIVATE, wrapping the key to the buyer); the buyer checks that the transaction conforms to the offer (no overpayment, the idea really comes to them), signs their own inputs and broadcasts. Neither has the seller given the idea unpaid, nor has the buyer paid without receiving the idea. No intermediary or escrow agent is needed.

## 8. The Bitcoin anchor

In a small network proof of work alone is weak: in a network of a few miners, someone who takes the majority can rewrite history. Instead of hiding this we add a second layer of assurance.

**Every 36 blocks** (about every six hours; multiples of 144 are also in this set) the block identity of the ledger is stamped into Bitcoin through **OpenTimestamps** [4]. A 32-byte digest is gathered into a Bitcoin transaction through calendar servers and is fixed in the Bitcoin chain within a few hours. The result is proof that this block (and therefore all previous blocks) **is no later than that Bitcoin block**. The proof is an `.ots` file that anyone who wants to verify it can check independently with their own Bitcoin node; it does not require you to trust us.

This provides two things:

1. **Time:** the timestamp in a block header is a miner's statement (loose, as in Bitcoin). Strong time proof comes from Bitcoin, through the anchored block to which the record is bound.
2. **Resistance to rewriting:** a history that does not contain the anchored block is considered invalid unless it defeats Bitcoin's proof of work. For the history of the ledger up to this point, security is rented from Bitcoin, not from the ledger's own small amount of work.

The anchor is policy, not consensus: it is a firewall, but not a rule that determines the network. In practice the anchors confirmed in Bitcoin are written into a **checkpoint** file; a node rejects a block that contradicts these points, or a reorganisation that would undo a point (even if it carries more work). Thus the anchored history becomes in effect as solid as Bitcoin; blocks after the anchor are still protected only by proof of work.

## 9. Proof bundle and simplified verification

Verifying a record does not require downloading the whole chain. The **proof bundle** is a single JSON file:

- the **raw transaction** that carries the record,
- the **Merkle audit path** showing the transaction is in the block,
- the **block headers** from that block to the nearest anchored block (92 bytes each; at most 144),
- the **Bitcoin stamp** (`.ots`) of the anchored block.

The verifier (which needs neither the network nor us) checks: the transaction really carries this idea; the Merkle path reaches the root of the first header; the headers are linked and each one's Argon2id proof of work satisfies its own target; the digest stamped by the `.ots` file equals the identity of the anchored block. The last step is the confirmation in Bitcoin itself and is done with an independent `ots verify`.

The bundle is a portable **record certificate** in the owner's hands: even if fikrimdir.com closes, as long as the ledger lives on other nodes and the bundle is in your hands, you can prove your record. Light clients follow only the headers: about 5 MB a year.

## 10. Spam and cost

If writing in the ledger is free, the ledger is filled with garbage; if a fee is compulsory, a newcomer who has no telif cannot get in. We balance these two ends like this: a transaction carries **a hashcash [5] proof or a fee**; one is enough.

- **Hashcash:** a small proof of work of 20–24 bits depending on transaction size (a computation of the order of seconds on an ordinary computer); valid only for transactions **up to 64 KiB**. A user with no telif at all can write their first idea with an **input-less "free mint"**. This is the door into the network.
- **Fee:** at least 1 unit per byte ($1\ \text{TELIF}=10^{8}$ units). **Transactions larger than 64 KiB (those containing audio and video) are written only with a fee**; a full 12 MB idea pays ≈ 0.12 TELIF. A transaction that pays a fee need not solve hashcash.
- **Quota:** from block 2, the number of transactions that can enter a block without paying a fee (with hashcash alone) is at most **32** (≈ 2 MiB). Because hashcash is short and cheap, without the quota an attacker could fill blocks with free transactions; transactions that pay a fee are not affected by this quota. The nodes' memory pool also reserves at most a tenth of itself for free transactions and, when full, evicts the transaction with the lowest fee per byte.
- **Adaptive hashcash:** from block 300, the work required of free (hashcash-only) transactions rises with the load over the last 144 blocks: above an average of 8 free transactions per block, every further 288 in the window adds 1 bit, up to +12 bits (in a window at full quota a small transaction costs a few CPU minutes). When the load drops, the extra work returns to zero by itself. Fee-paying transactions are unaffected; there is no content filter.

**Growth.** In the worst case (all blocks completely full) the ledger grows ≈ 0.88 TB a year (≈ 820 GiB) (≈ 2.25 GiB a day; about 190 ideas with full media). The fee per byte and the block limit bound this. This is a deliberate limit: the ledger carries not all the sound and image of the world but **selected ideas**. Transfers (≈ 300 bytes) are cheap. Because pruning damages the permanence of records, archive nodes keep everything; to lighten the burden of running a node, a pruned node type may be added in the future.

## 11. Keys, wallet and recovery

Identity is an **Ed25519** key. The wallet derives keys from a **24-word BIP-39** [6] recovery phrase with SLIP-0010 [7]; an X25519 key for encryption comes from the same key. Addresses have the form `fkm1…` (Bech32m [8], with a checksum).

The wallet runs as WebAssembly in the browser (keys never leave the page) or as a command-line tool; **the server never sees the private key, the recovery phrase or decrypted private content**. Recovery is done from the ledger: the wrapped key of an idea is inside the output; with the 24 words the whole balance and all ideas are found. Whoever loses the words loses access to their idea; there is nobody who can bring it back.

## 12. Threat model and open limits

A ledger should also say clearly which claims it **does not** make.

1. **Priority shows the first to record, not the first to think.** The ledger proves *when a content was first written* in the ledger and which key owns it. Someone who writes the same content after your record cannot gain priority; but someone who heard the idea from you or read it elsewhere can write it here before you do. This is why it is recommended that valuable and as yet unshared ideas be written **private** and recorded before any leak.
2. **It is not tied to an authority and promises nothing from an authority.** Just as Bitcoin is not a state's money, this ledger is not an institution's registration: it needs no authority's approval and promises no authority's approval. What it produces is a **record of ownership and time**; how much weight this carries in a given setting is for that setting to decide.
3. **Permanence cuts both ways.** What is written cannot be deleted. PUBLIC content is open to everyone forever; PRIVATE content is encrypted but, in encrypted form, is in everyone's hands forever. If today's encryption is broken in the future, encrypted records can be opened. For truly long-lived secrets it is safer to write the digest, not the content itself.
4. **Small network risk.** At launch the network starts with a single miner (the founder) and two seed nodes. In this case the ledger's security rests mainly on the Bitcoin anchor (§8); the blocks after the last anchor (at most 36 blocks plus the anchor depth) are weak in terms of proof of work. For important transfers and payments, waiting for 6 confirmations is recommended. As the number of miners grows, this limit loosens.
5. **Time.** Block time is a miner's statement; strong proof comes from the anchored block, which is a daily resolution.
6. **A lost key is a lost idea.** There is no central restore for the recovery phrase.
7. **The value of the network is not guaranteed.** The market determines the value of the telif coin.

---

**Part II: Mathematical model and analysis**

This part **proves** the properties of the protocol described above. The proofs rest on the coded rules of the protocol (Appendix A) and on the explicit assumptions listed in §13; each theorem says which assumption it relies on. Places where a proof is only a sketch or rests on a known result say so. The numerical values were found with computations that can be reproduced with the document.

## 13. Notation, assumptions and the attacker model

**Notation.**

| Symbol | Meaning |
|---|---|
| $H$ | SHA-256 (used with domain separation: $H(\text{etiket}\,\Vert\,\dots)$) |
| $\tau$ | target block time $=600$ s |
| $T$ | block target (decoded from `bits` in the header); valid block: $\mathrm{Argon2id}(\text{başlık})\le T$ |
| $W$ | expected number of attempts (work) for a block, $W = 2^{256}/(T+1)$ |
| $N$, $S_0$ | halving interval $N=210\,000$ blocks; $S_0=47\,500$ TELIF $=47\,500\cdot 10^{8}$ units |
| $q$, $p$ | fractions of computing power of the attacker and of the honest network, $p+q=1$ |
| $\Delta$ | propagation delay of a block through the network |
| $\sigma_n$ | the **state** after processing the first $n$ blocks (§14) |

**Assumptions.** The results below hold under the following assumptions; none is specific to the protocol.

- **(V1) SHA-256 is collision- and preimage-resistant.** Finding a collision needs $\approx 2^{128}$, finding a preimage $\approx 2^{256}$ operations. In the privacy analysis (§19) $H$ is also modelled as a *random oracle*.
- **(V2) Ed25519 signatures are unforgeable under chosen-message attack (EUF-CMA)** [RFC 8032].
- **(V3) XChaCha20-Poly1305 is an AEAD** (IND-CPA confidentiality and ciphertext integrity); a 192-bit random nonce is used.
- **(V4) Argon2id** behaves like a random oracle for proof of work: every attempt is independent, the success probability depends only on the target and the cost of an attempt is constant ($\approx 50$ ms on one core, 16 MiB memory).
- **(V5) Synchrony:** the propagation delay is much smaller than the block time ($\Delta \ll \tau$). This is also the standard assumption of Bitcoin analysis [1][11].
- **(V6) The attacker** has a fraction $q$ of the total computing power, cannot arbitrarily disrupt the network (network time), and cannot break V1–V4; the clocks of honest nodes deviate from true time by at most a few minutes.

**Goal.** Under these assumptions the following are shown: (i) state transitions preserve ideas and value, and a single owner is determined; (ii) the proof-of-work process is a measurable Poisson process and the difficulty adjustment holds it at the target; (iii) even if the network shrinks, the chain advances (liveness); (iv) the probability of an attacker reversing a confirmed record falls exponentially with the number of confirmations; (v) the Bitcoin anchor reduces the security of old history to Bitcoin; (vi) the privacy, commitment and atomic swap claims reduce to cryptographic primitives.

## 14. State model and invariants

**Definition 1 (state).** The state of the ledger is the triple $\sigma = (U, F, h)$:

- $U$: unspent outputs. Every $u \in U$ is named by an *output point* $(\text{işlem\_kimliği},\ \text{sıra})$ and carries $(\text{değer},\ \text{sahip},\ \text{kilit},\ [\text{kayıt}])$.
- $F$: the idea table. For every idea identity $i$ it holds $F(i) = (\text{sahip},\ \text{çıktı noktası},\ \text{mod},\ \text{sayaç},\ \text{açıklandı})$. **The key set of $F$ never shrinks:**

$$\operatorname{dom}F_{n} \subseteq \operatorname{dom}F_{n+1}.$$

- $h$: height.

**Definition 2 (transition).** $\mathrm{Uygula}(\sigma, tx)$ applies a valid transaction to the state: it removes the inputs from $U$, adds the outputs, and updates $F$ according to the idea records. An invalid transaction does not change the state. A block is the application of ordered transactions; the first transaction is the reward transaction (coinbase). The state $\sigma_n$ is **only** a function of the sequence of the first $n$ blocks:

$$\sigma_n \;=\; \mathrm{Uygula}\bigl(\cdots\mathrm{Uygula}(\sigma_0, B_1)\cdots,\ B_n\bigr).$$

Every node that processes the same block sequence finds the same $\sigma_n$ (the rule is deterministic and contains no randomness or local clock).

**Theorem 1 (idea conservation).** In every valid transaction, every idea carried by the inputs continues in **exactly one** of the outputs; an idea cannot be destroyed and cannot be split into two outputs.

*Proof.* By rule every output record marks $\mathrm{claimed}[i]$, and a transaction that marks an idea a second time is rejected with the error "idea in two outputs" (no splitting). At the end of the transaction, if $\mathrm{claimed}[i]$ is not true for any idea in the inputs, the transaction is rejected with the error "idea cannot be destroyed" (no vanishing). Since a valid transaction passes both checks, the set of ideas in the inputs maps one-to-one onto the set of continuing ideas in the outputs. ∎

**Corollary 1 (single owner).** At every moment, the owner of an idea is the owner of the unspent output that carries it, and there is exactly one such output. The only way to transfer an idea is to spend that output; this requires the owner's Ed25519 signature (V2). Hence, under V2, someone who is not the owner cannot transfer, update or disclose the idea without the owner's consent.

**Theorem 2 (identity uniqueness, non-replayability).** An idea identity is created at most once in the history of the chain; the transaction in which it was created cannot be applied again.

*Proof.* The idea identity is derived by

$$i \;=\; H\bigl(\text{“FKM-FIKIR-1”}\,\Vert\,\text{işlem\_kimliği}\,\Vert\,\text{çıktı\_sırası}\bigr).$$

A NEW record is valid only while $i \notin F$ (the "idea already exists" rule), and since the key set of $F$ does not shrink, once $i$ is created it is in $F$ forever. If the same transaction (including the input-less free mint) is applied again it derives the same identity and is rejected. Two different $(\text{işlem},\text{sıra})$ pairs giving the same identity would mean a collision in $H$ (V1: with probability $\approx 2^{-128}$). ∎

*Note.* This theorem says that an input-less mint transaction cannot be replayed and taken back even after its ownership has changed hands (the code has a test that checks this).

**Theorem 3 (counter).** The counter of an idea equals the number of KEEP and REVEAL events that have occurred on that idea on the chain; it is $0$ at NEW and never decreases in any transition. The counter is a deterministic function of the chain; nobody can change it by hand.

*Proof.* The counter is increased only inside $\mathrm{Uygula}$, by $c \leftarrow c+1$ at every spending of the output carrying the idea; there is no other way to write it. Since $\sigma_n$ is only a function of the block sequence (Definition 2), so is the counter. ∎

**Theorem 4 (value conservation).** In every ordinary transaction the sum of input values is not less than the sum of output values; the difference is the miner's fee:

$$\sum_{a\,\in\,\text{girdi}} v_a \;\ge\; \sum_{b\,\in\,\text{çıktı}} v_b,\qquad \varphi \;=\; \sum v_a - \sum v_b \;\ge\; 0 .$$

The value of the reward transaction must be exactly $\text{Ödül}(h) + \Phi_B$ ($\Phi_B$ = the sum of fees in that block). No transaction other than the reward transaction can increase the total spendable value.

*Proof.* Directly from the rule: a fee cannot be negative; for the reward transaction, `ApplyCoinbase` checks that the value is $\text{Ödül}(h)+\Phi_B$, otherwise the block is rejected. ∎

**Corollary 2 (no double spending).** In a valid chain an output is spent at most once; because spending removes the output from $U$, and a transaction that refers to a removed output is rejected with "unknown input". Double spending is possible only *between two different chains*; and that is a question of probability that depends on chain selection (§15, §18), not of the state model.

## 15. The proof-of-work process: a Poisson model

**Definition 3.** An Argon2id attempt is an independent Bernoulli trial (V4) with success probability, for target $T$,

$$\pi \;=\; \frac{T+1}{2^{256}}.$$

$W = 1/\pi$ is the expected number of attempts. On mainnet the initial target is $W_0 = 63\,000$.

**Theorem 5 (block interval is exponential).** If the network's total attempt rate is $R$ (attempts/s), the time to the next block is distributed $\mathrm{Exp}(\mu)$, $\mu = R/W$. The expected time is $W/R$; the number of blocks in an interval $t$ is Poisson with mean $\mu t$.

*Proof.* In a small interval $dt$, $R\,dt$ attempts are made; the probability that none succeeds is

$$(1-\pi)^{R\,dt} \;\longrightarrow\; e^{-\pi R\,dt}$$

(here $\pi \approx 1.6\cdot 10^{-5}$ is very small). Since the attempts are independent and have no history, the waiting time is memoryless; the memoryless continuous distribution is the exponential. The sum of exponential waiting times gives the Poisson counting process. ∎

**Corollary 3.** The tail probability of an interval is

$$P(\text{aralık} > t) \;=\; e^{-\mu t}.$$

At the target ($\mu = 1/\tau$): with a 10-minute mean, $36.8\,\%$ ($e^{-1}$) of block intervals are longer than 10 minutes, $13.5\,\%$ ($e^{-2}$) longer than 20 minutes, and $0.25\,\%$ ($e^{-6}$) longer than 1 hour. This is not a fault of the system but the nature of proof of work.

**Cost.** With $W_0 = 63\,000$ and $\approx 50$ ms per attempt, for a 600 s average the network's total rate must be

$$R \;=\; \frac{W}{\tau} \;=\; \frac{63\,000}{600} \;=\; 105\ \text{deneme/sn}$$

which is $\approx$ **5.25 cores** ($105 \times 0.05$). That is, the launch difficulty has been chosen so that it can be sustained by a few ordinary computers.

**Theorem 6 (orphan rate).** If the propagation delay is $\Delta$, the probability that a block collides with another block and is orphaned is

$$1 - e^{-\Delta/\tau} \;\approx\; \frac{\Delta}{\tau}.$$

*Proof.* A block collides if another block is found within time $\Delta$; by Theorem 5 this probability is $1 - e^{-\Delta/\tau}$. ∎

*Example:* for $\Delta = 2,\,10,\,30$ s the orphan rate is $0.33\,\%$, $1.65\,\%$, $4.9\,\%$. Since proof-of-work verification takes $\approx 50$ ms, verification delay is negligible in this calculation.

## 16. Difficulty adjustment, the stall rule and liveness

*The rules of this section before ASERT (the 144-block window, the stall rule) apply only to blocks 0 and 1, that is, until the ASERT anchor exists; from block 2, §16.5 applies.*

**Difficulty adjustment.** Every 144 blocks ($h \equiv 0 \pmod{144}$) the new target is found as follows. $A$ is the actual time over the window of the previous 144 blocks (the difference between the first and last block timestamps, 143 intervals); $E = 143\cdot 600 = 85\,800$ s is the expected time:

$$T' \;=\; T\cdot\frac{\operatorname{clamp}\!\bigl(A,\ E/4,\ 4E\bigr)}{E}\qquad(\text{genesis hedefini aşamaz}).$$

**Theorem 7 (adjustment, mean).** If the network's rate is constant over a window and clamping is not in effect, the expected block interval in the first window after the adjustment is

$$\tau\cdot\frac{143}{142}\;\approx\;604.2\ \text{sn}.$$

*Proof.* $A$ is the sum of 143 independent $\mathrm{Exp}(\mu)$ variables: $A \sim \mathrm{Gamma}(143,\,1/\mu)$. Since the new work is $W' = W\cdot E/A$, the new mean interval is $W'/R = (E/A)/\mu$. For the Gamma distribution $\mathbb{E}[1/A] = \mu/142$, hence

$$\mathbb{E}\!\left[\frac{E/A}{\mu}\right] \;=\; \frac{E}{142} \;=\; 600\cdot\frac{143}{142}. \qquad ∎$$

*Comment.* There is a small systematic slowdown ($0.7\,\%$); it arises from Jensen's inequality and is similar to that in Bitcoin ($\approx 0.05\,\%$ with its 2015-interval window). Since the number of intervals in the window is small, the adjustment noise is also large: the relative standard deviation of $A$ is $1/\sqrt{143}\approx 8.4\,\%$.

**Theorem 8 (change bound).** In a single adjustment the target can harden or ease by at most a factor of 4. In a network whose rate suddenly drops to a fraction $f<1$, the expected block interval until the next adjustment is $\tau/f$; the 144-block window takes $144\,\tau/f$. (Example: for $f = 0.1$, 10 days.)

*Proof.* The first by the definition of clamping; the second from Theorem 5. ∎

This wait may be unacceptable for small networks; this is why there is the **stall rule**.

**Stall rule (v2).** If a block is stamped $D = 24\cdot 600 = 14\,400$ s (240 min) or later after its parent's timestamp $t_p$, its target eases by a factor of two for every full interval $D$:

$$T_{\text{eff}} \;=\; T\cdot 2^{\lfloor (t - t_p)/D\rfloor}\qquad(\text{genesis hedefini aşamaz}).$$

**The easing applies only to that block**; the next block returns to the base target.

**Theorem 9 (liveness).** Suppose the network drops to a fraction $f>0$ of the rate to which it was calibrated ($\mu = f/\tau$). When $s$ seconds have passed since the parent, the block-finding rate is

$$\lambda(s) \;=\; \mu\cdot 2^{\lfloor s/D\rfloor}.$$

The probability that no block is found, for $k=\lfloor t/D\rfloor$, is

$$P(\text{bekleme} > t) \;=\; \exp\!\Bigl(-\mu\,\bigl[\,D\,(2^{k}-1) + (t-kD)\,2^{k}\,\bigr]\Bigr)$$

which goes to zero at a **doubly exponential** rate as $t$ grows. Hence for every $f>0$ the expected wait is finite: the chain advances however small the network becomes.

*Proof.* In a process with time-dependent hazard rate $\lambda(s)$ the survival probability is $\exp\!\bigl(-\int_0^t \lambda(s)\,ds\bigr)$. Since $\lambda$ is piecewise constant the integral gives

$$\mu\Bigl[D\,\bigl(1+2+\dots+2^{k-1}\bigr) + (t-kD)\,2^{k}\Bigr] \;=\; \mu\bigl[D(2^{k}-1) + (t-kD)\,2^{k}\bigr].$$

Because the $2^{k}$ term grows exponentially with $t$, the tail converges for all $t$. ∎

*Numerical result* (with the rule, the expected block interval when the adjustment has not yet happened):

| Network rate ($f$) | Without the rule | With the rule (expected) | Probability the rule engages (per block) |
|---|---|---|---|
| $1$ (normal) | 10 min | 10 min | $e^{-24}\approx 3.8\cdot 10^{-11}$ |
| $0.5$ | 20 min | 20 min | $e^{-12}\approx 6\cdot 10^{-6}$ |
| $0.1$ | 100 min | 96 min | $9\,\%$ |
| $0.01$ | 16.7 h | 7.7 h | $79\,\%$ |
| $0.001$ | 6.9 days | 18.5 h | $98\,\%$ |

In normal operation the rule is triggered **almost never** ($e^{-24}$); it engages only when most of the network withdraws.

**Theorem 10 (difficulty cannot be lowered with timestamps).** A miner cannot obtain stall easing merely by moving the timestamp forward: for a block to be eased, $t \ge t_p + D$ is needed, while for the block to be accepted $t \le \text{now} + 7200$ s (the future limit). Together these give

$$\text{şimdi} \;\ge\; t_p + D - 7200 \;=\; t_p + 7200:$$

at least **2 hours** must have passed since the parent's stamp, according to the verifier's own clock. The easing is also valid only in that block.

*Proof.* The combination of the inequalities; the choice $D>7200$ ($D=14\,400$) guarantees this. ∎

*Note.* In the old (v1) rule $D=7200$ and the eased target carried over to later blocks; this allowed a miner who moved timestamps forward to lower difficulty gradually. v2 closes both gaps (activated at block 85; earlier blocks are verified with the old rule). Against timestamp-rollback attacks in addition: the block at the window boundary can be stamped back at most 600 s from its parent, and every block must be stamped strictly greater than the **median** (MTP) of the previous 11 blocks.

**16.5 ASERT (block 2 and after).** In a small network computing power changes suddenly (a miner arrives or leaves); the 144-block window and the $\times 4$ limit catch these oscillations late. From block 2 the target of the next block is computed in every block against an absolute schedule as follows:

$$\text{hedef}(h) \;=\; \text{hedef}(A)\cdot 2^{\,\frac{(t_p - t_a^{-})\;-\;600\,(h_p - h_A + 1)}{\tau_{1/2}}} .$$

Here $A$ is the anchor block (block 1); $t_p,\,h_p$ are the time and height of the new block's parent; $t_a^{-}$ is the time of the anchor's parent; $\tau_{1/2} = 14\,400$ s (4 hours) is the **half-life** (a constant separate from the block time $\tau=600$ s in §13).

The computation is integer and fixed-point (the fraction of $2^x$ by a degree-3 polynomial, relative error $<0.013\,\%$), gives exactly the same result on all nodes and cannot exceed the genesis target.

> *Figure: when hash power suddenly falls to a quarter, ASERT eases the target exponentially with every block; the block time returns to the target in about a day.*

**Theorem 16a (schedule invariance).** If all blocks are exactly on schedule ($t_p - t_a^{-} = 600\,(h_p - h_A + 1)$), the target equals that of $A$. If the schedule is behind by $\tau_{1/2}$ the target is 2 times easier; if ahead by $\tau_{1/2}$ it is half as easy.

*Proof.* When the exponent is $0$ the fraction is $0$ and the multiplier is $65\,536 = 2^{16}$; when the target is multiplied by $2^{16}$ and shifted by 16 bits it stays the same. When the exponent is $\pm\tau_{1/2}/\tau_{1/2} = \pm 1$ the shift is $\pm 1$. ∎

**Theorem 16b (error does not accumulate; a timestamp affects a single block).** The target of a block depends only on its parent's timestamp, its height and the anchor. A miner can set the timestamp of their own block forward by at most $\mathrm{MaxFutureSeconds} = 2$ hours; this eases the target of the *next* block by at most

$$2^{7200/14\,400} \;=\; \sqrt{2} \;\approx\; 1.41$$

times, and the next honest block returns to the schedule. A sustained attack brings no gain: since ASERT looks at the absolute schedule, always keeping timestamps ahead creates only a single, fixed offset (the rate of progress of timestamps still settles at 600 s per block), and the timestamp is bound by the median rule (§3) and the forward limit. In addition the eased block's work is also small; the most-work rule (§15) does not prefer this chain, so no advantage is gained in fork choice. This structurally removes the weakness of the old v1 stall rule, "the easing carried over to later blocks".

**Theorem 16c (stability).** At constant computing power, for the lag behind schedule $L_n$ (cumulative delay),

$$\mathbb{E}\bigl[L_{n+1}-L_n \mid L_n\bigr] \;=\; 600\Bigl(2^{-(L_n - L^{*})/\tau_{1/2}} - 1\Bigr)\;\approx\;-\frac{600\ln 2}{\tau_{1/2}}\,\bigl(L_n - L^{*}\bigr).$$

That is, $L_n$ recovers around $L^{*}$ per block by the factor

$$1-\frac{600\ln 2}{\tau_{1/2}}\;\approx\;0.97$$

(time constant $\approx 35$ blocks, $\approx 6$ hours); the stationary deviation is

$$\sigma_L \;\approx\; \sqrt{\frac{600^{2}}{2\cdot 0.029}}\;\approx\;2.5\cdot 10^{3}\ \text{sn},$$

that is, the target noise is about $\pm 13\,\%$. If computing power falls by a factor $k$, the schedule must fall behind by $\tau_{1/2}\log_2 k$: $\approx 13$ hours for $k=10$, $\approx 6.3$ hours for $k=3$. The half-life is a compromise: if chosen long, the timestamp lever and the noise decrease but a small network's recovery from miner loss slows (Bitcoin Cash uses 48 hours, because its network is large).

*Proof sketch.* The target is $T_n = T_0\cdot 2^{L_n/\tau_{1/2}}$ and the average block time is inversely proportional to the target; linearisation gives the stable feedback coefficient above. ∎

From block 2 ASERT replaces the stall rule: since after a long stall the timestamp of the first block is far behind the schedule, the target eases exponentially by itself.

## 17. Incentive, supply and schedule

**Definition 4.** The block reward and the tail reward are defined as

$$\text{Ödül}(h) \;=\; \max\!\Bigl(\Bigl\lfloor \frac{S_0}{2^{\lfloor h/N\rfloor}}\Bigr\rfloor,\ T_{\text{kuyruk}}\Bigr)\ \text{tane},\qquad T_{\text{kuyruk}} = 100\cdot 10^{8}$$

(since $S_0/2^{8} = 185.5 > 100 > S_0/2^{9} = 92.8$, the reward is $T_{\text{kuyruk}}$ from the 9th halving period). The founder share is $F_0 = 1\,050\,000\,000$ telif, locked at genesis in four equal tranches: tranche $k \in \{1,2,3,4\}$ is spendable at height $h \ge 52\,500\cdot k$.

**Theorem 11 (supply growth).** For $h \ge 9N$, the total issued as block rewards up to height $h$ is

$$E(h) \;\le\; N\,S_0\,\bigl(2 - 2^{-8}\bigr) + (h - 9N)\,T_{\text{kuyruk}}$$

($N S_0 (2-2^{-8}) \approx 19.91$ billion telif). The total supply is $E(h)+F_0$. The annual new-supply ratio

$$\frac{T_{\text{kuyruk}}\cdot 52\,560}{E+F_0}$$

decreases monotonically and converges to $0$; the supply has no fixed upper limit. Since the amount representation is limited to 63 bits (`MaxMoney`), this limit is reached in $\approx 13\,000$ years.

*Proof.* By Theorem 4 the supply increases only through reward transactions. In the first nine periods ($N$ blocks each) the reward is $\lfloor S_0/2^k\rfloor \le S_0/2^k$; the total is

$$\sum_{k=0}^{8} \frac{N S_0}{2^{k}} \;=\; N S_0\,\bigl(2 - 2^{-8}\bigr).$$

Since $N S_0 = 210\,000 \cdot 47\,500 = 9\,975\,000\,000$ telif, this is $\approx 19.91$ billion. Every later block mints exactly $T_{\text{kuyruk}}$. Integer truncation and the non-minting of the reward of height 0 (genesis) only reduce the total. The ratio: it shrinks as the denominator grows. ∎

> *Figure: TELIF block reward. It halves every 210,000 blocks (≈ 4 years) and, once it reaches the floor (T), stays constant forever.*

> *Figure: total TELIF supply. About 19.9 billion are issued as block rewards in the first 36 years; afterwards supply grows linearly and very slowly, and there is no fixed cap.*

**Corollary 4 (issuance schedule).** Assuming $\approx 52\,560$ blocks a year, the total issued as block rewards (billion TELIF):

| Year | 1 | 2 | 4 | 8 | 12 | 16 | 20 | 40 |
|---|---|---|---|---|---|---|---|---|
| Cumulative | 2.50 | 4.99 | 9.98 | 14.97 | 17.46 | 18.71 | 19.33 | 19.93 |

After year 36 the tail reward adds $\approx 0.005$ billion a year (in year 100 the total is $\approx 20.25$ billion).

**The patent coin.** In every block the miner is minted patent along with telif: the initial reward is $S_0/10 = 4\,750$, the same halving, continuing forever with a tail reward of $T_{\text{kuyruk}}/10 = 10$ PATENT; the supply has no fixed upper limit. At genesis the founder receives 105 million PATENT (a tenth of the telif share), locked in the same four tranches. **Asset conservation:** in every transaction, for every asset $a$ other than telif,

$$\sum_{\text{girdi}} v^{(a)} \;=\; \sum_{\text{çıktı}} v^{(a)} \;+\; \text{yakılan}^{(a)}$$

holds; the only exception is the $1$ PATENT burned for every new invention-type idea (**Theorem 11a**). Telif and patent cannot be converted into each other and patent arises only from the block reward. The transaction fee is always in telif.

(The founder share is also 1.05 billion divided into four, opening at blocks 52,500, 105,000, 157,500 and 210,000.) The new amount issued per year is $\approx 2.50$ billion for the first four years, $\approx 1.25$ billion for the next four, then continues halving. Halving, as in Bitcoin, creates a falling issuance rate: the annual **new supply / current supply** ratio decreases monotonically.

**Theorem 12 (lock hardness).** No transaction that spends a locked founder output before the lock height can be included in a valid block.

*Proof.* $\mathrm{Uygula}$ compares the height at which the output is spent with $\text{Kilit}$ and rejects if $h<\text{Kilit}$; the lock is inside the output and cannot be changed (an output changes only by being spent). ∎

**Mining economics (a model, not a theorem).** If a miner's cost per attempt is $e$ (electricity and hardware depreciation) and the price of one telif is $P$, the expected revenue per attempt is $\pi\cdot P\cdot(\text{Ödül}+\text{ücret})$. In an equilibrium where participation is free, the network grows until the marginal miner's profit is zero:

$$P\cdot\bigl(\text{Ödül}+\text{ücret}\bigr) \;=\; W\cdot e\qquad(\text{blok başına sıfır-kâr koşulu}).$$

The right side is the total cost of finding a block; the left side is the block's return. What follows from this: the network's **security budget** is $P\cdot(\text{Ödül}+\text{ücret})$ per block, and as the price falls the proof-of-work security (difficulty) falls too. This is why in a small network part of the security is rented from outside, from the Bitcoin anchor (§18). The known result on the incentive-compatibility of honest mining is: when $q$ is small ($q<1/3$ for $\gamma=0$) honest mining is the best response to selfish mining [10]; we do not re-prove this result here.

## 18. Security analysis: double spending and the Bitcoin anchor

**Model.** An attacker shows the recipient a transaction; the recipient delivers the goods after waiting $z$ confirmations. Meanwhile the attacker spends the same output to themselves on a secret chain and then tries to overtake the honest chain. Every new block comes independently with probability $p$ from the honest network and $q$ from the attacker (Theorem 5; $p+q=1$).

**Theorem 13 (catch-up probability).** If the attacker is $z$ blocks behind the honest chain and $q<p$, the probability of one day catching up is

$$P_{\text{yakala}}(z) \;=\; \Bigl(\frac{q}{p}\Bigr)^{z}\qquad(q\ge p\ \text{ise}\ 1).$$

*Proof.* The gap $D_n$ is a random walk: $+1$ on an honest block (probability $p$), $-1$ on an attacker block (probability $q$). Let $r$ be the probability that the gap decreases by one step. At the first step either the attacker finds immediately ($q$) or the honest side finds ($p$) and the gap grows by one; then it has to fall two steps:

$$r \;=\; q + p\,r^{2}.$$

The roots are $r=1$ and $r=q/p$; when $q<p$, since the drift of the walk is toward the honest side, the valid root is the smaller one, $q/p$. Since $z$ steps are $z$ mutually independent steps falling in succession, the probability is $r^{z}$. If $q\ge p$ the walk necessarily returns to zero. ∎

**Theorem 14 (Nakamoto, Poisson treatment).** The attacker's progress on the secret chain while the honest network finds $z$ blocks is approximated as Poisson with mean $\lambda = z\,q/p$. The probability that the attacker eventually succeeds is

$$P(z,q) \;=\; 1 - \sum_{k=0}^{z} \frac{e^{-\lambda}\lambda^{k}}{k!}\Bigl(1 - \Bigl(\frac{q}{p}\Bigr)^{z-k}\Bigr).$$

*Proof sketch.* The probability that the attacker finds $k$ blocks is Poisson; if $k\ge z$ they have already caught up, and if $k<z$ they catch up with $(q/p)^{z-k}$ by Theorem 13. The law of total probability gives the expression above [1]. ∎

*Numerical result.* The values of $P(z,q)$ are given below (produced with this document's computations; for $q=0.1$, $z=6$ it agrees with $0.0002428$ in Nakamoto's original table):

| $q$ ↓ / $z$ → | 1 | 3 | 6 | 12 | 24 |
|---|---|---|---|---|---|
| $0.10$ | $0.205$ | $0.0132$ | $0.000243$ | $9\cdot 10^{-8}$ | $1\cdot 10^{-14}$ |
| $0.20$ | $0.416$ | $0.103$ | $0.0143$ | $0.00029$ | $1.4\cdot 10^{-7}$ |
| $0.30$ | $0.628$ | $0.325$ | $0.132$ | $0.0236$ | $0.00081$ |
| $0.40$ | $0.829$ | $0.664$ | $0.504$ | $0.306$ | $0.120$ |
| $0.45$ | $0.920$ | $0.844$ | $0.766$ | $0.651$ | $0.490$ |

> *Figure: Nakamoto's calculation (Theorem). As the attacker's share q of the hash power grows, the number of confirmations z needed for safety rises quickly.*

The number of confirmations needed to bring the success probability below $0.001$: $z=5$ for $q=0.10$, $11$ for $0.20$, $24$ for $0.30$, $89$ for $0.40$. **Comment:** the 6 confirmations we recommend can be considered safe when the attacker's network power is up to $10\,\%$; at $30\,\%$ it is not enough. An attacker holding the majority ($q\ge 1/2$) always succeeds; in that case proof of work gives no assurance at all.

**The small-network reality.** At launch most of the work is in the hands of a single party (the founder); that is, there is **no** guarantee that $q$ is small. This is why we do not rely on the results of the previous two theorems alone and add a second layer.

**Definition 5 (anchor).** Anchors are made every 36 blocks; the analysis below uses the multiples of 144, which are a subset of them (anchoring more often only gives a tighter bound). The $j$-th anchor is the identity $B = \text{blok}_{144j}$ being gathered into a Bitcoin transaction with OpenTimestamps and entering Bitcoin block $\beta_j$.

**Theorem 15 (anchor).** Under V1, if $\beta_j$ is confirmed at depth $d$ blocks in the Bitcoin chain, producing a valid anchor proof for a block $B'$ different from $B$ (at height $\le 144j$) requires either a collision in SHA-256 ($\approx 2^{128}$) or rewriting Bitcoin deeper than $d$ blocks. Hence the cost of rewriting an anchored history against a verifier that checks the anchor is bounded by Bitcoin's security, independently of fikrimdir's own work: by Theorem 13, for Bitcoin's own fraction $q_{\mathrm{BTC}}$,

$$\Bigl(\frac{q_{\mathrm{BTC}}}{p_{\mathrm{BTC}}}\Bigr)^{d}.$$

*Proof.* The OpenTimestamps proof is an $H$ chain stretching from the digest of $B$ to the Bitcoin transaction and the Merkle root of $\beta_j$. Producing the same proof for a different $B'$ means either a collision in one link of the chain or making a different Bitcoin block (with different content) valid. The second requires changing $\beta_j$ at depth $d$ blocks; its probability is Theorem 13 applied to Bitcoin. ∎

**Corollary 5 (time).** Every record written before $B$ existed **before** the time of $\beta_j$ ($\pm$ Bitcoin's timestamp tolerance, about two hours). The anchor says only "existed at the latest at this time"; it does not say "did not exist before this time", and it gives no assurance for the last $\le 144$ blocks after the anchor; in that range security rests on proof of work (Theorems 13–14) and the 144-block reorg-limit policy.

## 19. Privacy, commitment and disclosure

**Definition 6 (commitment).** The commitment is

$$\text{taahhüt} \;=\; H\bigl(\text{“FKM-COMMIT-1”}\,\Vert\,\text{tuz}\,\Vert\,\text{metin}\bigr),$$

where $\text{tuz}$ is a uniformly random 256-bit value. In a PRIVATE record the chain is written with

$$C \;=\; \text{nonce}\,\Vert\,\mathrm{AEAD}_{K}\bigl(\text{tuz}\,\Vert\,\text{metin}\bigr),$$

the commitment, and $K$ wrapped to the owner's X25519 key.

**Theorem 16 (binding).** A valid REVEAL shows that the encrypted content on the chain belongs **exactly** to the disclosed text and that the disclosed text has not changed since the block in which the encrypted content was written; otherwise, under V1, finding a collision in $H$ would be required.

*Proof.* REVEAL writes $K$ and $\text{tuz}$ to the chain and the nodes check that the content of $C$ is successfully decrypted under $K$ by $\mathrm{AEAD}$ and that the decrypted $(\text{tuz}\,\Vert\,\text{metin})$ matches the recorded commitment. If two different $(\text{tuz}',\text{metin}')\ne(\text{tuz},\text{metin})$ gave the same commitment this would be an $H$ collision (V1: probability $\le 2^{-128}$). AEAD integrity (V3) prevents $C$ from decrypting to another plaintext under $K$. Since $C$ and the commitment are inside the block in which they were written, the text has not changed since that block and existed in (or before) that block. ∎

**Corollary 6.** An owner who writes an idea PRIVATE and discloses it years later proves to everyone that the content existed on the **day** it was written (through time, block and anchor; Theorem 15). The date on which the key is disclosed does not affect the date on which the content came into existence.

**Theorem 17 (privacy).** An attacker who knows neither $K$ nor the owner's key cannot distinguish which of two chosen texts of the same length was written with an advantage greater than the sum of the following three terms:

$$\text{Avantaj}\;\le\;\mathrm{Adv}_{\mathrm{AEAD}}^{\text{XChaCha20-Poly1305}} \;+\; q_H\cdot 2^{-256} \;+\; \mathrm{Adv}_{\mathrm{CDH}}^{\text{X25519}}.$$

*Sketch.* (i) The encrypted content is AEAD IND-CPA under a random and independent $K$ (V3). (ii) The commitment is $H(\dots\Vert\,\text{tuz}\,\Vert\,\text{metin})$; since the salt is 256 bits, uniform and secret, when $H$ is a random oracle, distinguishing the commitment from the text means guessing the salt (at most $q_H\cdot 2^{-256}$, where $q_H$ is the number of oracle queries). (iii) The wrapped form of $K$ is an ECIES construction (ephemeral X25519 + AEAD); its confidentiality reduces to the Computational Diffie-Hellman assumption. Since the three components are used with independent keys/randomness, the advantages add up by a hybrid argument. ∎

**Honest limits (outside the scope of the proof).** The **length** of the encrypted content (apart from a fixed overhead of 72 bytes) and the public note leak by design. Against future quantum computers Ed25519 and X25519 are not safe (every output has an **asset id** (today only telif) and a **signature scheme** field: today only Ed25519 is valid, and a quantum-resistant scheme can later be added without a fork); SHA-256 and AEAD only have their security margin halved. Encrypted records are in everyone's hands forever (§12-3).

**Theorem 18 (keyless recovery).** If the owner has only the 24-word seed, the $K$ keys of all their ideas are deterministically recovered from the outputs on the chain.

*Proof.* The seed derives the Ed25519 and X25519 keys with SLIP-0010; every output carries the wrapped form of $K$ for the owner:

$$K \;=\; \mathrm{Çöz}\bigl(\text{sahibin gizli X25519 anahtarı},\ \text{sarılı anahtar}\bigr).$$

No other state is needed. ∎

## 20. Atomic swap

**Theorem 19 (atomicity).** In a swap transaction, the transfer of the seller's idea output and the buyer's payment either happen together or neither happens; neither party can change the transaction after the other's signature.

*Proof.* (1) *All or nothing:* a transaction passes the validity check as a whole and the state transition is applied in one step ($\mathrm{Uygula}$ rolls back on error). (2) *Immutability:* the message of every signature is

$$m_j \;=\; H\bigl(\text{“FKM-SIG-2”}\,\Vert\,\text{ağ}\,\Vert\,\text{işlem\_kimliği}\,\Vert\,\text{nonce}\,\Vert\,\text{girdi\_sırası}\bigr);$$

the transaction identity covers **all** the inputs and outputs of the transaction. After a signature is made, changing any input or output changes the transaction identity and hence the signature message; under V2 no new valid signature can be produced. (3) *No cross-use:* the domain-separation label and the network identity prevent a signature from being reused in another context (e.g. a test network). ∎

**Corollary 7 (what is not guaranteed).** The swap guarantees the transfer of *the right recorded on the chain*; it does **not** automatically guarantee that the seller really presents the PRIVATE content, since nodes cannot compare the commitment with the encrypted text without knowing the key (§6). The buyer's wallet checks, before payment, that the wrapped key opens the content and matches the commitment (`verifyHandoverKey` in the swap completion step).

## 21. Proof bundle, light verification and storage economics

**Theorem 20 (proof bundle size and verification cost).** A proof bundle contains the transaction, a Merkle path, at most 144 headers and an `.ots` file. The Merkle path is $\lceil \log_2 n\rceil\cdot 32$ bytes ($n$ is the number of transactions in the block; in a 16 MiB block $n\le 2^{17}$ $\Rightarrow$ path $\le 544$ bytes). The headers are $\le 144\cdot 92 = 13\,248$ bytes. Verification is $\le 144$ Argon2id computations, that is about 7 s.

*Proof.* In a binary tree the path length equals the depth; header size and number are protocol constants; each header's proof of work is one Argon2id call ($\approx 50$ ms). ∎

**Theorem 21 (soundness).** If the verifier accepts a bundle, the record in the bundle is either really in the anchored chain, or the attacker (under V1) has done one of the following: a Merkle collision, redoing the proof of work for up to 144 headers ($\approx 144\cdot W$ attempts), or the Bitcoin rewrite in Theorem 15.

*Proof.* Acceptance is the passing of three checks: (a) the Merkle path reaches the header's root (otherwise a collision in $H$); (b) the headers are linked and each one's proof of work satisfies its own target (otherwise the work has been redone); (c) the `.ots` digest equals the identity of the anchored block and reaches Bitcoin (Theorem 15). ∎

**Light client.** A client that follows only the headers downloads $52\,560\cdot 92 \approx 4.84$ MB a year.

**Theorem 22 (storage growth).** Since a block body is at most 16 MiB, in the worst case the ledger grows $144\cdot 16\ \text{MiB}\approx 2.25$ GiB a day, $\approx 820$ GiB ($\approx 0.88$ TB) a year. In normal use (transfer $\approx 300$ bytes; text $\approx 10$ KiB) the growth is far below this.

*Proof.* $16\ \text{MiB}\cdot 144\cdot 365 \;=\; 8.82\cdot 10^{11}$ bytes. ∎

**Spam economics.** The **hashcash** work needed for a transaction to be accepted is $2^{b}$ SHA-256 computations ($b=20$ bits for transactions $\le$ 16 KiB, $b=22$ bits for 16–64 KiB transactions); that is $\approx 10^{6}$ and $\approx 4\cdot 10^{6}$ hashes. A CPU does this in seconds, a GPU in milliseconds. Hashcash is therefore **not** a strong spam barrier but an entry threshold that stops accidental or the simplest bulk writing. The real upper bound is drawn by two things: (i) block capacity (Theorem 22) and (ii) the requirement that every transaction above 64 KiB pays a fee of at least 1 unit per byte ($1\ \text{GiB}\approx 10.7$ TELIF). Transactions that pay a fee can be given priority by miner policy; this is not a consensus rule.

*The economic meaning of storage:* the lifetime storage price of an idea is directly proportional to its size and has a fixed floor (12 MB $\approx 0.12$ TELIF). As the value of telif rises the real cost per idea rises; the protocol does not adjust this automatically (the fee floor is fixed in units/byte). This is a deliberate choice of simplicity; it can be changed in future with a consensus version.

## 22. Summary of the theorems and honesty about scale

| # | Claim | Basis |
|---|---|---|
| T1 | Idea conservation (does not vanish, does not split) | state rule |
| T2 | Idea identity unique, transaction cannot be replayed | V1 |
| T3 | Counter deterministic and non-decreasing | state rule |
| T4 | Value conservation; reward $=$ reward $+$ fees | state rule |
| T5 | Block interval exponential, block count Poisson | V4 |
| T6 | Orphan rate $\approx \Delta/\tau$ | T5, V5 |
| T7 | Expected interval after adjustment $604.2$ s | Gamma distribution |
| T8 | At most $\times 4$ per adjustment; if the network withdraws $144\,\tau/f$ | rule |
| T9 | Liveness: doubly exponential tail | T5 |
| T10 | Difficulty cannot be lowered with timestamps | $D>7200$ |
| T11 | Supply: $\approx 19.91$ billion in the first 36 years, then $\approx 5.3$ million a year (tail emission); no fixed upper limit | T4 |
| T12 | Lock hardness | state rule |
| T13 | Catch-up probability $(q/p)^{z}$ | walk analysis |
| T14 | Nakamoto Poisson formula | T5, T13 |
| T15 | Anchor: security of old history reduces to Bitcoin | V1, Bitcoin |
| T16 | Commitment binding | V1, V3 |
| T17 | Privacy | V3, V1 (RO), CDH |
| T18 | Keyless recovery | SLIP-0010 |
| T19 | Swap atomicity | V2, state rule |
| T20–21 | Bundle size, verification cost, soundness | V1, T15 |
| T22 | Upper bound on storage growth | block limit |

**Honesty about scale.** These theorems show that the *protocol* works correctly; they do not show that the *network* is secure. Security depends on $q$, the fraction of honest computing power, and at launch it is **not known** that $q$ is small; this is why part of the security has been loaded onto the anchor (T15), and the anchor does not protect the last $\le 144$ blocks (Corollary 5). We measure our expectations by these sentences: as the network grows, the $q$ of T13–T14 shrinks and the figures in the tables actually apply.

## 23. Conclusion

The value of a statement often depends on being able to show *when and in whose hands it was written*. Here we have proposed a system that locks these two pieces of information (the content and the time of record) in a shared ledger protected by proof of work, with the owner's key, without needing a third party; that can be written private or public, transferred, sold and independently verified years later. The ledger begins by basing the network's own security on Bitcoin, and stands on its own feet as the number of participants grows.

This is a beginning: the bits in fikrimdir are the ground on which the way a person expresses an idea, in writing, image and sound, can exist in the digital world without being lost.

---

## Appendix A. Protocol parameters (version 2)

| | |
|---|---|
| Network | mainnet, network id `FKMD`; P2P TCP 7717 |
| Signature / digest | Ed25519 / SHA-256 (domain-separated) |
| Block proof of work | Argon2id, t=1, m=16 MiB, p=1 |
| Block time | target 600 s; 144-window rule for blocks 0–1; **from block 2, ASERT in every block** (half-life 4 hours) |
| Block body | ≤ 16 MiB |
| Miner reward | 47,500 TELIF, halving every 210,000 blocks; the reward is fixed at 100 TELIF and continues forever (no fixed supply limit); ≈ 5 % founder share locked at genesis (four tranches, opening about once a year) |
| Coinbase maturity | 100 blocks |
| Immutability | UPDATE invalid: an idea is written once and stays |
| Idea | text ≤ 10 KiB UTF-8; public note ≤ 512 bytes; image/clip ≤ 12 MiB; audio ≤ 1 MiB; ≤ 16 references; counter uint64 |
| Transaction | ≤ 12 MiB + 1 MiB + 96 KiB; ≤ 128 inputs; ≤ 64 outputs |
| Spam rule | ≤ 64 KiB: hashcash (20–24 bits) **or** fee ≥ 1 unit/byte; above 64 KiB: fee only; from block 2, fee-free transactions per block ≤ 32 |
| Confirmation | 1 = entered a block; 6 = final (recommended for transfers and payments) |
| Anchor | every 36 blocks, OpenTimestamps (Bitcoin) |
| Address / recovery | Bech32m `fkm1…` / BIP-39 24 words, SLIP-0010 `m/7717'/0'/i'` |

## Appendix B. Genesis

The genesis block was fixed on **21 December 2026**. The block's message is a sentence of 170 bytes (readable on the chain itself); the Bitcoin reference included is **block 981060** and its hash (`000000000000000000019564838255ae372a00476ebf2b1872f7915a8f8e10ff`). Since a Bitcoin block hash cannot be known in advance, it is proof that the chain could not have been set up before this date. In genesis there is only the founder share (5 % of the supply, locked in four tranches). Genesis block identity: `77de00a700290cf877dc798a5bba9d225243d8595ed7edf9f6741c2556203b47`.

## References

[1] S. Nakamoto, *Bitcoin: A Peer-to-Peer Electronic Cash System*, 2008.
[2] RFC 6962 / RFC 9162, *Certificate Transparency* (Merkle tree and audit paths).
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
