# fikrimdir

[English](../README.md) · [Türkçe](README.tr.md) · [Deutsch](README.de.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · **中文**

面向想法的区块链。一个无需许可、基于工作量证明（proof-of-work）的 UTXO 账本：文字、图像、音频与短视频等想法可以公开或加密写入链上，由持有者的密钥掌管，并可自由转让。

- 官方网站与实时区块浏览器：<https://fikrimdir.com/zh/>
- 网络名：**fikir**，主币：**telif** (`TELIF`)，第二币种：**patent** (`PATENT`)。这些仅为协议内的单位名称，不构成法定版权或专利登记，亦不构成投资建议。
- 技术白皮书（数学模型）：[`docs/`](.) 与 <https://fikrimdir.com/zh/whitepaper.html>
- 下载与挖矿指南：<https://fikrimdir.com/zh/indir.html>（校验和均经 `ed25519` 签名）

## 仓库结构

| 目录 | 内容 |
|---|---|
| `chain/` | Go 区块链核心库：共识机制、UTXO 与想法状态、节点/矿工（`fkmd`）、命令行钱包（`fkm`）、浏览器钱包（`WASM`） |
| `backend/` | FastAPI：公开 `/api/v1` 接口、钱包 RPC 代理、Bitcoin 锚定（`OpenTimestamps`） |
| `frontend/` | 静态网站、区块浏览器与浏览器钱包 |
| `docs/` | 白皮书源码（Markdown + KaTeX）与静态网站构建工具 |
| `deploy/` | 部署、nginx、systemd 与监控参考配置 |

## 编译与测试

```bash
cd chain
go test ./... -race
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkmd ./cmd/fkmd
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkm  ./cmd/fkm
```

运行节点 / 挖矿：

```bash
./fkmd -net mainnet -data ./data \
  -seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717,45.146.252.165:7717 \
  -checkpoints ./data/checkpoints.txt \
  -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints \
  -mine -miner <fkm1… 地址>
```

共识规则详见 [`docs/whitepaper.zh.md`](whitepaper.zh.md)（权威原文为土耳其语版本：[`docs/whitepaper.tr.md`](whitepaper.tr.md)）。任何涉及共识代码的改动都必须附带测试向量并遵循硬分叉规范。

## 安全

如需报告安全漏洞，请查看 [security.txt](https://fikrimdir.com/.well-known/security.txt) 或发送邮件至 `iletisim@fikrimdir.com`。请先私下披露。

## 许可证

MIT — 详见 [LICENSE](../LICENSE).
