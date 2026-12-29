# fikrimdir

> fikrimdir 是一个无需许可的工作量证明（PoW）账本，想法（文字、图像、音频与短视频）可以公开（PUBLIC）或加密（PRIVATE）形式写入链上。主币名为 telif，创始人笔名为 Fuli。本系统仅生成“链上所有权与时间记录”，不能替代法定专利、版权登记或法律意义上的产权转让。

核心事实：
- 区块链：从零编写的 UTXO 模型，Argon2id（内存密集型）工作量证明，目标出块时间 10 分钟。主网已上线。
- telif：代码 TELIF；初始区块奖励 47,500，每 210,000 个区块减半一次，降至 100 后永久恒定（无固定总上限，通胀率趋近于零）；10.5 亿创始人份额分 4 期锁定。
- patent：代码 PATENT；第二币种，用于发明类想法。初始区块奖励 4,750（telif 的十分之一），减半周期相同，降至 10 后永久恒定。写入发明类想法会销毁 1 PATENT 申请费；发明记录附带 20 年期限标记（仅为标记，并非法定保护期）。1.05 亿创始人份额分 4 期锁定。
- 想法：最多 10 KiB 文字、最多 12 MiB 图像或约 1 分钟视频片段、1 MiB 音频。PRIVATE 想法以密文写入，并可通过 REVEAL 不可逆地公开；想法可通过原子交换以 telif 自由转让。
- 不可篡改性：想法一经写入即永久留存（UPDATE 已禁用）；如需修正，可写入一条引用旧想法的新想法。
- 每个想法都有链上计数器（记录转让与公开次数）。
- 密钥始终由用户掌管：签名与加密均在本地完成。
- 每 36 个区块（约 6 小时）通过 OpenTimestamps 将链状态锚定至 Bitcoin。

## 文档
- [全部文档合集 (llms-full.txt)](https://fikrimdir.com/zh/llms-full.txt)：所有可用文档的纯文本连续汇总
- [协议白皮书 (HTML)](https://fikrimdir.com/zh/whitepaper.html)：完整协议说明。纯文本：[whitepaper.md](https://fikrimdir.com/zh/whitepaper.md)
- [telif coin 白皮书](https://fikrimdir.com/zh/whitepaper-telif.html)：telif 的数学模型（发行、尾部奖励、通胀、ASERT、安全性；公式与图表）
- [patent coin 白皮书](https://fikrimdir.com/zh/whitepaper-patent.html)：patent 的数学模型（分资产守恒、申请费与销毁、期限标记、优先权）
- [源代码 (GitHub, MIT)](https://github.com/tucibeyin/fikrimdir)：chain/ (Go)、backend/、frontend/、docs/
- [挖矿与下载](https://fikrimdir.com/zh/indir.html)：fkmd（节点/矿工）与 fkm（钱包）二进制文件、sha256 校验和、快速上手、运行完整归档节点（磁盘、命令、systemd）
- [使用指南](https://fikrimdir.com/zh/howto.html)：以一条真实示例想法（文字+音频+视频）完整演示：阅读、收听、API 查询、验证证明包，以及写入诗歌、歌曲、影片或帖子、转让与原子交换
- [创始想法](https://fikrimdir.com/zh/kurucu-fikir.html)：项目创立的初衷

## 工具
- [首页](https://fikrimdir.com/zh/)：总览、常见问题、挖矿说明
- [区块链实时摘要](https://fikrimdir.com/zh/zincir)：实时高度、最新区块、想法数量、Bitcoin 锚点；无脚本 HTML，携带 `Accept: text/markdown` 返回 Markdown
- [区块浏览器](https://fikrimdir.com/zh/explorer.html)：区块、地址、想法查询（只读，需要脚本）
- [浏览器钱包](https://fikrimdir.com/zh/wallet.html)：无需账号，24 个助记词，密钥永不离开浏览器（WebAssembly）。命令行钱包见下载页面（`fkm new`）。目前尚无想法分享社区（会员系统）。

## 联系方式
- 电子邮件：iletisim@fikrimdir.com

## 注意事项
- 不构成投资建议；telif 的价值不作任何保证。
- 语言：中文（简体）。以土耳其语版本为权威文本：https://fikrimdir.com/llms.txt
