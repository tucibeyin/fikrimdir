# Guide: write, query and verify an idea

This page shows how the fikrimdir network is used, **using one example idea** (text + audio + clip): how to read, listen to and query an idea; how to prove that it is on the chain; how to write your own poem, song, film or post; and how to use the coin.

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

## What is it good for? A real-world example

A producer shares a one-minute short film on social media. Three weeks later the platform removes the video on a "copyright complaint"; someone else uploads the same video from their account under their own name. What does the producer have? The file is on their computer, but no neutral proof that says "I made this first, on this date".

Had the same producer written the clip to the chain before sharing it, they would have:

- **The clip itself**, independent of the platform and impossible to delete, on the chain.
- **When it was written**: the block the record entered, and the blocks added after it that are stamped into Bitcoin. This time record rests on mathematics, not on our server.
- **Whose key wrote it**: only the key holder can sign the record.
- **A proof bundle**: in a dispute you hand over a single file; the other side verifies it on their own computer with `fkm verify-proof`, without trusting us.

The same logic works in other cases:

- **A song, poem or photograph**: written before it is published, so you can later say "I had this on this date".
- **A trade secret or an invention**: written as PRIVATE; the content is encrypted and nobody can read it, but its existence and time are proven. When needed it is opened with `reveal`.
- **Buying and selling**: ownership passes to someone else with a signature, handed over atomically for a price with `swap`.
- **Collections and citations**: a film points to many clips with `-ref`; it shows which part belongs to whom.

**What it does not do:** the chain does not say that an idea is **original**. Someone who writes a cut from another person's film to the chain before them does not become its owner; they have only said "I wrote these bits to the chain first". A record on the chain grants no legal copyright or patent; it is strong **evidence**, and a court still decides. So the best use is to record your own work before you publish it.

## Example: text, audio and clip in one idea

The example on this page is `walk_away`: one idea holding **text** (Latin "lorem ipsum" placeholder text), **audio** (a 110-second track) and **image** (an 11.7-second clip). The source files are `walk_away.mp3` and `walk_away.mp4`. The chain accepts only Ogg/Opus or WAV audio and WebM clips, so they are converted first:

```
ffmpeg -i walk_away.mp3 -c:a libopus -b:a 48k walk_away.ogg
ffmpeg -i walk_away.mp4 -an -c:v libvpx-vp9 -b:v 300k walk_away.webm
```

The audio comes to 730 KB and the clip to 779 KB (limits: 1 MiB and 12 MiB). A transaction of this size is over 64 KiB, so it pays a **fee**: at least 1 unit per byte, about 0.016 TELIF. The text is in `lorem.txt`:

```
Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat.
```

```
fkm mint -public -fee 0.02 -note "Example: text + audio + clip" -audio walk_away.ogg -image walk_away.webm < lorem.txt
```

The command prints an **idea id**. This idea was written and entered block 102; its id is `667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac`. Below it is read and played straight from the chain:

> Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat.

<video controls preload="metadata" src="/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/image#t=0.001"></video>

<audio controls preload="none" src="/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/audio"></audio>

- Text: [/text](/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/text)
- Clip: [/image](/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/image)
- Audio: [/audio](/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/audio)

The queries in the following sections use this idea.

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
curl https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/text
```

`/content` returns the text as hex and says whether the idea has audio, an image or references. The response has this shape (long fields shortened):

```
{ "mode": "public", "revealed": false, "content_hash": "1c81c608…", "note": "c396726e…",
  "content": "4c6f72656d20697073756d20…", "has_image": true, "image_bytes": 779163,
  "has_audio": true, "audio_bytes": 730381, "refs": [] }
```

To turn the hex into text:

```
curl -s https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/content | jq -r .content | xxd -r -p
```

To find which idea is in which block, look at the `fikir_id` field in the transaction outputs of `/blocks/<height>`. Amounts in responses are in the smallest unit: 1 TELIF = 100,000,000 units, so a reward shows as `4750000000000`, i.e. 47,500 TELIF.

If you do not want to trust the API, run **your own node** (see [download](/indir.html)): it downloads and verifies every block itself and answers queries locally on `127.0.0.1:7718`. To try without a node, add `-rpc https://fikrimdir.com/api/rpc` to `fkm` commands (the output labels are in Turkish):

```
fkm status -rpc https://fikrimdir.com/api/rpc
yükseklik 75, fikir 1, mempool 0, eş 5
```

## Verify: is this idea really on the chain

A **proof bundle** shows that an idea was written without trusting any server: it holds the idea's transaction, the Merkle path, the blocks in between and the Bitcoin timestamp. Download it and verify it on your own computer:

```
curl -o proof.json https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/proof
fkm verify-proof proof.json
```

The real output for this idea is below (labels are in Turkish; the bundle was downloaded after the Bitcoin anchor covering this block had been added). The `çıpa` (anchor) line shows that the chain up to this block was stamped into Bitcoin; use `ots verify` to check the stamp independently on the Bitcoin network. For a new idea whose anchor has not been taken yet, this line says "YOK" (none): anchors are taken every 36 blocks and take a few hours to confirm; download the bundle again later and the stamp will be inside. The chain proof (blocks linked by proof of work) verifies even without an anchor.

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

The command needs no node, no wallet and no internet. What it proves: these bits were written with this key in the block it entered, and the chain containing that block was later timestamped into Bitcoin. What it does not prove: that the idea is original or creates any legal right; the chain shows only **recorded ownership and time**. The browser wallet has the same box: "Download and verify the bundle" on the [wallet](/en/wallet.html) page.

## Ownership: whose idea is it?

Every idea's **owner** is stored in its record as a public key. To query the owner of the example idea and list what ideas that owner holds:

```
curl -s https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac | jq -r .owner
b561775533fba3bd05ca0273a5943858a28a0ba60709482b0486b70aa4d28319

curl -s https://fikrimdir.com/api/v1/addresses/fkm1k4shw4fnlw3m6pw2qfe6t9pctz3g5zaxquy5s2cys6ms4fxjsvvshwk9pc | jq '.outputs[] | select(.fikir) | .fikir.id'
```

The first command returns the 64-character **public key**. The readable form of the same key is the **address** (`fkm1…`): this idea's owner is the address `fkm1k4shw4fnlw3m6pw2qfe6t9pctz3g5zaxquy5s2cys6ms4fxjsvvshwk9pc`. `/addresses/<address or public key>` accepts both; the response shows the balance (TELIF and PATENT) and every output of that key, and outputs that carry an idea have the `fikir` field filled. This address is a miner account that finds blocks on the network: the miner rewards and the idea sit at the same address. The [address lookup](/en/explorer.html) box in the explorer shows the same information.

Ownership changes with a **signature**: only the key holder can hand the idea over with `fkm transfer` or open it with `fkm reveal`; after a transfer, `owner` in the `/fikirler/<id>` response turns to the new key and the idea's counter goes up by one. `fkm list` lists the ideas in your own wallet. Ownership is not a legal right but **ownership recorded on the chain**: only the key holder can change the record.

### Which wallet holds it?

To check whether an idea is **in your wallet**, take your wallet's address and compare it with the idea's owner. A wallet is made of keys derived from your 24 words; the idea sits in whichever wallet holds the key that owns it.

```
fkm addr                                                  # your wallet's address
fkm list | grep 667ac34b6da59e89          # is the idea in this wallet?
curl -s https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac | jq -r .owner
curl -s https://fikrimdir.com/api/v1/addresses/$(fkm addr) | jq -r '.outputs[] | select(.fikir) | .fikir.id'   # every idea this address holds
```

`fkm list` prints the line if the idea is in this wallet and returns nothing otherwise. If the idea's owner is the address `fkm1k4shw4fnlw3m6pw2qfe6t9pctz3g5zaxquy5s2cys6ms4fxjsvvshwk9pc` and your `fkm addr` output is that same address, the idea is in your wallet. In the browser wallet the same appears in the "Balance" section of the [wallet](/en/wallet.html) page: your address on top, then a table of the ideas you hold (id, mode, counter). To see only an address's ideas without opening a wallet, use the [address lookup](/en/explorer.html) box in the explorer.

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

**3. The first minute of a film** (clip + reference)

The clip must be WebM and stay under 12 MiB; adjust the bitrate accordingly:

```
ffmpeg -i film.mp4 -t 60 -c:v libvpx-vp9 -b:v 1200k -c:a libopus -b:a 48k clip.webm
fkm mint -public -fee 0.2 -note "Film title, first minute" -image clip.webm -text "Director's note and scene description."
```

If you split a film into parts, each part is its own idea; the last idea references the parts with `-ref` (up to 16): `-ref id1,id2,…`. A reference does not carry, it **points**.

**4. A social media post** (image + text + citation)

```
fkm mint -public -fee 0.01 -note "Post, 22 December 2026" -image post.webp -text "The post text and its hashtags." -ref 667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac
```

This example references an idea written earlier with `-ref`. Writing the post to the chain proves that your post existed that day, with that key; a platform deleting you or removing the post does not change that.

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
