# secretgrate

在 CI 中运行的密钥扫描器。扫描工作区（以及可选的 git 历史），识别固定格式的凭据
（AWS access key、私钥头、Slack/GitHub token）与 base64 高熵串，输出 SARIF，
支持 allowlist、baseline 抑制和脱敏展示。

设计口径见 [`docs/scan-design.md`](docs/scan-design.md)。本文只描述用法。

## 构建与测试

```sh
go build ./...
go test ./...
```

仅依赖 Go 标准库。

## 运行

```sh
go run ./cmd/secretgrate -root . -format text
go run ./cmd/secretgrate -root . -format sarif -out report.sarif
```

常用参数：

| 参数 | 说明 |
|---|---|
| `-root` | 扫描根目录，默认 `.` |
| `-config` | JSON 配置文件路径 |
| `-baseline` | baseline 文件路径，覆盖配置中的值 |
| `-write-baseline` | 把当前发现写入 baseline |
| `-format` | `text` 或 `sarif`，默认 `text` |
| `-out` | 报告输出文件，默认标准输出 |

## 配置

```json
{
  "allowlist": ["aws-access-key:<sha256-hex>", "<sha256-hex>"],
  "baseline": ".secretgrate-baseline.json",
  "entropy": { "minLength": 16, "threshold": 3.5, "prefixes": ["AKIA"] },
  "exclude": ["third_party"],
  "maxFileBytes": 1048576
}
```

## 目录结构

```
cmd/secretgrate/     命令行入口
internal/detector/   正则检测器、熵检测器、重叠消解、allowlist
internal/scan/       目录遍历、文件读取、扫描流水线
internal/report/     脱敏、SARIF、文本输出
internal/baseline/   baseline 读写与抑制
internal/config/     配置加载
```

## 退出码

| 情况 | 退出码 |
|---|---|
| 无未抑制发现 | 0 |
| 存在未抑制发现 | 1 |
| 运行错误 | 2 |
