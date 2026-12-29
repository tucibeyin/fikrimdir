# 挖矿与下载

本页面提供加入 fikrimdir 网络所需的两个程序：**fkmd**（节点与矿工）和 **fkm**（钱包与命令行工具）。每个压缩包中都同时包含这两个程序。该网络无需许可：不需要向任何人申请权限或注册账号。

## 如何获得你的第一笔 telif

telif **不进行分发**，区块是其唯一来源。获取第一笔 telif 的方式是挖矿：找到区块的矿工会将区块奖励（目前为 47,500 TELIF）收入自己的地址；奖励在 100 个区块后方可花费。Argon2id 每次尝试都需要 16 MiB 内存，因此普通处理器即可胜任，显卡或专用硬件不具备优势。

小型想法（文本和小型图片，不超过 64 KiB）不需要 telif，只需完成少量工作量证明即可。也就是说，你不必先挖出 telif 才能开始写入想法。

## 下载

| 系统 | 文件 | SHA-256 |
|---|---|---|
| Linux (x86-64) | [fikrimdir-linux-amd64.tar.gz](/indir/fikrimdir-linux-amd64.tar.gz) | `707b546d91c3c8f0e3aba340a17fb785f111d15b219eab88289b6ddb615107bf` |
| Linux (ARM64) | [fikrimdir-linux-arm64.tar.gz](/indir/fikrimdir-linux-arm64.tar.gz) | `b6af46c90bd01fbe6940a54a1058c1369234b09f859d6e47bb4edead64aeb99e` |
| macOS (Apple Silicon) | [fikrimdir-darwin-arm64.tar.gz](/indir/fikrimdir-darwin-arm64.tar.gz) | `d2a4e67ec2e510129d1b4281a3225875d14fb501eddbe2bc99bb854ee4c7afc5` |
| macOS (Intel) | [fikrimdir-darwin-amd64.tar.gz](/indir/fikrimdir-darwin-amd64.tar.gz) | `2246e8d1a6be532357ff7de8cd5ba45ed1cced6cc2a651e5db824e5686ae9a53` |
| Windows (x86-64) | [fikrimdir-windows-amd64.zip](/indir/fikrimdir-windows-amd64.zip) | `2458b0e23f85b02c96efd7aa5b99118965208597391b18d7b9cfb2743516cf6a` |

版本：2026-12-29（新增 `fkm` 命令 `list`/`balance`/`show`/`verify-proof`、安全钱包文件创建、支持多个 `-checkpoints-url` 备用源）。所有摘要汇总在单个文件中：[SHA256SUMS](/indir/SHA256SUMS)（签名：[SHA256SUMS.sig](/indir/SHA256SUMS.sig)）。

## 验证：防范仿冒软件

请仅从 **fikrimdir.com** 下载。搜索结果、广告、电子邮件或聊天中出现的相似域名（例如 fikrimdir、fikirmdir、fikrimdir.net）均不属于我们。我们绝不会向你索要 24 词恢复助记词、密码或私钥；任何索要者都是骗子。

**1. 校验和。** 确认文件在下载过程中未受损：Linux 上运行 `sha256sum -c SHA256SUMS`，macOS 上运行 `shasum -a 256 -c SHA256SUMS`，Windows 上运行 `certutil -hashfile fikrimdir-windows-amd64.zip SHA256`（输出值必须与上表一致）。

**2. 签名。** 摘要文件 [SHA256SUMS](/indir/SHA256SUMS) 使用我们的密钥进行了签名（[SHA256SUMS.sig](/indir/SHA256SUMS.sig)）。即使服务器遭到入侵，攻击者也无法伪造有效签名，因此这才是真正的安全保障。使用 Linux、macOS 和 Windows 10+ 自带的 `ssh-keygen` 即可验证：

```
curl -O https://fikrimdir.com/indir/SHA256SUMS
curl -O https://fikrimdir.com/indir/SHA256SUMS.sig
curl -o allowed_signers https://fikrimdir.com/indir/allowed_signers
ssh-keygen -Y verify -f allowed_signers -I fikrimdir -n fikrimdir-release -s SHA256SUMS.sig < SHA256SUMS
```

输出必须以 `Good "fikrimdir-release" signature` 开头。签名密钥（ed25519）指纹为：

```
SHA256:tF3I8bUZy5tyhdm11w0SdGnmAUJJStR2UEJ5hPXrBuU
```

`allowed_signers` 文件的唯一一行内容如下；请与本页面或其他渠道（例如通过 [iletisim@fikrimdir.com](mailto:iletisim@fikrimdir.com) 核实）进行比对：

```
fikrimdir namespaces="fikrimdir-release" ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIDb7AOQZrcpFqXRxYZKY4dE9a7hARAsJBVJbBdL702TL
```

这些程序目前尚未经过操作系统代码签名（无 Apple/Microsoft 代码签名）：macOS 首次启动时可能会弹出警告（可运行 `xattr -d com.apple.quarantine fkm fkmd`），Windows SmartScreen 可能会提示“未知发布者”。因此，上述两步验证尤为重要。

## 源代码与自行编译

全部源代码均已公开（MIT 许可证）：<https://github.com/tucibeyin/fikrimdir>。本版本的二进制文件编译自提交 `b81198d`。如果你愿意，可以审阅代码并自行编译（需要 Go 1.24）：

```
git clone https://github.com/tucibeyin/fikrimdir
cd fikrimdir/chain
go test ./...
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkmd ./cmd/fkmd
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkm  ./cmd/fkm
```

你自己编译出的二进制文件会按照完全相同的规则加入同一个网络。共识规则详见[协议白皮书](/whitepaper.html)。

## 创建钱包

```
./fkm new
```

程序会要求输入密码，并输出**24 词恢复助记词**。请抄写在纸上并切勿向任何人泄露：一旦丢失，任何人都无法访问你的 telif 和想法，我们也无法帮你找回。命令输出的最后一行就是你的地址（`fkm1…`）；之后也可以通过 `./fkm addr` 查看。钱包文件经密码加密后保存在 `~/.fkm/wallet.json`。

## 运行节点与矿工

```
./fkmd -net mainnet -data ./fikrimdir-data \
  -seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717,45.146.252.165:7717 \
  -mine -miner fkm1...youraddress
```

- `-miner` 是接收区块奖励的地址。
- 节点会从对等节点下载整条链并进行验证；首次同步可能需要一段时间。可在另一个窗口运行 `./fkm status` 查看状态（区块高度、对等节点数量）。
- 如需让他人连接到你的节点，请添加 `-listen 0.0.0.0:7717` 并开放 7717/tcp 端口；如果你位于路由器/调制解调器之后，则无需设置，挖矿仍可正常工作。
- 如需启用与 Bitcoin 锚定绑定的检查点，可添加 `-checkpoints ./checkpoints.txt -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints`。
- 关闭节点前请按 Ctrl+C 正常停止；只要数据目录未被删除，下次启动会从上次中断处继续。

查看余额请运行 `./fkm balance`。如果你不想运行自己的节点、只想使用钱包，请在 `fkm` 命令中加上 `-rpc https://fikrimdir.com/api/rpc`。

## 运行保存整条链的节点（归档节点）

网络的存续需要持有完整区块链副本的节点；运行此类节点不需要挖矿。全节点会下载所有区块（包括想法的文本、图片和音频内容），按规则验证并完整保存，不做裁剪。同时，你也可以在不信任任何人的情况下验证自己想法的证明。

**磁盘。** 目前整条链仅有几 MB。后续增长取决于网络使用量：若以纯文本想法为主，每年仅需数 GB；随着图片、音频和视频片段增多，可能达到数百 GB；由于单区块上限为 16 MiB，理论上限约为每年 840 GB。如需搭建长期归档节点，建议至少从 100 GB 磁盘起步并持续观察增长情况。内存 1 GB（配合 swap）即可运行，2 GB 更为宽裕。对 CPU 要求不高（每个区块仅需一次 16 MiB 的 Argon2id 验证）。

**命令**（不开启挖矿；配合 `-listen` 并开放 7717/tcp 端口后，其他人也可以从你这里下载链数据；如果位于家用路由器后，这两项设置可省略）：

```
./fkmd -net mainnet -data /var/lib/fikrimdir-veri \
  -listen 0.0.0.0:7717 \
  -seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717,45.146.252.165:7717 \
  -checkpoints /var/lib/fikrimdir-veri/kontrol-noktalari.txt \
  -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints
```

**保持后台常驻运行（Linux，systemd）。** 创建 `fikrimdir` 用户及数据目录后，配置 `/etc/systemd/system/fikrimdir-node.service` 文件：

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

然后执行 `sudo systemctl enable --now fikrimdir-node`。

**检查状态。** `./fkm status` 会显示区块高度和对等节点数；请将高度与 <https://fikrimdir.com/api/v1/chain/status> 对比，应一致或仅相差几个区块。首次同步视链的大小可能需要几分钟到几小时。请用 `df -h` 监控磁盘空间。即使数据目录被删除，区块链也可以从对等节点重新下载；真正重要的是你的钱包和 24 词助记词（它们独立存放，不在节点的数据目录中）。

**加入种子节点列表。** 如果你运行着一个公开且持续在线的节点，并希望作为初始种子节点（seed）加入列表，请将你的地址（`IP:7717`）发送至 [iletisim@fikrimdir.com](mailto:iletisim@fikrimdir.com)。

## 写入想法

```
./fkm mint -public -text "我的想法在这里。"
```

如果不加 `-public`，想法默认以加密形式（PRIVATE）写入。图片和音频使用 `-image` 和 `-audio`，引用其他想法使用 `-ref`。运行 `./fkm` 可查看全部命令。写入链上的想法永久保存，无法删除。

## 坦诚的局限说明

- 网络尚处早期，矿工较少；初期出块时间可能长于目标值（10 分钟）。对于重要交易，请等待多个区块确认。
- 这是首个版本，软件尚未经过大规模充分测试。请自行承担使用风险。
- telif 和 patent 仅仅是计量单位名称；不授予法定著作权或专利登记，也不构成投资建议。
- 问题反馈请发送至：[iletisim@fikrimdir.com](mailto:iletisim@fikrimdir.com)。
