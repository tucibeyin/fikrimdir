# Mining and download

This page provides the two programs you need to join the fikrimdir network: **fkmd** (node and miner) and **fkm** (wallet and command line). Both are in every archive. The network is permissionless: no permission or account is needed from anyone.

## How to earn your first telif

telif is **not distributed**; blocks are its only source. The way to get your first telif is to mine: a miner who finds a block receives the block reward (currently 47,500 TELIF) at their own address; the reward becomes spendable after 100 blocks. Argon2id needs 16 MiB of memory per attempt, so an ordinary processor is enough; graphics cards and special hardware give no advantage.

A small idea (text and a small image, up to 64 KiB) needs no telif; only a small proof-of-work is solved. So you do not have to earn telif first before you start writing ideas.

## Download

| System | File | SHA-256 |
|---|---|---|
| Linux (x86-64) | [fikrimdir-linux-amd64.tar.gz](/indir/fikrimdir-linux-amd64.tar.gz) | `e12f15992ec045e124c2e7d0bb264a27a2e7962a9f57ffce42e310022f16185c` |
| Linux (ARM64) | [fikrimdir-linux-arm64.tar.gz](/indir/fikrimdir-linux-arm64.tar.gz) | `8aba7232699ef190b3994f336e54aac2c1c6c4920e7628002de7cc1a1bfba6d6` |
| macOS (Apple Silicon) | [fikrimdir-darwin-arm64.tar.gz](/indir/fikrimdir-darwin-arm64.tar.gz) | `97340fb63f7000428a0dd1d0f3e3796b3a836d55b64f8e97e6698fd91338cecc` |
| macOS (Intel) | [fikrimdir-darwin-amd64.tar.gz](/indir/fikrimdir-darwin-amd64.tar.gz) | `0129c963d49919fc72a57fc46fad56f6c7e8ba120668fb6c980d2964508b91b9` |
| Windows (x86-64) | [fikrimdir-windows-amd64.zip](/indir/fikrimdir-windows-amd64.zip) | `8cf939e11522ebe80242b57d6a96c038e24d6296935871ac2b6223a07a778128` |

Release: 2026-12-29 (updated `fkm` commands `list`/`balance`/`show`/`verify-proof`, safe wallet file creation, multi-URL `-checkpoints-url` fallback). All digests in a single file: [SHA256SUMS](/indir/SHA256SUMS) (signature: [SHA256SUMS.sig](/indir/SHA256SUMS.sig)).

## Verify: against fake software

Download only from **fikrimdir.com**. Similar addresses (such as fikrimdir, fikirmdir, fikrimdir.net) in search results, ads, email or chat are not ours. We never ask for your 24-word recovery phrase, your password or your private key; anyone who does is a scammer.

**1. Digest.** Verify that the file was not corrupted during download: `sha256sum -c SHA256SUMS` on Linux, `shasum -a 256 -c SHA256SUMS` on macOS, `certutil -hashfile fikrimdir-windows-amd64.zip SHA256` on Windows (the value printed must match the table above).

**2. Signature.** The digest file [SHA256SUMS](/indir/SHA256SUMS) is signed with our key ([SHA256SUMS.sig](/indir/SHA256SUMS.sig)). Even if the server were compromised, an attacker cannot produce a valid signature, so this is the real protection. The `ssh-keygen` that ships with Linux, macOS and Windows 10+ is enough:

```
curl -O https://fikrimdir.com/indir/SHA256SUMS
curl -O https://fikrimdir.com/indir/SHA256SUMS.sig
curl -o allowed_signers https://fikrimdir.com/indir/allowed_signers
ssh-keygen -Y verify -f allowed_signers -I fikrimdir -n fikrimdir-release -s SHA256SUMS.sig < SHA256SUMS
```

The output must begin with `Good "fikrimdir-release" signature`. The fingerprint of the signing key (ed25519):

```
SHA256:tF3I8bUZy5tyhdm11w0SdGnmAUJJStR2UEJ5hPXrBuU
```

The single line of the `allowed_signers` file is the following; compare it with this page or with another channel (for example by having it confirmed via [iletisim@fikrimdir.com](mailto:iletisim@fikrimdir.com)):

```
fikrimdir namespaces="fikrimdir-release" ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIDb7AOQZrcpFqXRxYZKY4dE9a7hARAsJBVJbBdL702TL
```

The programs are not yet signed by the operating system (no Apple/Microsoft code signature): macOS may warn on first launch (`xattr -d com.apple.quarantine fkm fkmd`), and Windows SmartScreen may say "unknown publisher". That is why the two verifications above matter.

## Source code and building it yourself

All source code is public (MIT license): <https://github.com/tucibeyin/fikrimdir>. The binaries of this release were built from commit `7c7fcd6`. You can read the code and build it yourself if you like (Go 1.24):

```
git clone https://github.com/tucibeyin/fikrimdir
cd fikrimdir/chain
go test ./...
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkmd ./cmd/fkmd
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkm  ./cmd/fkm
```

A binary you built yourself joins the same network under the same rules as the one you downloaded. The consensus rules are written in the [protocol whitepaper](/whitepaper.html).

## Create a wallet

```
./fkm new
```

It asks for a password and prints a **24-word recovery phrase**. Write it on paper and share it with no one: if you lose it, nobody can access your telif and your ideas, and we cannot recover it. The last line of the output is your address (`fkm1…`); it can also be shown later with `./fkm addr`. The wallet file is kept encrypted with your password at `~/.fkm/wallet.json`.

## Run the node and the miner

```
./fkmd -net mainnet -data ./fikrimdir-data \
  -seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717,45.146.252.165:7717 \
  -mine -miner fkm1...youraddress
```

- `-miner` is the address the reward is written to.
- The node downloads the chain from its peers and verifies it; the first synchronization can take a while. To see the status, run `./fkm status` in another window (height, number of peers).
- To let others connect to you, add `-listen 0.0.0.0:7717` and open port 7717/tcp; this is not needed behind a modem, mining still works.
- To apply checkpoints tied to the Bitcoin anchor, you can add `-checkpoints ./checkpoints.txt -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints`.
- Stop the node with Ctrl+C before shutting it down; it continues where it left off as long as the data directory is not deleted.

To see your balance run `./fkm balance`. If you only want to use the wallet without running your own node, add `-rpc https://fikrimdir.com/api/rpc` to the `fkm` commands.

## Run a node that keeps the chain (archive node)

The network needs nodes that hold a full copy of the chain to stay alive; you do not need to mine for that. A full node downloads all blocks (including the text, image and audio content of ideas), verifies them against the rules and stores them; there is no pruning. It also lets you verify the proof of your own ideas without trusting anyone.

**Disk.** Today the chain is a few MB. Growth depends on use: a few GB per year for text-only ideas, hundreds of GB as images, audio and clips increase; with a 16 MiB per-block cap the theoretical ceiling is about 840 GB per year. For a lasting archive start with at least 100 GB of disk and watch the growth. 1 GB of memory (with swap) works, 2 GB is comfortable. The CPU does not matter much (one 16 MiB Argon2id check per block).

**Command** (no miner; with `-listen` and port 7717/tcp open, others can also download the chain from you; behind a home router you do not need these two settings):

```
./fkmd -net mainnet -data /var/lib/fikrimdir-veri \
  -listen 0.0.0.0:7717 \
  -seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717,45.146.252.165:7717 \
  -checkpoints /var/lib/fikrimdir-veri/kontrol-noktalari.txt \
  -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints
```

**Keep it running (Linux, systemd).** After creating a `fikrimdir` user and the data directory, put this in `/etc/systemd/system/fikrimdir-node.service`:

```
[Unit]
Description=fikrimdir node
After=network-online.target

[Service]
User=fikrimdir
ExecStart=/usr/local/bin/fkmd -net mainnet -data /var/lib/fikrimdir-veri -listen 0.0.0.0:7717 -seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717,45.146.252.165:7717 -checkpoints /var/lib/fikrimdir-veri/kontrol-noktalari.txt -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
```

Then `sudo systemctl enable --now fikrimdir-node`.

**Check.** `./fkm status` shows the height and peer count; compare the height with <https://fikrimdir.com/api/v1/chain/status>: it should be equal or within a few blocks. The first sync can take minutes to hours depending on the chain size. Watch the disk with `df -h`. Even if the data directory is deleted, the chain downloads again from peers; what really matters is your wallet and your 24 words (they are separate, not in the node's data directory).

**Get listed.** If you run a public, always-on node and want to be added to the list as a starting peer (seed), email your address (`IP:7717`) to [iletisim@fikrimdir.com](mailto:iletisim@fikrimdir.com).

## Write an idea

```
./fkm mint -public -text "My idea is here."
```

If you do not pass `-public`, the idea is written encrypted (PRIVATE) by default. Use `-image` and `-audio` for image and audio, and `-ref` to reference other ideas. Run `./fkm` for all commands. A written idea is permanent on the chain and cannot be deleted.

## Honest limits

- The network is new and has few miners; in the first days the block time may be longer than the target (10 minutes). For valuable transactions wait for several block confirmations.
- This is the first release and the software has not yet been widely tested. Use it at your own risk.
- telif and patent are only unit names; they grant no legal copyright or patent registration and are not investment advice.
- To report a problem: [iletisim@fikrimdir.com](mailto:iletisim@fikrimdir.com).
