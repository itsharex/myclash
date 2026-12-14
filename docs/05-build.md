# 构建与发布

## 环境

- Go 1.27
- MyGo 工具链：`go tool mygo`（版本跟随 `go.mod` 的 `github.com/egoist/mygo`）
- Windows 资源对象由 `go run ./internal/winres` 生成，不需要额外工具

## 日常构建

```bash
go tool mygo dev      # 开发运行
go tool mygo build    # 构建到 build/
go test ./internal/...
```

## 版本号

版本在 `mygo.json` 的 `version` 字段，资源文件也从它取值。发版流程：

1. 改 `mygo.json` 的 `version`。
2. `go run ./internal/winres -arch amd64,arm64`（重新生成资源对象）。
3. `git tag v<version>`，与 `mygo.json` 一致。

当前：`0.16.1`（MyGo 1.0 保留模式）。

## Windows 资源与清单（重要）

TUN 需要管理员权限，而界面与内核同进程，所以清单必须声明
`requireAdministrator`。资源对象由仓库内的生成器产生：

```bash
go run ./internal/winres -arch amd64,arm64
```

它会读取 `mygo.json`（名称、版本）和 `resources/icon.png`，生成

- `myclash_windows_amd64.syso`
- `myclash_windows_arm64.syso`
