# Guide: write, query and verify an idea

This page shows how the fikrimdir network is used, **using the first idea on the network as the example**: how to read, listen to and query an idea; how to prove that it is on the chain; how to write your own poem, song, film or post; and how to use the coin. Every query in the examples was run against the live network.

## What is an idea

Every record written to the chain is an **idea**, and all of it lives inside the transaction; there is no separate file server.

| Part | Limit |
|---|---|
| Text | up to 10 KiB (UTF-8) |
| Public note | up to 512 bytes (stays public even for an encrypted idea) |
| Image or clip | up to 12 MiB; WebP, JPEG, PNG, GIF or about 1 minute of WebM |
| Audio | up to 1 MiB; Ogg/Opus or WAV |
| References (`-ref`) | up to 16 pointers to other ideas; for films, series, collections and citations |

An idea is written in one of two modes. A **PUBLIC** idea is open: anyone who knows its id can read it. A **PRIVATE** idea is written encrypted (the default): only the key owner can read it, and if the owner runs `reveal`, everyone can. An idea is written once and can be neither deleted nor changed; to correct it, write a new idea that references the old one.

## The first idea on the network

The first idea is the [founding idea](/kurucu-fikir.html): written in block 3, **PUBLIC**, with text and audio. Its id:

```
e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132
```

Listen to the audio here; the browser plays it straight from the chain:

<audio controls preload="none" src="/api/v1/fikirler/e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132/audio"></audio>

Addresses (you can open them in a browser):

- Text: [/api/v1/fikirler/e1add59e…14132/text](/api/v1/fikirler/e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132/text)
- Audio: [/api/v1/fikirler/e1add59e…14132/audio](/api/v1/fikirler/e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132/audio)
- In the explorer: paste the id into the box on [explorer.html](/en/explorer.html); text, audio link and proof appear.

The founding idea's text is written in Turkish; the network itself is language-neutral.

## Query: from the browser, the command line, your own node

Reading needs no account and no key. The public API lives under `https://fikrimdir.com/api/v1`:

| What you want | Address |
|---|---|
| Chain status (height, idea count, peers) | `/chain/status` |
| A block and its transactions | `/blocks/<height>` |
| An idea's record (mode, counter, which block it is in) | `/fikirler/<id>` |
| The idea's content (hex) and what it has | `/fikirler/<id>/content` |
| PUBLIC plain text | `/fikirler/<id>/text` |
| Audio or image/clip | `/fikirler/<id>/audio`, `/fikirler/<id>/image` |
| Proof bundle | `/fikirler/<id>/proof` |
| An address's balance and ideas | `/addresses/<fkm1… address>` |
| Bitcoin anchors | `/anchors` |

Examples:

```
curl https://fikrimdir.com/api/v1/chain/status
curl https://fikrimdir.com/api/v1/fikirler/e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132/text
```

`/content` returns the text as hex and says whether the idea has audio, an image or references. For the founding idea the response has this shape (long fields shortened):

```
{ "mode": "public", "revealed": false, "content_hash": "0cd1fc1d…13c8", "note": "",
  "content": "4b55525543552046c4b04bc4…", "has_image": false, "has_audio": true,
  "audio_bytes": 53102, "refs": [] }
```

To turn the hex into text:

```
curl -s https://fikrimdir.com/api/v1/fikirler/e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132/content | jq -r .content | xxd -r -p
```

To find which idea is in which block, look at the `fikir_id` field in the transaction outputs of `/blocks/<height>`. The founding idea is in block 3. Amounts in responses are in the smallest unit: 1 TELIF = 100,000,000 units, so a reward shows as `4750000000000`, i.e. 47,500 TELIF.

If you do not want to trust the API, run **your own node** (see [download](/indir.html)): it downloads and verifies every block itself and answers queries locally on `127.0.0.1:7718`. To try without a node, add `-rpc https://fikrimdir.com/api/rpc` to `fkm` commands (the output labels are in Turkish):

```
fkm status -rpc https://fikrimdir.com/api/rpc
yükseklik 75, fikir 1, mempool 0, eş 5
```

## Verify: is this idea really on the chain

A **proof bundle** shows that an idea was written without trusting any server: it holds the idea's transaction, the Merkle path, the blocks in between and the Bitcoin timestamp. For the founding idea, download it and verify it on your own computer:

```
curl -o proof.json https://fikrimdir.com/api/v1/fikirler/e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132/proof
fkm verify-proof proof.json
```

Real output (not shortened, labels are in Turkish; "GEÇERLİ zincir kanıtı" means "VALID chain proof"):

```
GEÇERLİ zincir kanıtı
  fikir:   e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132
  kayıt:   YENİ fikir
  işlem:   fb817b65d55fc33beb40bac72c3a01ec4e51e26347fae0cf4c474cfce551c50e
  blok:    #3 8d2b19a3a16040f6c40c7f4b57634479c2489543c20ee65a27840fb78a850a87 (başlık zamanı 1797862833, madenci beyanı)
  bağlı:   #36 çıpa bloğuna kadar 33 blok, her başlıkta Argon2id PoW doğrulandı
  çıpa:    #36 (23ac01a9…2acf) damgası Bitcoin #981106 içinde; doğrulamak için: ots verify
```

The command needs no node, no wallet and no internet. What it proves: these bits were written with this key in block 3, and the chain containing that block was later timestamped into Bitcoin. What it does not prove: that the idea is original or creates any legal right; the chain shows only **recorded ownership and time**. The browser wallet has the same box: "Download and verify the bundle" on the [wallet](/en/wallet.html) page.

## Start: wallet and your first telif

1. Get `fkm` from the [download](/indir.html) page and verify its checksum.
2. Create a wallet: `fkm new`. It asks for a passphrase and prints a **24-word recovery phrase**; write it on paper and share it with no one, we cannot recover it either. Your address starts with `fkm1…` (`fkm addr`).
3. If you prefer the browser, the [wallet](/en/wallet.html) page does the same; keys never leave the browser.
4. Balance: `fkm balance`. A new wallet is empty.

**You do not need telif first to write an idea:** text and a small image (a transaction up to 64 KiB) only solve a small proof of work. Audio, clips and large images pay a **fee**: at least 1 unit per transaction byte, about 0.01 TELIF for 1 MiB and about 0.13 TELIF for 12 MiB. The way to get your first telif is mining (`fkmd -mine`, see [download](/indir.html)); after that you can send coins:

```
fkm pay fkm1…recipient 1.5
fkm pay -asset patent fkm1…recipient 10
```

## Write an idea: four examples

Without `-public` the idea is written encrypted. The examples below are PUBLIC; what you write is permanent, so read it before sending. The command prints an **idea id**; it becomes final once the block is mined, and you can then read it with the addresses above.

**1. A poem** (text only; no telif needed)

```
fkm mint -public -note "Autumn poem" -text "The leaf fell, and I stayed."
```

Give a long poem from a file: `fkm mint -public -note "Autumn poem" < poem.txt` (the text is read from standard input).

**2. A song** (lyrics + audio)

First convert the audio to Ogg/Opus (it must stay under 1 MiB; 32 kbit/s is enough for about 1 minute):

```
ffmpeg -i song.mp3 -t 60 -c:a libopus -b:a 32k song.ogg
fkm mint -public -fee 0.02 -note "Song, verse 1" -audio song.ogg < lyrics.txt
```

The founding idea was written the same way: text and about 53 KB of audio.

**3. The first minute of a film** (clip + reference)

The clip must be WebM and stay under 12 MiB; adjust the bitrate accordingly:

```
ffmpeg -i film.mp4 -t 60 -c:v libvpx-vp9 -b:v 1200k -c:a libopus -b:a 48k clip.webm
fkm mint -public -fee 0.2 -note "Film title, first minute" -image clip.webm -text "Director's note and scene description."
```

If you split a film into parts, each part is its own idea; the last idea references the parts with `-ref` (up to 16): `-ref id1,id2,…`. A reference does not carry, it **points**.

**4. A social media post** (image + text + citation)

```
fkm mint -public -fee 0.01 -note "Post, 22 December 2026" -image post.webp -text "The post text and its hashtags." -ref e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132
```

This example references the first idea on the network. Writing the post to the chain proves that your post existed that day, with that key; a platform deleting you or removing the post does not change that.

You can do the same from the [wallet](/en/wallet.html) page: write the text and pick your image, clip or audio file; conversion and EXIF stripping happen in the browser.

## Manage an idea: read, transfer, reveal, sell

```
fkm list                              # ideas in your wallet (id, mode, counter)
fkm show <idea-id>                    # prints the text; writes image and audio to files
fkm transfer <idea-id> fkm1…          # hands the idea to another address
fkm reveal <idea-id>                  # opens a PRIVATE idea to everyone (irreversible)
```

For selling there is an **atomic swap**: either both sides happen or neither. The buyer makes an offer, the seller signs, the buyer finishes:

```
fkm swap-bid <idea-id> 5                  # buyer: offer of 5 TELIF (offer.json)
fkm swap-accept offer.json                # seller: produces a partly signed transaction (hex)
fkm swap-finish offer.json seller.hex     # buyer: signs and broadcasts
```

Every idea has a **counter**; the chain raises it by one on actions such as transfer and reveal. Reading and listening do not touch the counter.

## Invention-type ideas and the patent coin

`fkm mint -bulus …` writes the idea in the **invention** class; this burns 1 PATENT and adds a 20-year term marker. patent and telif are only unit names: they give no legal patent or copyright registration. If you are considering a real patent application, do not write the idea as PUBLIC; for details see the [patent whitepaper](/whitepaper-patent.html).

## Honest limits

- A written idea can be neither deleted nor changed. A PUBLIC idea is a record everyone can read permanently.
- The key of a PRIVATE idea is yours: if you lose your recovery phrase nobody can reach the idea, and we cannot recover it. Nobody will ask you for this phrase; whoever does is a scammer.
- The network is new; in the first days block times may be longer than the 10-minute target. An id is final once its block is confirmed.
- The chain keeps a record of ownership and time; it does not say whether an idea is original or legally protected.
- Problems and feedback: [iletisim@fikrimdir.com](mailto:iletisim@fikrimdir.com). Source code: [GitHub](https://github.com/tucibeyin/fikrimdir) (MIT).
