# runninghub2api 调用说明

控制台侧栏「API 说明」可查看可复制示例（会带上当前 API Key）。

## 鉴权

| 场景 | Header |
|------|--------|
| 控制台 | 登录后 Session（`Authorization: Bearer <session>`） |
| 下游 / 推送账号 | `Authorization: Bearer <RH2API_API_KEY>` |

也可用 `X-API-Key`。

## 图像模型协议（快捷创作 · 全部图像模型）

RunningHub「快捷创作」里的图像模型（Seedream 5.5、可灵 4.0、全能图片系列等）全部由 Runow QC 提供，
每个模型的参数不同。本网关不写死任何一个模型：启动后从
`/qc-service/api/qc/v2/models`（IMAGE 分类，公开接口，跟随 `RH2API_BASE_URL` 的 .ai / .cn 站点）
拉取**模型清单 + 每个模型的参数 schema**，缓存 10 分钟，对外直接作为协议暴露。

下游只需要 `model` + `prompt`（+ 该模型自己的参数），不需要 `submit_mode` / `binding_id` / `sku_id`。

### 1. 列模型

`GET /v1/models`

**列表口径 = 快捷创作「选择图片模型」下拉的行数**：一个模型家族一行，不把「文生图 / 图生图」两个变体拆成两条。
当前 `.cn` 站点是 27 行（下拉里 26 行 + 被收藏置顶而重复出现的那 1 个）。

| 字段 | 说明 |
|------|------|
| `id` | 家族公开 id（由上游模型路径生成，稳定不变），如 `seedream-v5.5`、`kling-v4-image` |
| `display_name` / `group` | 展示名（与官网下拉一致）/ 同名字段 |
| `supports_t2i` / `supports_i2i` | 该家族是否支持文生图 / 图生图 |
| `max_refs` | 参考图上限 |
| `free` | 是否免费（当前图像模型基本都走积分） |
| `schema_url` | 该模型参数协议地址：`/v1/models/{id}` |

变体由网关按请求自动选：**带参考图走图生图变体，不带就走文生图变体**，不用自己指定。
需要逐个变体看时：

| 形式 | 结果 |
|------|------|
| `GET /v1/models?flat=1` | 扁平列表，一变体一条（`.cn` 52 条） |
| `GET /v1/models?include=legacy` | 追加旧的免费模型（+4） |
| `GET /v1/models?flat=1&include=all` | 全部（`.cn` 56 条，与老版本行为一致） |

```bash
curl -s $BASE/v1/models -H "Authorization: Bearer $KEY"
```

### 2. 查单个模型的参数协议

`GET /v1/models/{id}`

`id` 既可以是家族 id（`seedream-v5.5`），也可以是变体 id（`seedream-v5.5-image-to-image`）。

家族 id 返回顶层 `parameters[]`（默认变体即文生图那套）+ `variants[]`，每个 variant 带自己的 `parameters[]`。
想确认带参考图时到底能用哪些字段，看 `variants` 里 `supports_i2i=true` 那一条。

`parameters[]` 每项即一个可传参数：

| 字段 | 说明 |
|------|------|
| `key` | 上游参数名（直接可用） |
| `type` | `STRING` / `LIST` / `INT` / `BOOLEAN` / `IMAGE` |
| `required` / `default` | 是否必填 / 默认值 |
| `options[]` | LIST 的合法取值（`value` + `label`） |
| `max_upload_count` | IMAGE 字段的参考图上限 |

同时返回 `aliases`（友好参数名 → 上游参数名），例如 `aspect_ratio → aspectRatio`。

```bash
curl -s $BASE/v1/models/seedream-v5.5 -H "Authorization: Bearer $KEY"
```

以 Seedream 5.5 文生图为例（与官网「生成参数」面板一致）：

| 参数 | 类型 | 可选值 / 默认 |
|------|------|----------------|
| `prompt` | STRING（必填） | — |
| `resolution` | LIST | `1K` `1.5K` `2K`（默认 `2K`） |
| `outputFormat` | LIST | `png` `jpeg`（默认 `png`） |
| `watermark` | LIST | `false` `true`（默认 `false`） |
| `background` | LIST | `auto` `transparent` `opaque`（默认 `auto`） |
| `optimizePromptMode` | LIST | `standard` |
| `width` / `height` | INT | 默认 `1024`（想精确控尺寸时传） |
| `safetyIdentifier` | STRING | 终端用户标识（选填） |

### 3. 通用参数别名（所有模型通用）

**每个模型的参数集合不同**，下面只是"友好名 → 上游字段名"的翻译表；某个模型没有那个字段时，传了就会 400，不会硬套成别的模型的参数。

| 下游传 | 映射到 |
|--------|--------|
| `aspect_ratio` / `size` | 先 `aspectRatio`，再 `ratio`，再 `size`(STRING)，最后 `width`+`height` |
| `resolution` | `resolution` |
| `quality` | 模型有 `quality` 就往 `quality`；只有 `resolution` 时按档位映射（`low`→第一个、`medium`→中间、`high`/`xhigh`/`max`→最后一个） |
| `output_format` / `format` | `outputFormat` |
| `watermark` | `watermark` |
| `background` | `background` |
| `prompt_optimize` | `optimizePromptMode` / `promptOptimize` |
| `n` / `num_images` | `n` / `numImages` |
| `width` / `height` | `width` / `height` |
| `end_user_id` / `safety_identifier` | `safetyIdentifier` |
| `negative_prompt` | `negativePrompt` |
| `scale` / `complexity` / `moderation` / `thinking_level` | 同名上游字段（只有声明了该字段的模型可用） |
| `skills` / `skill` | `skill`（Kling V4 长图） |
| `length` / `max_images` / `sequential` / `force_single` | `length` / `maxImages` / `sequentialImageGeneration` / `forceSingle` |
| `svg_model` / `svg_reasoning` / `compression` | `svgModel` / `svgReasoningEffort` / `outputCompression` |
| `frame_count` / `frame_duration_ms` | `frameCount` / `frameDurationMs` |
| `mask_url` / `markup_url` / `min_ratio` / `max_ratio` | `maskUrl` / `markupUrl` / `minRatio` / `maxRatio` |

尺寸规则（按模型自己的画布字段分三种）：

- 有 `aspectRatio`：直接传该模型列出的比例（不同模型可选比例不同，`GET /v1/models/{id}` 可查）；也接受 `size: "1024x1536"` 自动折算成比例。
- 只有 `width` / `height`（Seedream 5.x、即梦 4.6）：`aspect_ratio: "9:16"` 按模型默认画布面积换算成像素（8 的倍数）；或 `size: "1024x1536"` 精确指定。
- `size` 是 STRING 字段（GPT-Image 2.x）：可传 `auto` 或 `1024x1536`；传比例会自动换成像素（如 `768x1368`）。

取值校验是严格的：**未知参数、非法取值一律 400**，`message` 里会列出该模型的可用参数 / 可选值，不会静默丢弃。

> 逐模型参数总表（当前目录全部图像模型的字段、类型、必填、默认值、可选值）见 [`docs/image-models.md`](./image-models.md)，由 `go run ./cmd/imgdoc` 从线上目录生成；机器可读版本是同目录 `image-models.json`。更换站点（`.cn` / `.ai`）后模型 id 会不同（如 Seedream 5.5 在 `.ai` 是 `dola-seedream-5.5-text-to-image`），以 `GET /v1/models` 为准。

### 4. 生成

`POST /v1/images/generations`（JSON 或 multipart）

```bash
curl -s -X POST $BASE/v1/images/generations \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d '{
    "model": "seedream-v5.5",
    "prompt": "高端香水广告图，柔光展台，商业摄影",
    "aspect_ratio": "1:1",
    "resolution": "1K",
    "output_format": "png",
    "watermark": "false",
    "background": "auto"
  }'
```

图生图（带参考图即自动切到图生图变体，`model` 仍写家族 id；也可以直接写变体 id）：

```bash
# multipart 上传
-F model=seedream-v5.5 -F prompt='改成水彩风格' -F image=@./ref.png
# JSON base64
{"model":"seedream-v5.5","prompt":"改成水彩风格","image_base64":"<PNG/JPG base64>"}
# 公网 URL（需上游可直接访问，建议用 RunningHub 域名下的图）
{"model":"seedream-v5.5","prompt":"改成水彩风格","image_urls":["https://..."]}
```

本地文件 / base64 会先由网关上传到 RunningHub COS，再按该模型的 IMAGE 字段（`imageUrls` / `image` / `imageUrl`）写入参数。

响应与 OpenAI Images 一致：同步返回 `data[0].url`；`?async=1` 时返回 `id`，用 `GET /v1/images/{id}` 轮询。
号池暂时没有空闲账号时，同步请求会立即返回 `status: queued` 和轮询 id（不会干等）。

`allow_paid`：图像模型基本都是积分模型，默认 `true`（会消耗账号积分）；传 `false` 时只允许免费模型。

## OpenAI 兼容（官方免费生图 / 生视频）

对外只传 **`model` id**，不要传 `submit_mode`。

### 模型列表

`GET /v1/models`

| model id | 类型 | 说明 | 默认 |
|----------|------|------|------|
| `nano-banana2-low-cost` | image | Nano Banana2-Low-Cost | 同步 |
| `gpt-image-2-low-cost` | image | GPT Image2.0-Low-Cost | 同步 |
| `minimax-h3-rh-enhanced` | video | Minimax H3-RH Enhanced · 自由创作 | 异步 |
| `minimax-h3-rh-enhanced-multimodal` | video | Minimax H3-RH Enhanced · 多模态参考 | 异步 |

```bash
curl -s $BASE/v1/models -H "Authorization: Bearer $KEY"
```

### 同步 vs 异步

| | 生图 `POST /v1/images/generations` | 生视频 `POST /v1/videos` |
|--|--|--|
| **默认** | **同步**（等到出图，返回 `data[].url`） | **异步**（立刻返回 `id`，再轮询） |
| 改成异步 | `"async": true` 或 `?async=1` | （默认已是） |
| 改成同步 | （默认已是） | `"sync": true` 或 `?sync=1` |
| 查询 | `GET /v1/images/{id}` | `GET /v1/videos/{id}` |

### 生图（同步示例）

```bash
curl -s -X POST $BASE/v1/images/generations \
  -H "Authorization: Bearer $KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "nano-banana2-low-cost",
    "prompt": "一只在窗边睡觉的猫，柔和光线",
    "size": "9:16",
    "quality": "1k"
  }'
```

同步成功响应（取 `data[0].url`）：

```json
{
  "created": 1731744000,
  "data": [{ "url": "https://.../output/image/xxx.png" }],
  "id": "vid_xxx",
  "object": "list",
  "mode": "sync",
  "model": "nano-banana2-low-cost",
  "status": "succeeded"
}
```

异步（`?async=1`）创建响应：

```json
{
  "id": "vid_xxx",
  "object": "image.generation",
  "created": 1731744120,
  "status": "queued",
  "mode": "async",
  "model": "gpt-image-2-low-cost",
  "message": "async: poll GET /v1/images/vid_xxx"
}
```

`GET /v1/images/{id}` 完成时：

```json
{
  "id": "vid_xxx",
  "object": "image.generation",
  "status": "succeeded",
  "mode": "async",
  "data": [{ "url": "https://.../output/image/xxx.png" }],
  "url": "https://.../output/image/xxx.png"
}
```

参考图（图生图）用 multipart：

```bash
curl -s -X POST $BASE/v1/images/generations \
  -H "Authorization: Bearer $KEY" \
  -F model=gpt-image-2-low-cost \
  -F prompt='保持构图，换成水彩风格' \
  -F image=@./ref.png
```

### 生视频参数（官方试用 · Minimax H3-RH Enhanced）

`POST /v1/videos`，只走官方免费试用模型时传下面字段（**不要**用应用模板的 `webapp_id` / `node_info_list`）。

| 字段 | 必填 | 说明 | 默认 |
|------|------|------|------|
| `model` | 是 | `minimax-h3-rh-enhanced`（自由创作：无图=文生，有图=图生）<br>`minimax-h3-rh-enhanced-multimodal`（多模态参考） | `minimax-h3-rh-enhanced` |
| `prompt` | 是 | 正向提示词，最长约 20000 | — |
| `duration` / `seconds` | 否 | 时长秒数，范围 **4–15** | `4` |
| `aspect_ratio` / `size` | 否 | 画面比例，见下表（建议传官网带标签完整值） | `3:2 (Photo)` |
| `resolution` | 否 | `480p` / `768p` / `1080p`。**不传默认 `480p`（很糊），高清请显式传 `1080p`** | `480p` |
| `image` / `image_base64` | 图生时建议 | 首帧 JPG/PNG | — |
| `image_2`… / 多图字段 | 多模态 | 参考图 ≤9 | — |
| `video` / `video_N` | 多模态 | 参考视频 ≤3 | — |
| `audio` / `audio_N` | 多模态 | 参考音频 ≤3 | — |

网关内部固定 `audioMode=native`（暂不开放下游改）。

#### `aspect_ratio` / `size` 可选值（与官网试用模型一致）

| 传值（推荐，官网原样） |
|------------------------|
| `1:1 (Square)` |
| `2:3 (Portrait Photo)` |
| `3:2 (Photo)` |
| `3:4 (Portrait Standard)` |
| `4:3 (Standard)` |
| `9:16 (Portrait Widescreen)` |
| `16:9 (Widescreen)` |
| `21:9 (Ultrawide)` |

也可传纯比例如 `3:4` / `9:16`；官网 UI 提交用的是带括号标签的完整字符串。

#### `resolution`

| 下游传值 | 说明 |
|----------|------|
| `480p` | 最低档（默认；画面很糊） |
| `768p` | 中档 |
| `1080p` | 最高档（推荐） |

### 生视频（异步示例 · 图生，全参数）

```bash
curl -s -X POST $BASE/v1/videos \
  -H "Authorization: Bearer $KEY" \
  -F model=minimax-h3-rh-enhanced \
  -F prompt='人物按首帧外貌缓慢转身，写实风格' \
  -F duration=10 \
  -F aspect_ratio='3:4 (Portrait Standard)' \
  -F resolution=1080p \
  -F image=@./first_frame.png
```

JSON（首图用 base64）：

```bash
curl -s -X POST $BASE/v1/videos \
  -H "Authorization: Bearer $KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "minimax-h3-rh-enhanced",
    "prompt": "人物动起来",
    "duration": "10",
    "aspect_ratio": "3:4 (Portrait Standard)",
    "resolution": "1080p",
    "image_base64": "<PNG/JPG base64>"
  }'
```

文生视频（不传图即可）：

```bash
curl -s -X POST $BASE/v1/videos \
  -H "Authorization: Bearer $KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "minimax-h3-rh-enhanced",
    "prompt": "阳光下女孩缓缓转身，写实风格",
    "duration": "8",
    "aspect_ratio": "9:16 (Portrait Widescreen)",
    "resolution": "1080p"
  }'
```

异步创建响应：

```json
{
  "id": "vid_xxx",
  "object": "video",
  "created_at": 1731744000,
  "status": "queued",
  "mode": "async",
  "model": "minimax-h3-rh-enhanced",
  "rh_task_id": "",
  "progress": 0,
  "message": "async: poll GET /v1/videos/vid_xxx"
}
```

```bash
curl -s $BASE/v1/videos/vid_xxx -H "Authorization: Bearer $KEY"
```

查询完成时（内部任务字段；取 `file_url`）：

```json
{
  "id": "vid_xxx",
  "status": "succeeded",
  "rh_task_id": "2118246629706653697",
  "progress_text": "完成",
  "file_url": "https://.../output/video/xxx.mp4",
  "preview_url": "https://.../preview.jpg"
}
```

同步（`?sync=1` 阻塞到成片）成功响应：

```json
{
  "id": "vid_xxx",
  "object": "video",
  "status": "completed",
  "mode": "sync",
  "progress": 100,
  "model": "minimax-h3-rh-enhanced",
  "url": "https://.../output/video/xxx.mp4"
}
```

多模态参考（图≤9 / 视频≤3 / 音频≤3；prompt 可用 `@Image N` / `@Video N` / `@Audio N` 引用，不强制）：

```bash
curl -s -X POST $BASE/v1/videos \
  -H "Authorization: Bearer $KEY" \
  -F model=minimax-h3-rh-enhanced-multimodal \
  -F prompt='@Image 1这个是模特@Video 1这个是参考视频@Audio 1这个是口播音频，请根据参考视频和口播音频帮我复刻一个' \
  -F duration=10 \
  -F aspect_ratio='3:4 (Portrait Standard)' \
  -F resolution=1080p \
  -F image=@./model.png \
  -F video=@./ref.mp4 \
  -F audio=@./voice.wav
```

创建响应形态与上方异步创建相同（`object=video`、`mode=async`）。

## 核心流程（任意 AI 应用 / 应用模板）

每个 RH 应用的节点不同，**不要写死请求体**。标准三步：

1. 用 `webapp_id` 拉 demo，拿到该应用的 `node_info_list` / `example.body`
2. **按该模板改** `fieldValue`（图、提示词、下拉选项等）后 `POST /v1/videos`
3. 轮询 `GET /v1/videos/{id}` 直到成功，取 `file_url`

下游只需本网关 API Key，不需要 RunningHub 账号。  
加密访问应用：在控制台「应用模板」拉取后填访问密码并保存；**下游提交不必再传密码**，网关会按已存模板自动注入。

### 1. 拉取本应用调用模板

`GET /v1/webapps/{webapp_id}/demo`

```bash
# webapp_id 从 RH 应用页 URL 复制，例如：
# https://www.runninghub.ai/ai-detail/2054244556132102145
curl -s http://127.0.0.1:8088/v1/webapps/2054244556132102145/demo \
  -H "Authorization: Bearer $RH2API_API_KEY"
```

- 后台已保存该 `webapp_id` 时直接返回本地模板（`cached=true`，不耗号池 RH Key）
- 未保存时用号池 RH Key 调官方 `apiCallDemo`，否则回退公开 detail
- `?refresh=1` 强制从 RH 刷新
- 响应重点：`node_info_list`、`example.body`；若 `has_access_password=true` 表示模板已存访问密码

IMAGE 节点示例值一般为 `__upload__`，提交时配合 `image` / `image_base64` / `images_base64`。

### 2. 按模板提交（改 example.body）

`POST /v1/videos`（JSON 或 multipart）

先把上一步 `example.body` 拷出来，**只改当前应用需要的字段**，再提交：

```bash
curl -s -X POST http://127.0.0.1:8088/v1/videos \
  -H "Authorization: Bearer $RH2API_API_KEY" \
  -H "Content-Type: application/json" \
  -d @payload.json
```

`payload.json` 形态（节点以 demo 为准，下面仅为示意）：

```json
{
  "webapp_id": "2054244556132102145",
  "node_info_list": [
    { "nodeId": "<来自 demo>", "fieldName": "image", "fieldType": "IMAGE", "fieldValue": "__upload__" },
    { "nodeId": "<来自 demo>", "fieldName": "text", "fieldValue": "你的提示词" }
  ],
  "image_base64": "<需要上传图时>"
}
```

多图可用 `images_base64: { "<nodeId>": "<base64>" }`，或 multipart 字段 `image_<nodeId>`。

可选：请求里带 `access_password` 可覆盖模板密码；一般不需要——模板里存好即可。

有空闲账号时同步返回上游 ID：

```json
{
  "id": "vid_xxx",
  "status": "running",
  "rh_task_id": "2118246629706653697",
  "webapp_id": "2054244556132102145",
  "account_email": "user@example.com"
}
```

## 旧版默认应用（兼容）

仍支持 `prompt` + `image`（走内置默认 webapp 节点映射）。新对接请用上面的「按模板提交」。

```bash
curl -s -X POST http://127.0.0.1:8088/v1/videos \
  -H "Authorization: Bearer $RH2API_API_KEY" \
  -F "prompt=SC1: soft light, slow push-in" \
  -F "image=@./demo.png" \
  -F "duration=8"
```

## 查询 / 列表 / 取消

```bash
curl -s http://127.0.0.1:8088/v1/videos/vid_xxx -H "Authorization: Bearer $RH2API_API_KEY"
curl -s http://127.0.0.1:8088/v1/videos -H "Authorization: Bearer $RH2API_API_KEY"
curl -s -X POST http://127.0.0.1:8088/v1/videos/vid_xxx/cancel -H "Authorization: Bearer $RH2API_API_KEY"
```

轮询字段：`status`、`rh_task_id`、`progress_text`、`file_url`。

## 推送账号（同步）

`POST /api/accounts/push`（等价：`/admin/sync/accounts`、`/admin/accounts/import`）

用登录用户的个人 API Key 即可（不必管理员）。普通用户账号写入自己的号池；管理员可在 body 里带 `user_id` 指定归属。

```bash
curl -s -X POST http://127.0.0.1:8088/api/accounts/push \
  -H "Authorization: Bearer $RH2API_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "account": {
      "email": "user@example.com",
      "password": "plain",
      "source": "sync",
      "external_id": "1",
      "status": "active",
      "max_concurrency": 5
    }
  }'
```

批量：`{ "accounts": [ ... ] }`。`max_concurrency` 可选（1..64，默认 1）；未传则更新时保留原值。

设置并发：

```bash
curl -s -X POST http://127.0.0.1:8088/admin/accounts/2/max-concurrency \
  -H "Authorization: Bearer $RH2API_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"max_concurrency":5}'
```

## 管理（需登录 Session 或 API Key）

```bash
curl -s http://127.0.0.1:8088/admin/accounts -H "Authorization: Bearer $RH2API_API_KEY"
curl -s -X POST http://127.0.0.1:8088/admin/accounts \
  -H "Authorization: Bearer $RH2API_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"email":"a@x.com","password":"pass","max_concurrency":1}'
curl -s -X POST http://127.0.0.1:8088/admin/accounts/2/refresh \
  -H "Authorization: Bearer $RH2API_API_KEY"
```
