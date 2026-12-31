# kit-design-md 命令行工具

把本仓库的 134 份 DESIGN.md 通过 `go:embed` 编译进一个独立二进制。编译一次之后，在任何目录、任何机器上都能按需抽出设计规范，不需要带着整个仓库或来回拷贝文件。

## 编译

在仓库根目录执行一次：

```bash
go build -o kit-design-md .
```

生成的 `kit-design-md` 是单文件二进制，拷到哪都能用（体积约几 MB，因为内嵌了全部 134 份文档）。

## 用法

| 命令 | 作用 |
|------|------|
| `kit-design-md list` | 列出全部可用站点名 |
| `kit-design-md get <site>...` | 把对应 DESIGN.md 输出到 stdout，支持一次多个 |
| `kit-design-md <site>` | 同 `get <site>`，省略子命令 |
| `kit-design-md -h` | 使用帮助（`--help`、`help` 同效） |

输出一律走 stdout，用重定向落盘：

```bash
kit-design-md list                          # 看 134 个站点名，如 apple、linear、stripe
kit-design-md get apple > DESIGN.md         # 抽一份，存成项目根目录的 DESIGN.md
kit-design-md get linear vercel             # 一次抽多份（注意重定向会混在一起，多份建议分开执行）
kit-design-md linear > DESIGN.md            # 省略 get 的简写
```

典型工作流：在目标项目根目录里，选好风格，一条命令落盘，然后告诉 AI "参照 DESIGN.md 建页面"。

## 站点命名

站点名即仓库 `design-md/` 下的目录名，小写、无空格。几个特例：

- `mistral.ai`、`x.ai` 带点
- `bmw-m`、`dell-1996`、`nintendo-2001` 带连字符
- 记不清就 `kit-design-md list | grep 关键词`

## 错误处理

- 站点名不存在：报错并列出提示（退出码 1），不会输出半截文件
- 不带参数运行：等效于 `list`

## 自动发布

推送 `v` 开头的 tag 即触发 GitHub Actions 交叉编译 6 个平台组合（linux/darwin/windows × amd64/arm64），打包后自动创建 Release：

```bash
git tag v0.1.0
git push origin v0.1.0
```

产物为 `kit-design-md-<版本>-<系统>-<架构>.tar.gz`（Windows 为 .zip），附在 Release 页面。工作流见 `.github/workflows/release.yml`。

## 数据来源

内嵌内容即 `design-md/` 目录下的 `DESIGN.md` 文件（不含各站点的 README.md 与预览页）。仓库更新后重新 `go build` 即可刷新二进制内容。
