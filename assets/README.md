# LiveDoki 资源目录

| 用途 | 源文件 | 使用方式 |
| --- | --- | --- |
| 桌面应用 | `resources/`、`internal/icons/`、`internal/views/` 下的插画与动效 | Go 按平台内嵌。MyGo 从 `resources/icon.png` 生成系统图标。`mygo.json` 的 `resourcesExclude` 排除已经内嵌的散装副本，保留许可证。 |
| macOS 磁盘映像 | `packaging/darwin/` | Finder 背景的 SVG 原稿和两种分辨率的 PNG。 |
| Windows 安装器 | `packaging/windows/` | NSIS 脚本、向导页原稿、BMP 和 ICO。 |
| 官网 | `docs/` | 网页、字体、图标动画和 1080p 短片。构建脚本只复制清单中的公开文件。 |
| 三语 README | `assets/readme/` | 封面、徽章、下载按钮和致谢图。封面链接到对应语言的 4K 原片，正文用 GitHub 附件内嵌播放 1080p60 版本。 |
| 4K 宣传片 | Cloudflare R2 的 `livedoki-media` 私有桶 | 本地原片与对象路径均为 `video/2.0/{zh,ja,en}.mp4`。Git 只保存校验值，原片不进 Git 或 Pages 静态目录。 |
| 共用资源 | `assets/screenshots/`、`assets/features/`、`assets/credits/` | 官网与 README 复用截图、功能图标与致谢素材。桌面端只内嵌 `credits/credits.go` 列出的标识。 |

官网的六张页头插画取自 `internal/views/headings/`，字标字体取自 `resources/`。只需更新各自的源文件。所有命令都从仓库根目录执行。

| 操作 | 命令 |
| --- | --- |
| 重新渲染安装器美术和网站图标 | `scripts/render-artwork.sh` |
| 更新 README 徽章和致谢图 | `node scripts/render-readme-badges.cjs` |
| 从本机的公告快照生成三语截图 | `LIVE_CALENDAR_SHOTS=assets/screenshots go test -count=1 ./internal/views -run TestScreenshots` |
| 离线检查静态站点 | `bash scripts/build-site.sh --static` 会重建 `_site/`，跳过公告同步、发布记录和安装包镜像。 |
| 检查资源引用和官网版本列表 | `node --test scripts/*.test.cjs` |

[图标维护说明](../internal/icons/README.md)列出了重新采样图标所需的工具。应用、安装器和官网构建直接使用已入库的成品。插画重绘脚本另需本地设计源稿。预览、视频工程、提示词和构建产物都不进入资源目录。

## 视频托管

在三语 README 中，将各自的 GitHub 视频附件地址（`https://github.com/user-attachments/assets/…`）单独放在一个段落，前后各留一行空白。GitHub 会生成带播放控件的播放器。换片时同步更新 `scripts/assets.test.cjs` 中的语言和附件 ID 对照表，并检查 GitHub 渲染后的三个页面。视频附件无需提交到仓库。

官网贴纸短片由 Pages 直接提供。只有 `/video/2.0/*` 进入 Pages Function。生产环境通过 `wrangler.jsonc` 的 `TRAILERS` 绑定读取 R2，预览部署不绑定生产桶。不要开启整桶公开访问。

上传新片前，把三个原片按上表放到本机，并用 `shasum -a 256 video/2.0/*.mp4` 核对 `scripts/trailers.json`。用 Wrangler 4 登录官网所属账号后，运行 `node scripts/sync-trailers.cjs --remote`。脚本只上传缺失的对象，下载复核 SHA-256，发现同名不同内容时停止。更换影片请使用新的版本路径，并同步更新路由、清单和三语 README。

本地预览使用 `node scripts/sync-trailers.cjs --local .wrangler/state` 载入本地对象，再执行 `bash scripts/build-site.sh --static` 和 `wrangler pages dev _site --r2 TRAILERS=livedoki-media --persist-to .wrangler/state`。本地预览不需要云端权限。

## 自动检查和官网刷新

- `Checks` 在分支推送和 PR 时检查版本、资源、静态站点、Go 测试、MyGo、翻译和 Windows 编译。它不签名或发布应用。
- `Refresh site` 使用 GitHub Actions 的 `CF_DEPLOY_HOOK` 密钥请求 Pages 重建。每六小时检查一次，最近一小时已刷新则跳过。也可以从默认分支手动运行。
- 每次刷新后或跳过重复构建时，任务都会从三个官网视频地址各读取前 8 字节，检查分段响应和 MP4 文件头。
- 发布最新正式版时立即请求重建，跳过草稿和预发布。任务等待线上公告快照更新，并核对 macOS 和 Windows 两份更新清单。若超时，请先检查 Pages 部署日志和 Release 附件，再手动重试。
