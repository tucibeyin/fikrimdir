# 使用指南：写入、查询与验证想法

本页面通过**一个示例想法**（文字 + 音频 + 视频片段）演示如何使用 fikrimdir 网络：如何读取、收听和查询想法；如何证明它确实记录在链上；如何写入你自己的诗、歌曲、影片或帖子；以及如何使用代币。

## 什么是想法

写入链上的每一条记录都是一个**想法**，其全部内容都保存在交易内部；不存在单独的文件服务器。

| 组成部分 | 限制 |
|---|---|
| 文本 | 最多 10 KiB（UTF-8） |
| 公开备注 | 最多 512 字节（即使是加密想法，该备注仍对所有人公开） |
| 图片或视频片段 | 最大 12 MiB；支持 WebP、JPEG、PNG、GIF 或约 1 分钟的 WebM |
| 音频 | 最大 1 MiB；支持 Ogg/Opus 或 WAV |
| 引用（`-ref`） | 最多指向 16 个其他想法；用于影片、系列作品、合集与引证 |

每个想法都以两种模式之一写入。**PUBLIC** 想法对所有人公开：任何知道其 ID 的人都可以读取。**PRIVATE** 想法以加密形式写入（默认模式）：只有密钥持有者能够读取；如果所有者通过 `reveal` 将其公开，则所有人都可以查看。想法一经写入便无法删除或修改；如需更正，可写入一个新想法并引用旧想法。

## 它有什么用？一个现实世界的例子

一位创作者在社交媒体上分享了一部一分钟的短片。三周后，平台以“版权侵权投诉”为由下架了该视频；另一个人用自己的账号、署上自己的名字上传了同一个视频。这位创作者手里有什么？文件确实在他的电脑上，但他没有任何中立证据可以证明“这是我在某年某月某日最先创作的”。

如果这位创作者在分享之前就先把视频片段写入了链上，他就会拥有：

- **视频片段本身**：独立于任何平台、无法删除地保存在链上。
- **写入时间**：该记录进入的区块，以及其后追加并锚定到 Bitcoin 的区块。这一时间记录建立在数学之上，而非依赖我们的服务器。
- **写入所用密钥的归属**：只有该密钥的持有者才能为这条记录签名。
- **证明包**：发生争议时只需提交一个文件；对方可以在自己的电脑上用 `fkm verify-proof` 验证，无需信任我们。

同样的逻辑也适用于其他场景：

- **歌曲、诗歌或照片**：在公开发布前先写入链上，日后即可证明“我在那个日期就已经拥有它”。
- **商业秘密或发明**：以 PRIVATE 模式写入；内容经过加密，无人能读，但其存在与时间已获证明。需要时再通过 `reveal` 公开。
- **买卖交易**：所有权通过签名转让给他人，借助 `swap` 可按约定价格进行原子化交割。
- **合集与引证**：一部影片可以用 `-ref` 指向多个片段，清晰呈现各部分归谁所有。

**它不能做什么：** 区块链无法证明一个想法具有**原创性**。如果有人抢在原作者之前，把别人影片中的一段剪辑写入链上，这并不会让他成为该片段的真正所有者；这只表明“我最先将这些比特写入了链上”。链上记录不授予法定著作权或专利权；它是有力的**证据**，最终裁决仍由法院作出。因此，最佳用法是在公开发布前先记录自己的作品。

## 示例：在同一个想法中包含文字、音频与视频片段

本页面的示例是 `walk_away`：在一个想法中同时包含**文字**（拉丁文“lorem ipsum”占位文本）、**音频**（一段 110 秒的曲目）和**画面**（一段 11.7 秒的视频片段）。源文件为 `walk_away.mp3` 和 `walk_away.mp4`。由于链上仅接受 Ogg/Opus 或 WAV 音频以及 WebM 视频片段，因此需先进行格式转换：

```
ffmpeg -i walk_away.mp3 -c:a libopus -b:a 48k walk_away.ogg
ffmpeg -i walk_away.mp4 -an -c:v libvpx-vp9 -b:v 300k walk_away.webm
```

转换后音频为 730 KB，视频片段为 779 KB（上限分别为 1 MiB 和 12 MiB）。由于该大小的交易超过了 64 KiB，需要支付**手续费**：每交易字节至少 1 个最小单位，即约 0.016 TELIF。文本保存在 `lorem.txt` 文件中：

```
Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat.
```

```
fkm mint -public -fee 0.02 -note "示例：文字 + 音频 + 视频片段" -audio walk_away.ogg -image walk_away.webm < lorem.txt
```

该命令会输出一个**想法 ID**。这个想法已经写入并打包进第 102 号区块；其 ID 为 `667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac`。下方内容直接从链上读取并播放：

> Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat.

<video controls preload="metadata" src="/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/image#t=0.001"></video>

<audio controls preload="none" src="/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/audio"></audio>

- 文本：[/text](/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/text)
- 视频片段：[/image](/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/image)
- 音频：[/audio](/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/audio)

后续章节中的查询均以此想法为例。

## 查询：通过浏览器、命令行或你自己的节点

读取数据不需要账号或密钥。公共 API 位于 `https://fikrimdir.com/api/v1`：

| 你想查询的内容 | 接口路径 |
|---|---|
| 链状态（高度、想法数、对等节点） | `/chain/status` |
| 某个区块及其交易 | `/blocks/<高度>` |
| 某个想法的记录（模式、计数器、所在区块） | `/fikirler/<ID>` |
| 想法的内容（hex）及其包含的媒体类型 | `/fikirler/<ID>/content` |
| PUBLIC 纯文本 | `/fikirler/<ID>/text` |
| 音频或图片/视频片段 | `/fikirler/<ID>/audio`, `/fikirler/<ID>/image` |
| 证明包 | `/fikirler/<ID>/proof` |
| 某个地址的余额与想法 | `/addresses/<fkm1… 地址>` |
| Bitcoin 锚定记录 | `/anchors` |

示例：

```
curl https://fikrimdir.com/api/v1/chain/status
curl https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/text
```

`/content` 会以十六进制（hex）形式返回文本，并说明该想法是否包含音频、图片或引用。响应结构如下（较长字段已截断）：

```
{ "mode": "public", "revealed": false, "content_hash": "1c81c608…", "note": "c396726e…",
  "content": "4c6f72656d20697073756d20…", "has_image": true, "image_bytes": 779163,
  "has_audio": true, "audio_bytes": 730381, "refs": [] }
```

将十六进制转换为文本：

```
curl -s https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/content | jq -r .content | xxd -r -p
```

要查找某个区块中包含哪些想法，请查看 `/blocks/<高度>` 响应里交易输出中的 `fikir_id` 字段。响应中的金额均以最小单位表示：1 TELIF = 100,000,000 单位，因此区块奖励显示为 `4750000000000` 单位，即 47,500 TELIF。

如果你不想信任公共 API，可以运行**你自己的节点**（见[下载](/indir.html)）：节点会自行下载并验证所有区块，并在本地通过 `127.0.0.1:7718` 响应查询。如果想在不运行节点的情况下试用，请在 `fkm` 命令中加上 `-rpc https://fikrimdir.com/api/rpc`（输出标签为土耳其语）：

```
fkm status -rpc https://fikrimdir.com/api/rpc
yükseklik 75, fikir 1, mempool 0, eş 5
```

## 验证：这个想法真的在链上吗

**证明包**可以在不信任任何服务器的情况下证明某个想法已写入链上：其中包含该想法的交易、Merkle 路径、中间区块以及 Bitcoin 时间戳。将其下载并在你自己的电脑上验证：

```
curl -o proof.json https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/proof
fkm verify-proof proof.json
```

以下为该想法的真实输出（标签为土耳其语；该证明包是在覆盖此区块的 Bitcoin 锚定生成后下载的）。`çıpa`（锚定）一行表明，截至该区块的链状态已被盖戳锚定至 Bitcoin；使用 `ots verify` 可在 Bitcoin 网络上独立验证该时间戳。对于尚未完成锚定的新想法，这一行会显示“YOK”（无）：锚定每 36 个区块执行一次，确认需要数小时；之后重新下载证明包，其中就会包含该时间戳。即使没有锚定，链上证明（由工作量证明链接的区块）依然可以独立验证。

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

该命令不需要节点、不需要钱包，也不需要联网。它证明的是：这些比特是由该密钥写入其所在区块的，且包含该区块的链随后被盖上了 Bitcoin 时间戳。它不证明的是：该想法具有原创性或产生任何法定权利；链上仅呈现**已记录的所有权与时间**。浏览器钱包中也提供同样的功能：位于[钱包](/zh/wallet.html)页面的“下载并验证证明包”。

## 所有权：这个想法归谁所有？

每个想法的**所有者**都以公钥形式保存在记录中。要查询示例想法的所有者，并列出该所有者持有哪些想法：

```
curl -s https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac | jq -r .owner
b561775533fba3bd05ca0273a5943858a28a0ba60709482b0486b70aa4d28319

curl -s https://fikrimdir.com/api/v1/addresses/fkm1k4shw4fnlw3m6pw2qfe6t9pctz3g5zaxquy5s2cys6ms4fxjsvvshwk9pc | jq '.outputs[] | select(.fikir) | .fikir.id'
```

第一条命令返回 64 位**公钥**。同一公钥的人类可读形式即**地址**（`fkm1…`）：该想法的所有者是地址 `fkm1k4shw4fnlw3m6pw2qfe6t9pctz3g5zaxquy5s2cys6ms4fxjsvvshwk9pc`。`/addresses/<地址或公钥>` 两种格式均可接受；响应会显示余额（TELIF 和 PATENT）以及该公钥名下的每一项输出，其中携带想法的输出会填充 `fikir` 字段。该地址是一个在网络中出块的矿工账户：矿工奖励与该想法存放在同一个地址中。区块浏览器中的[地址查询](/zh/explorer.html)框也会显示同样的信息。

所有权通过**签名**变更：只有密钥持有者可以用 `fkm transfer` 转让该想法，或用 `fkm reveal` 将其公开；转让后，`/fikirler/<ID>` 响应中的 `owner` 会变为新公钥，想法的计数器加一。使用 `fkm list` 可列出你钱包中的想法。这里的所有权并非法律意义上的权利，而是**链上记录的所有权**：只有密钥持有者才能更改该记录。

### 它存放在哪个钱包里？

要确认某个想法是否**在你的钱包中**，请获取你钱包的地址，并与该想法的所有者进行比对。钱包由 24 个单词派生出的密钥组成；想法归属于哪个密钥，就存放在持有该密钥的钱包中。

```
fkm addr                                                  # 你钱包的地址
fkm list | grep 667ac34b6da59e89          # 该想法是否在此钱包中？
curl -s https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac | jq -r .owner
curl -s https://fikrimdir.com/api/v1/addresses/$(fkm addr) | jq -r '.outputs[] | select(.fikir) | .fikir.id'   # 该地址持有的所有想法
```

如果该想法在当前钱包中，`fkm list` 会打印对应行，否则返回为空。若该想法的所有者是地址 `fkm1k4shw4fnlw3m6pw2qfe6t9pctz3g5zaxquy5s2cys6ms4fxjsvvshwk9pc`，且你的 `fkm addr` 输出也是这个地址，那么该想法就在你的钱包里。在浏览器钱包中，同样的信息显示在[钱包](/zh/wallet.html)页面的“余额”区域：上方是你的地址，下方是你持有的想法列表（ID、模式、计数器）。如果不想打开钱包、只想查看某个地址的想法，可使用区块浏览器中的[地址查询](/zh/explorer.html)框。

## 快速开始：钱包与你的第一笔 telif

1. 从[下载](/indir.html)页面获取 `fkm` 程序并验证其校验和。
2. 创建钱包：`fkm new`。程序会提示设置口令，并输出**24 词恢复助记词**；请抄写在纸上并切勿向任何人泄露，我们也无法帮你找回。你的地址以 `fkm1…` 开头（可通过 `fkm addr` 查看）。
3. 如果你更倾向使用浏览器，[钱包](/zh/wallet.html)页面可完成同样操作；密钥绝不会离开浏览器。
4. 查询余额：`fkm balance`。新钱包余额为空。

**写入想法并不需要先拥有 telif：** 文本和小型图片（交易大小不超过 64 KiB）只需完成少量工作量证明。音频、视频片段和大型图片则需要支付**手续费**：每交易字节至少 1 个最小单位，即 1 MiB 约 0.01 TELIF，12 MiB 约 0.13 TELIF。获取第一笔 telif 的方式是挖矿（`fkmd -mine`，见[下载](/indir.html)）；之后就可以发送代币了：

```
fkm pay fkm1…recipient 1.5
fkm pay -asset patent fkm1…recipient 10
```

## 写入想法：四个示例

如果不加 `-public`，想法会以加密方式写入。以下示例均为 PUBLIC；写入的内容将永久保留，发送前请仔细核对。命令会输出一个**想法 ID**；所在区块被挖出后即告确定，随后即可通过上述地址读取。

**1. 一首诗**（纯文本；无需 telif）

```
fkm mint -public -note "秋日小诗" -text "落叶飘零，唯我独留。"
```

较长的诗可以从文件传入：`fkm mint -public -note "秋日小诗" < poem.txt`（文本从标准输入读取）。

**2. 一首歌**（歌词 + 音频）

先将音频转换为 Ogg/Opus 格式（需控制在 1 MiB 以内；约 1 分钟的音频使用 32 kb/s 即可）：

```
ffmpeg -i song.mp3 -t 60 -c:a libopus -b:a 32k song.ogg
fkm mint -public -fee 0.02 -note "歌曲，第 1 段" -audio song.ogg < lyrics.txt
```

**3. 一部影片的第一分钟**（视频片段 + 引用）

视频片段必须为 WebM 格式且不超过 12 MiB；请据此调整码率：

```
ffmpeg -i film.mp4 -t 60 -c:v libvpx-vp9 -b:v 1200k -c:a libopus -b:a 48k clip.webm
fkm mint -public -fee 0.2 -note "影片名称，第一分钟" -image clip.webm -text "导演手记与场景说明。"
```

如果你将一部影片拆分为多个部分，每个部分都是独立的想法；最后一个想法通过 `-ref` 引用各个部分（最多 16 个）：`-ref id1,id2,…`。引用并不携带原内容，而是**指向**它。

**4. 一条社交媒体帖子**（图片 + 文字 + 引证）

```
fkm mint -public -fee 0.01 -note "帖子，2026年12月22日" -image post.webp -text "帖子正文及其标签。" -ref 667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac
```

此示例通过 `-ref` 引用了此前写入的一个想法。将帖子写入链上可以证明你的帖子在当天、由该密钥创作并存在；即便平台封禁你的账号或删除帖子，这一事实也不会改变。

你也可以在[钱包](/zh/wallet.html)页面完成同样的操作：输入文字并选择你的图片、视频片段或音频文件；格式转换与 EXIF 清除均在浏览器内完成。

## 管理想法：读取、转让、公开、出售

```
fkm list                              # 钱包中的想法（ID、模式、计数器）
fkm show <想法ID>                     # 输出文本；将图片和音频导出为文件
fkm transfer <想法ID> fkm1…           # 将想法转让给另一个地址
fkm reveal <想法ID>                   # 将 PRIVATE 想法对所有人公开（不可撤销）
```

出售想法可使用**原子互换**；要么双方同时成交，要么都不生效。由买家生成出价，卖家签名，买家完成交易：

```
fkm swap-bid <想法ID> 5                   # 买家：出价 5 TELIF（offer.json）
fkm swap-accept offer.json                # 卖家：生成部分签名的交易（hex）
fkm swap-finish offer.json seller.hex     # 买家：签名并广播
```

每个想法都有一个**计数器**；在转让、公开等操作时，链会将其加一。读取和收听不会改变计数器。

## 发明类想法与 patent 代币

`fkm mint -bulus …` 会将想法写入**发明**类别；该操作会销毁 1 PATENT 并附加一个 20 年期限标记。patent 和 telif 仅仅是计量单位名称：它们并不赋予法定专利或著作权登记。如果你正考虑提交正式专利申请，请勿将想法以 PUBLIC 模式写入；详情请参阅[patent 白皮书](/whitepaper-patent.html)。

## 坦诚的局限说明

- 写入的想法既无法删除也无法修改。PUBLIC 想法是所有人都能永久读取的记录。
- PRIVATE 想法的密钥由你自己保管：一旦丢失恢复助记词，任何人都无法访问该想法，我们也无法帮你找回。没有人会向你索要该助记词；任何索要者都是骗子。
- 网络尚处早期阶段；初期出块时间可能长于目标值（10 分钟）。区块确认后，想法 ID 即告最终确定。
- 链仅保存所有权与时间记录；并不判定想法的原创性或提供法律保护。
- 问题与反馈：[iletisim@fikrimdir.com](mailto:iletisim@fikrimdir.com)。源代码：[GitHub](https://github.com/tucibeyin/fikrimdir)（MIT）。
