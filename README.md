<div align="center">

# XCAI-RHPool

**把 RunningHub 快捷创作的图像模型，封装成本机 OpenAI 兼容接口**

自带账号池、团队积分计费和 Web 控制台，Photoshop 插件、脚本或任意 OpenAI 客户端把渠道地址指向本机即可出图。

[![Release](https://img.shields.io/github/v/release/xiaoche0907/xcai-rhpool?color=4f46e5)](https://github.com/xiaoche0907/xcai-rhpool/releases)
[![Platform](https://img.shields.io/badge/platform-Windows%20x64-0078D6)](#系统要求)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8)](https://go.dev)

[下载安装包](https://github.com/xiaoche0907/xcai-rhpool/releases/latest) · [快速上手](#快速上手) · [接口说明](#接口说明) · [常见问题](#常见问题)

</div>

---

## 项目介绍

XCAI-RHPool 是一个运行在本机的反向代理网关。它把 RunningHub「快捷创作」里的图像模型统一封装成 OpenAI 兼容的 `/v1/images/*` 接口，并内置了多账号池、团队积分计费和控制台。

之所以需要它：RunningHub 的图像能力走的是自己的一套质检/创作链路，鉴权方式、参数命名、轮询协议都跟 OpenAI 不兼容，现成的 AI 客户端接不上。这个网关做的事情就是把这层差异抹平——对外只暴露标准的 OpenAI 图像接口，对内负责登录态维护、账号轮转、计费主体选择、参数映射和结果回传。

典型用法是配合 Photoshop 的生图插件：插件把选区当作参考图发 `POST /v1/images/edits`，网关返回图片地址，插件贴回画布。

## 主要功能

| 模块 | 用途 |
| --- | --- |
| 图像生成 | `POST /v1/images/generations`，文本提示词直接出图 |
| 图生图 / 选区重绘 | `POST /v1/images/edits`，支持参考图与蒙版，PS 插件回贴主链路 |
| 模型目录 | `GET /v1/models` 列出 27 个可用图像模型及其参数协议 |
| 真实比例与分辨率 | 按每个模型自身的字段下发（`width/height`、`aspectRatio+resolution`、像素串 `size`），不做一套参数套所有模型 |
| 账号池 | 多账号轮转、失败自动换号重试、并发控制 |
| 扫码 / 验证码登录 | 控制台内完成微信扫码或手机号登录，自动落库 token 与浏览器指纹 |
| 团队积分计费 | 请求头携带 `X-Team-Id` 走团队钱包；扫码登录后自动绑定所属团队空间 |
| 空间切换 | 号池里按账号在「个人 / 团队」之间切换，团队列表从上游实时拉取 |
| Web 控制台 | 号池、API Key、任务队列、运行日志、余额刷新 |
| Windows 安装包 | 图形安装向导 + 托盘管理器，内嵌前端，无需 Go / Node 环境 |
| 视频链路 | `POST /v1/videos` 保留原有 WebApp 异步生视频能力 |

## 系统要求

- **安装包**：Windows 10 / 11 x64，无需管理员权限，无需额外运行库。
- **扫码登录**：本机需有 Microsoft Edge（系统自带）或 Google Chrome。
- **从源码构建**：Go 1.26+，Node.js 18+（仅构建前端时需要）。

## 下载与安装

1. 到 [Releases](https://github.com/xiaoche0907/xcai-rhpool/releases/latest) 下载 `RH2API-Setup-v1.0.0.exe`。
2. 双击运行，按向导点「下一步」。第一步选择安装范围：「仅为我安装」不需要管理员权限，装到 `%LOCALAPPDATA%\Programs\RH2API`；「为所有用户安装」装到 `Program Files`，需要管理员授权。
3. 接着选择安装目录、是否创建桌面快捷方式、是否开机自启。
4. 完成页勾选「立即启动」，托盘出现管理器图标，浏览器自动打开控制台的「创建管理员」页面。
5. 填一个账号和密码（账号≥3 位，密码≥6 位），点「创建管理员并进入控制台」。第一个创建的账号就是管理员，创建后自动登录。

> 安装包没有代码签名，首次运行 Windows SmartScreen 会提示「未知发布者」，点「更多信息 → 仍要运行」即可。

### 托盘管理器

程序常驻系统托盘，关掉浏览器不影响服务运行。图标绿色表示服务运行中，灰色表示已停止，鼠标悬停可看到当前地址。

右键菜单提供：打开控制台、启动服务、停止服务、查看运行日志、打开安装目录、开机自动启动、退出管理器。「停止服务」只结束本安装目录下的实例，不影响同机其它副本。

安装器基于 Inno Setup，支持标准命令行参数，便于批量部署：

```powershell
RH2API-Setup-v1.0.0.exe                                  # 交互安装
RH2API-Setup-v1.0.0.exe /VERYSILENT                      # 静默安装，默认值
RH2API-Setup-v1.0.0.exe /CURRENTUSER /DIR="D:\RH2API"    # 当前用户 + 指定目录
RH2API-Setup-v1.0.0.exe /ALLUSERS                        # 为所有用户安装
```

卸载走「设置 → 应用」，或运行安装目录下的 `unins000.exe`。卸载只删程序文件，`data` 目录（账号、Key、任务记录）和 `.env` 会保留。

再次运行安装包即为升级：会停掉旧进程、替换程序，`.env` 与 `data` 目录全部保留。

## 快速上手

**第零步，创建管理员。** 首次打开控制台会进入「创建管理员账号」页面，填账号和密码即可，创建后自动登录。

**第一步，登录账号。** 控制台 → 号池管理 → 扫码登录，用手机微信扫码或手机号验证码登录 RunningHub。登录成功后网关会读取 token 并自动绑定你所属的团队，后续出图默认走团队积分。

**第二步，创建 API Key。** 控制台 → API Key → 新建，复制 `rh_` 开头的明文 Key。

**第三步，客户端填地址。** 渠道地址填 `http://127.0.0.1:8088`。注意**不要加 `/v1`**，客户端会自动拼接；多写一层会变成 `/v1/v1` 报错。

> 忘记管理员密码：在安装目录执行 `.\rh2api.exe -reset-admin`，会打印新生成的随机密码。

## 接口说明

### 生成图像

```bash
curl http://127.0.0.1:8088/v1/images/generations \
  -H "Authorization: Bearer $RH2API_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "seedream-v5.5",
    "prompt": "极简风格的咖啡杯产品图，白色背景，柔光",
    "size": "1728x2304",
    "n": 1
  }'
```

### 图生图 / 选区重绘

```bash
curl http://127.0.0.1:8088/v1/images/edits \
  -H "Authorization: Bearer $RH2API_API_KEY" \
  -F model="seedream-v5.5-image-to-image" \
  -F prompt="把背景换成海边日落" \
  -F image=@./selection.png
```

### 其他端点

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/v1/models` | 可用模型列表 |
| GET | `/v1/models/{id}` | 单个模型的完整参数协议、别名与用法 |
| GET | `/v1/images/{id}` | 轮询异步图像任务 |
| POST | `/v1/videos` | 提交异步视频任务 |
| GET | `/v1/videos/{id}` | 轮询视频任务 |
| GET | `/health` | 健康检查 |

参数细节见 [`docs/API.md`](docs/API.md)，模型字段快照见 [`docs/image-models.md`](docs/image-models.md)。

## 支持的模型

完整 27 个模型的 id、参数与能力以 `GET /v1/models` 返回为准，下面按系列归类：

| 系列 | 代表模型 | 尺寸字段 |
| --- | --- | --- |
| Seedream | `seedream-v5.5`、`seedream-v5-pro`、`seedream-v5-flash`、`seedream-v5-lite`、`seedream-v4.7`、`seedream-v4` | `width` + `height` |
| 即梦 | `bytedance-jimeng-4.6` | `width` + `height`（字符串） |
| Nano Banana | `nano-banana-2.1-official-stable`、`nano-banana2-gemini31flash-official-stable`、`nano-banana-pro-official-stable` | `aspectRatio` + `resolution` |
| GPT Image | `gpt-image-2.6-sunburst-official-stable`、`gpt-image-2.5-sunburst-official-stable`、`gpt-image-2-official-stable` | 2.6 用像素串 `size`；2.5/2.0 用 `aspectRatio` + `resolution` |
| Kling | `kling-v4-image`、`kling-v4-long-image` | `resolution`（长图仅 `length` + `resolution`） |
| xAI | `xai-grok-imagine-image-official-stable`、`xai-rhart-imagine-image-quality-official-stable` | `aspectRatio` + `resolution` |

### 尺寸是怎么处理的

不同模型对「尺寸」的表达完全不同，网关按模型协议分别映射，并在下发前做两件事：

- **比例就近匹配**：请求的比例不在模型支持列表里时，取最接近的一档，而不是直接报错。
- **像素对齐**：宽高统一向下取 16 的倍数，避免上游因非对齐尺寸拒绝任务。

因此同一个 `size` 在不同模型上得到的实际像素可能不同，这是模型能力差异，不是网关改写。

## 配置项

配置文件为安装目录下的 `.env`，修改后重启程序生效。

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `RH2API_ADDR` | `127.0.0.1:8088` | 监听地址。局域网访问改成 `:8088` |
| `RH2API_DATA_DIR` | `./data` | 数据库与上传文件目录 |
| `RH2API_WEB_DIR` | `./web/dist` | 控制台静态文件目录 |
| `RH2API_ADMIN_USER` | `admin` | 控制台管理员账号（仅当下面配置了密码时用于自动建号） |
| `RH2API_ADMIN_PASSWORD` | 空 | 留空则由控制台首次打开时注册管理员；填写则启动时自动建该账号（服务器/容器部署用） |
| `RH2API_BASE_URL` | `https://www.runninghub.cn` | 上游站点地址 |
| `RH2API_WEBAPP_ID` | `2099427470494662657` | 快捷创作应用 ID |
| `RH2API_WORKERS` | `2` | 任务并发数 |
| `RH2API_SUBMIT_GAP_SEC` | `3` | 同账号两次提交的最小间隔（秒） |
| `RH2API_UPLOAD_KEEP_HOURS` | `24` | 本地上传文件保留时长 |
| `RH2API_POLL_AUTH` | `apikey` | 轮询鉴权方式：`apikey` 或 `at` |
| `RH2API_SUBMIT_MODE` | `webapp` | 提交通道：`webapp` / `qc` / `qc_free` / `qc_free_image` |
| `RH2API_BROWSER_PATH` | 自动探测 | 扫码登录使用的浏览器路径 |

## 从源码构建

```bash
# 后端
go mod tidy
go build -o bin/rh2api.exe ./cmd/runninghub2api

# 前端
cd web && npm install && npm run build && cd ..

# 本地运行（需要 .env）
go run ./cmd/runninghub2api
```

开发模式下前端可单独跑热更新：`cd web && npm run dev`，Vite 会把请求代理到 `:8088`。

### 打包 Windows 安装包

安装包用 [Inno Setup](https://jrsoftware.org/isinfo.php) 6 生成，脚本在 `installer/installer.iss`。

```powershell
.\build_setup.ps1              # 完整构建：前端 → 主程序 → 托盘管理器 → 安装包
.\build_setup.ps1 -SkipWeb     # 跳过前端构建
```

需要 Go、Node 和 Inno Setup（默认找 `tools\InnoSetup\ISCC.exe`，也可改脚本里的路径）。产物是 `dist\RH2API-Setup-v1.0.0.exe`，最终用户机器上不需要 Go 或 Node。

### 服务器部署

Linux 下可直接用二进制 + systemd 部署（`deploy/` 目录内有 unit 与安装脚本），或用 `docker compose up -d --build`。对外暴露时建议用 Nginx/Caddy 反代并开启 HTTPS。

## 目录结构

```
cmd/runninghub2api/   主程序入口
cmd/tray/             托盘管理器（状态、启停、首次初始化）
internal/httpapi/     HTTP 路由、OpenAI 兼容层、模型参数映射
internal/provider/    上游 RunningHub 客户端（鉴权、QC、WebApp）
internal/store/       SQLite 数据层
internal/accounts/    账号池、登录与会话续期
internal/tasks/       任务队列与轮询 worker
web/                  Vue 3 控制台
docs/                 接口文档与模型字段快照
```

## 常见问题

**PS 插件报 `Failed to parse URL`**
渠道地址漏了协议头。填 `http://127.0.0.1:8088`，不要只填 `127.0.0.1:8088`。

**报 `Unexpected token '<'`**
请求打到了控制台的静态文件兜底，返回了 HTML。通常是地址多写了 `/v1` 或者端口不对，核对渠道地址。

**报 `HTTP 405`**
客户端在走 `/v1/images/edits` 而网关版本过旧。升级到 v1.0.0 及以上。

**报「积分不足」**
账号没有绑定团队，走到了个人余额（通常为 0）。控制台 → 号池管理 → 操作 → 空间，选择团队即可；重新扫码登录也会自动绑定。

**端口 8088 被占用**
启动时会自动从 8089 起找一个空闲端口，实际地址以托盘悬浮提示或控制台概览里的为准，也可以看 `.env` 里的 `RH2API_ADDR`。

**服务起不来**
看安装目录下 `logs/start.err.log`，绝大多数是端口占用或数据目录权限问题。也可以用托盘的「启动服务」重试一次。

**忘记管理员密码**
在安装目录执行 `.\rh2api.exe -reset-admin`，会打印新生成的随机密码。想指定账号就加用户名：`.\rh2api.exe -reset-admin 账号名`。

## 免责声明

本项目是非官方第三方工具，与 RunningHub 官方无任何隶属或授权关系。所有模型能力、积分消耗与账号风控均由上游平台决定。

请仅用于个人学习与自用，遵守上游平台的服务条款与所在地区法律法规。因使用本工具导致的账号封禁、积分损失或其他后果由使用者自行承担。项目不提供任何账号、积分或绕过平台限制的能力。

## 致谢

部分控制台交互与开源推广实践参考了 [chatgpt2api](https://github.com/yukkcat/chatgpt2api)。