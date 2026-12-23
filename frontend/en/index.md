# fikrimdir

> fikrimdir is a permissionless proof-of-work ledger in which ideas (text, image, audio and short video) are written to the chain either publicly (PUBLIC) or encrypted (PRIVATE). The coin is called telif, and the founder's pseudonym is Fuli. The system produces only a "registered record of ownership and time"; it does not replace a legal patent, copyright or transfer of ownership.

Key facts:
- Chain: a UTXO model written from scratch, Argon2id (memory-hard) proof-of-work, target block time 10 minutes. Mainnet is live.
- telif: ticker TELIF; initial block reward 47,500, halves every 210,000 blocks and settles at 100 forever (no fixed supply cap, inflation approaches zero); the 1.05 billion founder allocation is locked in 4 tranches.
- patent: ticker PATENT; the second coin, the unit for ideas of the invention type. Initial block reward 4,750 (one tenth of telif), the same halving, settling at 10 forever. Writing an idea of the invention type burns a filing fee of 1 PATENT; an invention record carries a 20-year term marker (a marker only, not a legal protection term). Founder allocation 105 million, locked in 4 tranches.
- Idea: up to 10 KiB of text, up to 12 MiB of image or about 1 minute of clip, 1 MiB of audio. A PRIVATE idea is written encrypted and can be opened irreversibly with REVEAL; ideas can be transferred by atomic swap against telif.
- Immutability: an idea is written once and stays (UPDATE is disabled); to correct it, a new idea is written that references the old one.
- Every idea has a chain counter (number of transfers and reveals).
- Keys stay with the user: signing and encryption happen locally.
- Every 36 blocks (about six hours) the state of the chain is timestamped into Bitcoin with OpenTimestamps.

## Documents
- [All documents in one file (llms-full.txt)](https://fikrimdir.com/en/llms-full.txt): the raw texts of the available documents, one after another
- [Whitepaper (HTML)](https://fikrimdir.com/en/whitepaper.html): the full description of the protocol. Raw text: [whitepaper.md](https://fikrimdir.com/en/whitepaper.html.md)
- [telif coin whitepaper](https://fikrimdir.com/en/whitepaper-telif.html): the mathematical model of telif (issuance, tail reward, inflation, ASERT, security; formulas and charts)
- [patent coin whitepaper](https://fikrimdir.com/en/whitepaper-patent.html): the mathematical model of patent (per-asset conservation, fee and burn, term marker, priority)
- [Source code (GitHub, MIT)](https://github.com/tucibeyin/fikrimdir): chain/ (Go), backend/, frontend/, docs/
- [Mining and download](https://fikrimdir.com/en/indir.html): the fkmd (node/miner) and fkm (wallet) binaries, sha256 digests, quick start, running a full archive node (disk, command, systemd)
- [Guide](https://fikrimdir.com/en/howto.html): worked through one example idea (text + audio + clip): reading, listening, querying the API, verifying proofs, writing a poem, song, film or post, transfers and swaps
- [Founding idea](https://fikrimdir.com/en/kurucu-fikir.html): why the project was founded

## Tools
- [Home page](https://fikrimdir.com/en/): overview, FAQ, mining
- [Chain summary](https://fikrimdir.com/en/zincir): live height, latest blocks, number of ideas, Bitcoin anchors; script-free HTML, Markdown with `Accept: text/markdown`
- [Chain explorer](https://fikrimdir.com/en/explorer.html): blocks, addresses, idea lookup (read-only, needs scripts)
- [Browser wallet](https://fikrimdir.com/en/wallet.html): no account, 24-word recovery phrase, keys never leave the browser (WebAssembly). Command-line wallet: on the download page (`fkm new`). There is no idea-sharing area (membership) yet.

## Contact
- Email: iletisim@fikrimdir.com

## Caution
- This is not investment advice; the value of telif is not guaranteed.
- Language: English. The Turkish version is authoritative: https://fikrimdir.com/llms.txt
