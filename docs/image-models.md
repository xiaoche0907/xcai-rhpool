# 图像模型参数协议

> 由 `cmd/imgdoc` 从 `https://www.runninghub.cn` 的快捷创作目录生成，快捷创作下拉 27 行、展开成 52 个变体（纯文生图 25 / 纯图生图 25 / 双向 2）。
> 调用方式见 `docs/API.md` 的「图像模型协议」章节；本表就是每个模型**真实可用的参数**，不在表里的参数会被网关拒绝。
> `GET /v1/models` 返回的是**家族 ID**（下表第一列）；带参考图时网关自动切到图生图变体，也可直接用变体 ID 调用。

## 快捷创作分组（`GET /v1/models` 的行）

| 家族 ID | 名称 | 变体 |
|---|---|---|
| `seedream-v5.5` | Seedream 5.5 | `seedream-v5.5-text-to-image`（文生图）、`seedream-v5.5-image-to-image`（图生图） |
| `kling-v4-image` | 可灵 4.0 图片 | `kling-v4-image`（文生图） |
| `kling-v4-long-image` | 可灵 4.0 长图 | `kling-v4-long-image`（文生图） |
| `gpt-image-2.5-sunburst-official-stable` | 全能图片G-2.5-高质量-官方版 | `gpt-image-2.5-sunburst-text-to-image-official-stable-token`（文生图）、`gpt-image-2.5-sunburst-image-to-image-official-stable-token`（图生图） |
| `gpt-image-2.5-flare-official-stable` | 全能图片G-2.5-极速版-官方版 | `gpt-image-2.5-flare-text-to-image-official-stable-token`（文生图）、`gpt-image-2.5-flare-image-to-image-official-stable-token`（图生图） |
| `nano-banana-2.1-official-stable` | 全能图片V2.1-官方稳定版 | `nano-banana-2.1-text-to-image-official-stable`（文生图）、`nano-banana-2.1-image-to-image-official-stable`（图生图） |
| `gpt-image-2.6-sunburst-official-stable` | 全能图片G-2.6-高质量 | `gpt-image-2.6-sunburst-image-to-image-official-stable-token`（图生图）、`gpt-image-2.6-sunburst-text-to-image-official-stable-token`（文生图） |
| `gpt-image-2.6-flare-official-stable` | 全能图片G-2.6-极速版 | `gpt-image-2.6-flare-image-to-image-official-stable-token`（图生图）、`gpt-image-2.6-flare-text-to-image-official-stable-token`（文生图） |
| `seedream-v5-flash` | Seedream 5.0 Flash | `seedream-v5-flash-image-to-image`（图生图）、`seedream-v5-flash-text-to-image`（文生图） |
| `nano-banana-2.1-image-to-image-economy` | 全能图片V2.1 | `nano-banana-2.1-image-to-image-economy`（图生图）、`nano-banana-2.1-text-to-image-economy`（文生图） |
| `gpt-image-2.5-sunburst-channel-low-price` | 全能图片G-2.5-高质量-低价版 | `gpt-image-2.5-sunburst-image-to-image-channel-low-price`（图生图）、`gpt-image-2.5-sunburst-text-to-image-channel-low-price`（文生图） |
| `gpt-image-2.5-flare-channel-low-price` | 全能图片G-2.5-极速版-低价版 | `gpt-image-2.5-flare-image-to-image-channel-low-price`（图生图）、`gpt-image-2.5-flare-text-to-image-channel-low-price`（文生图） |
| `gpt-image-2-official-stable` | 全能图片G-2.0-官方版 | `gpt-image-2-text-to-image-official-stable`（文生图）、`gpt-image-2-image-to-image-official-stable`（图生图） |
| `gpt-image-2.0-channel-low-price` | 全能图片G-2.0-低价版 | `gpt-image-2.0-text-to-image-channel-low-price`（文生图）、`gpt-image-2.0-edit-channel-low-price`（图生图） |
| `seedream-v5-pro` | Seedream 5.0 Pro | `seedream-v5-pro-image-to-image`（图生图）、`seedream-v5-pro-text-to-image`（文生图） |
| `seedream-v4.7` | Seedream V4.7 | `seedream-v4.7-image-to-image`（图生图）、`seedream-v4.7-text-to-image`（文生图） |
| `nano-banana2-gemini31flash-lite-official-stable` | 全能图片V2-lite-官方版 | `nano-banana2-gemini31flash-lite-image-to-image-official-stable`（图生图）、`nano-banana2-gemini31flash-lite-text-to-image-official-stable`（文生图） |
| `nano-banana2-gemini31flash-lite-channel-low-price` | 全能图片V2-lite-低价版 | `nano-banana2-gemini31flash-lite-text-to-image-channel-low-price`（文生图）、`nano-banana2-gemini31flash-lite-image-to-image-channel-low-price`（图生图） |
| `xai-rhart-imagine-image-quality-official-stable` | 全能图片X -Pro-官方版 | `xai-rhart-imagine-image-quality-text-to-image-official-stable`（文生图）、`xai-rhart-imagine-image-quality-edit-official-stable`（图生图） |
| `xai-grok-imagine-image-official-stable` | 全能图片X-官方版 | `xai-grok-imagine-image-text-to-image-official-stable`（文生图）、`xai-grok-imagine-image-edit-official-stable`（图生图） |
| `nano-banana-pro-official-stable` | 全能图片Pro-官方版 | `nano-banana-pro-text-to-image-official-stable`（文生图）、`nano-banana-pro-edit-official-stable`（图生图） |
| `nano-banana-pro-channel-low-price` | 全能图片Pro-低价版 | `nano-banana-pro-text-to-image-channel-low-price`（文生图）、`nano-banana-pro-edit-channel-low-price`（图生图） |
| `nano-banana2-gemini31flash-official-stable` | 全能图片2.0-官方版 | `nano-banana2-gemini31flash-text-to-image-official-stable`（文生图）、`nano-banana2-gemini31flash-image-to-image-official-stable`（图生图） |
| `nano-banana2-gemini31flash-channel-low-price` | 全能图片2.0-低价版 | `nano-banana2-gemini31flash-text-to-image-channel-low-price`（文生图）、`nano-banana2-gemini31flash-image-to-image-channel-low-price`（图生图） |
| `bytedance-jimeng-4.6` | Seedream 4.6 | `bytedance-jimeng-4.6-image-to-image`（图生图）、`bytedance-jimeng-4.6-text-to-image`（文生图） |
| `seedream-v5-lite` | Seedream 5.0 Lite | `seedream-v5-lite-text-to-image`（文生图）、`seedream-v5-lite-image-to-image`（图生图） |
| `seedream-v4` | Seedream 4.0 | `seedream-v4-text-to-image`（文生图）、`seedream-v4-image-to-image`（图生图） |

## 变体参数索引

| 变体 ID | 名称 | 能力 | 必填参数 |
|---|---|---|---|
| `seedream-v5.5-text-to-image` | seedream-v5.5-文生图 | 文生图 | `prompt` |
| `seedream-v5.5-image-to-image` | seedream-v5.5-图生图 | 图生图 | `prompt`、`imageUrls` |
| `kling-v4-image` | Kling V4 图片生成 | 文生图 + 图生图 | `prompt`、`resolution`、`sequentialImageGeneration` |
| `kling-v4-long-image` | Kling V4 长图生成 | 文生图 + 图生图 | `prompt`、`skill`、`length`、`resolution` |
| `gpt-image-2.5-sunburst-text-to-image-official-stable-token` | 全能图片G-2.5-Sunburst-文生图-官方稳定版-token | 文生图 | `prompt`、`resolution` |
| `gpt-image-2.5-sunburst-image-to-image-official-stable-token` | 全能图片G-2.5-Sunburst-图生图-官方稳定版-token | 图生图 | `prompt`、`resolution`、`imageUrls` |
| `gpt-image-2.5-flare-text-to-image-official-stable-token` | 全能图片G-2.5-Flare-文生图-官方稳定版-token | 文生图 | `prompt`、`resolution` |
| `gpt-image-2.5-flare-image-to-image-official-stable-token` | 全能图片G-2.5-Flare-图生图-官方稳定版-token | 图生图 | `prompt`、`resolution`、`imageUrls` |
| `nano-banana-2.1-text-to-image-official-stable` | 全能图片V2.1-文生图-官方稳定版 | 文生图 | `prompt`、`resolution` |
| `nano-banana-2.1-image-to-image-official-stable` | 全能图片V2.1-图生图-官方稳定版 | 图生图 | `prompt`、`resolution`、`imageUrls` |
| `gpt-image-2.6-sunburst-image-to-image-official-stable-token` | 全能图片G-2.6-Sunburst-图生图-官方稳定版-token | 图生图 | `prompt`、`complexity`、`imageUrls` |
| `gpt-image-2.6-sunburst-text-to-image-official-stable-token` | 全能图片G-2.6-Sunburst-文生图-官方稳定版-token | 文生图 | `prompt`、`complexity`、`moderation` |
| `gpt-image-2.6-flare-image-to-image-official-stable-token` | 全能图片G-2.6-Flare-图生图-官方稳定版-token | 图生图 | `prompt`、`complexity`、`imageUrls` |
| `gpt-image-2.6-flare-text-to-image-official-stable-token` | 全能图片G-2.6-Flare-文生图-官方稳定版-token | 文生图 | `prompt`、`complexity`、`moderation` |
| `seedream-v5-flash-image-to-image` | seedream-v5-flash-图生图 | 图生图 | `prompt`、`imageUrls` |
| `seedream-v5-flash-text-to-image` | seedream-v5-flash-文生图 | 文生图 | `prompt` |
| `nano-banana-2.1-image-to-image-economy` | 全能图片V2.1-图生图-经济版 | 图生图 | `prompt`、`resolution`、`imageUrls` |
| `nano-banana-2.1-text-to-image-economy` | 全能图片V2.1-文生图-经济版 | 文生图 | `prompt`、`resolution` |
| `gpt-image-2.5-sunburst-image-to-image-channel-low-price` | 全能图片G-2.5-Sunburst-图生图-低价渠道版 | 图生图 | `prompt`、`imageUrls` |
| `gpt-image-2.5-sunburst-text-to-image-channel-low-price` | 全能图片G-2.5-Sunburst-文生图-低价渠道版 | 文生图 | `prompt` |
| `gpt-image-2.5-flare-image-to-image-channel-low-price` | 全能图片G-2.5-Flare-图生图-低价渠道版 | 图生图 | `prompt`、`imageUrls` |
| `gpt-image-2.5-flare-text-to-image-channel-low-price` | 全能图片G-2.5-Flare-文生图-低价渠道版 | 文生图 | `prompt` |
| `gpt-image-2-text-to-image-official-stable` | 全能图片G-2-文生图-官方稳定版 | 文生图 | `prompt`、`aspectRatio`、`resolution`、`quality` |
| `gpt-image-2-image-to-image-official-stable` | 全能图片G-2-图生图-官方稳定版 | 图生图 | `prompt`、`resolution`、`quality`、`imageUrls` |
| `gpt-image-2.0-text-to-image-channel-low-price` | 全能图片G-2.0-文生图-低价渠道版 | 文生图 | `prompt` |
| `gpt-image-2.0-edit-channel-low-price` | 全能图片G-2.0-图生图-低价渠道版 | 图生图 | `prompt`、`imageUrls` |
| `seedream-v5-pro-image-to-image` | seedream-v5-pro-图生图 | 图生图 | `prompt`、`imageUrls` |
| `seedream-v5-pro-text-to-image` | seedream-v5-pro-文生图 | 文生图 | `prompt` |
| `seedream-v4.7-image-to-image` | seedream-v4.7-图生图 | 图生图 | `prompt`、`imageUrls` |
| `seedream-v4.7-text-to-image` | seedream-v4.7-文生图 | 文生图 | `prompt` |
| `nano-banana2-gemini31flash-lite-image-to-image-official-stable` | 全能图片V2-lite-图生图-官方稳定版 | 图生图 | `prompt`、`imageUrls` |
| `nano-banana2-gemini31flash-lite-text-to-image-official-stable` | 全能图片V2-lite-文生图-官方稳定版 | 文生图 | `prompt` |
| `nano-banana2-gemini31flash-lite-text-to-image-channel-low-price` | 全能图片V2-lite-文生图-低价渠道版 | 文生图 | `prompt` |
| `nano-banana2-gemini31flash-lite-image-to-image-channel-low-price` | 全能图片V2-lite-图生图-低价渠道版 | 图生图 | `prompt`、`imageUrls` |
| `xai-rhart-imagine-image-quality-text-to-image-official-stable` | 全能图片X-高质量文生图-官方稳定版 | 文生图 | `prompt`、`resolution`、`numImages` |
| `xai-rhart-imagine-image-quality-edit-official-stable` | 全能图片X-高质量图片编辑-官方稳定版 | 图生图 | `prompt`、`resolution`、`numImages`、`imageUrl` |
| `xai-grok-imagine-image-text-to-image-official-stable` | 全能图片X-文生图片-官方稳定版 | 文生图 | `prompt`、`outputFormat` |
| `xai-grok-imagine-image-edit-official-stable` | 全能图片X-图片编辑-官方稳定版 | 图生图 | `prompt`、`image` |
| `nano-banana-pro-text-to-image-official-stable` | 全能图片PRO-文生图-官方稳定版 | 文生图 | `resolution`、`prompt` |
| `nano-banana-pro-edit-official-stable` | 全能图片PRO-图生图-官方稳定版 | 图生图 | `prompt`、`resolution`、`imageUrls` |
| `nano-banana-pro-text-to-image-channel-low-price` | 全能图片PRO-文生图-低价渠道版 | 文生图 | `prompt`、`resolution` |
| `nano-banana-pro-edit-channel-low-price` | 全能图片PRO-图生图-低价渠道版 | 图生图 | `prompt`、`resolution`、`imageUrls` |
| `nano-banana2-gemini31flash-text-to-image-official-stable` | 全能图片V2-文生图-官方稳定版 | 文生图 | `prompt`、`resolution` |
| `nano-banana2-gemini31flash-image-to-image-official-stable` | 全能图片V2-图生图-官方稳定版 | 图生图 | `prompt`、`resolution`、`imageUrls` |
| `nano-banana2-gemini31flash-text-to-image-channel-low-price` | 全能图片V2-文生图-低价渠道版 | 文生图 | `prompt`、`resolution` |
| `nano-banana2-gemini31flash-image-to-image-channel-low-price` | 全能图片V2-图生图-低价渠道版 | 图生图 | `prompt`、`resolution`、`imageUrls` |
| `bytedance-jimeng-4.6-image-to-image` | 即梦图片 4.6 图生图 | 图生图 | `prompt`、`imageUrls` |
| `bytedance-jimeng-4.6-text-to-image` | 即梦图片 4.6 文生图 | 文生图 | `prompt` |
| `seedream-v5-lite-text-to-image` | seedream-v5-lite-文生图 | 文生图 | `prompt` |
| `seedream-v5-lite-image-to-image` | seedream-v5-lite-图生图 | 图生图 | `prompt`、`imageUrls` |
| `seedream-v4-text-to-image` | seedream-v4-文生图 | 文生图 | `prompt` |
| `seedream-v4-image-to-image` | seedream-v4-图生图 | 图生图 | `prompt`、`imageUrls` |

## Seedream 5.5

### `seedream-v5.5-image-to-image`

- 名称：seedream-v5.5-图生图（seedream-v5.5/image-to-image）
- 能力：图生图
- 上游：`sku 2134102100000100016` / `binding 2120055615408705537`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | 保持主体不变，把背景换成干净的浅灰摄影棚，柔和侧光，商业产品摄影。 | — |
| `width` | INT |  | 1024 | — |
| `height` | INT |  | 1024 | — |
| `imageUrls` | IMAGE | ✔ | — | 最多 10 张，数组 |
| `resolution` | LIST |  | 2K | 1K \| 1.5K \| 2K |
| `outputFormat` | LIST |  | png | png \| jpeg |
| `watermark` | LIST |  | false | false \| true |
| `background` | LIST |  | auto | auto \| transparent \| opaque |
| `optimizePromptMode` | LIST |  | standard | standard |
| `safetyIdentifier` | STRING |  | — | — |

### `seedream-v5.5-text-to-image`

- 名称：seedream-v5.5-文生图（seedream-v5.5/text-to-image）
- 能力：文生图
- 上游：`sku 2134102100000100015` / `binding 2120054956043145218`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | 高端护肤品电商主图，纯白柔光展台，玻璃精华瓶，商业写实摄影，柔和侧逆光，干净无杂物。16:9 | — |
| `width` | INT |  | 1024 | — |
| `height` | INT |  | 1024 | — |
| `resolution` | LIST |  | 2K | 1K \| 1.5K \| 2K |
| `outputFormat` | LIST |  | png | png \| jpeg |
| `watermark` | LIST |  | false | false \| true |
| `background` | LIST |  | auto | auto \| transparent \| opaque |
| `optimizePromptMode` | LIST |  | standard | standard |
| `safetyIdentifier` | STRING |  | — | — |

## 未分组

### `kling-v4-image`

- 名称：Kling V4 图片生成（kling-v4/image）
- 能力：文生图 + 图生图
- 上游：`sku 2134110200000200036` / `binding 2124691784931086338`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `imageUrls` | IMAGE |  | — | 最多 10 张，数组 |
| `aspectRatio` | LIST |  | auto | auto \| 16:9 \| 9:16 \| 1:1 \| 4:3 \| 3:4 \| 3:2 \| 2:3 \| 21:9 |
| `resolution` | LIST | ✔ | 2k | 2k \| 4k |
| `n` | INT |  | 1 | — |
| `sequentialImageGeneration` | LIST | ✔ | disabled | disabled \| auto |
| `maxImages` | LIST |  | — | 2 \| 3 \| 4 |
| `nsfwCheck` | BOOLEAN |  | false | — |

### `kling-v4-long-image`

- 名称：Kling V4 长图生成（kling-v4/long-image）
- 能力：文生图 + 图生图
- 上游：`sku 2134110200000200037` / `binding 2124692001973735426`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `skill` | LIST | ✔ | ecommerce | ecommerce \| webpage |
| `imageUrls` | IMAGE |  | — | 最多 3 张，数组 |
| `imageWithRoles` | COMPLEX |  | — | — |
| `length` | LIST | ✔ | none | none \| short \| medium \| long |
| `resolution` | LIST | ✔ | 1k | 1k \| 2k |
| `nsfwCheck` | BOOLEAN |  | false | — |

## 全能图片G-2.5-高质量-官方版

### `gpt-image-2.5-sunburst-image-to-image-official-stable-token`

- 名称：全能图片G-2.5-Sunburst-图生图-官方稳定版-token（gpt-image-2.5/sunburst/image-to-image-official-stable-token）
- 能力：图生图
- 上游：`sku 2133100000000800376` / `binding 2097592951306850305`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `imageUrls` | IMAGE | ✔ | — | 最多 16 张，数组 |
| `maskUrl` | IMAGE |  | — | 最多 1 张 |
| `aspectRatio` | LIST |  | 16:9 | 1:1 \| 1:2 \| 2:1 \| 1:3 \| 3:1 \| 2:3 \| 3:2 \| 3:4 \| 4:3 \| 4:5 \| 5:4 \| 9:16 \| 21:9 \| 9:21 \| 16:9 |
| `resolution` | LIST | ✔ | 2k | 1k \| 2k \| 4k |
| `background` | LIST |  | auto | auto \| transparent \| opaque |
| `quality` | LIST |  | high | auto \| low \| medium \| high \| xhigh \| max |
| `outputFormat` | LIST |  | png | jpeg \| png \| webp |

### `gpt-image-2.5-sunburst-text-to-image-official-stable-token`

- 名称：全能图片G-2.5-Sunburst-文生图-官方稳定版-token（gpt-image-2.5/sunburst/text-to-image-official-stable-token）
- 能力：文生图
- 上游：`sku 2133100000000800375` / `binding 2097592071044075521`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `aspectRatio` | LIST |  | 16:9 | 1:1 \| 1:2 \| 2:1 \| 1:3 \| 3:1 \| 2:3 \| 3:2 \| 3:4 \| 4:3 \| 4:5 \| 5:4 \| 9:16 \| 21:9 \| 9:21 \| 16:9 |
| `resolution` | LIST | ✔ | 2k | 1k \| 2k \| 4k |
| `background` | LIST |  | auto | auto \| transparent \| opaque |
| `quality` | LIST |  | high | auto \| low \| medium \| high \| xhigh \| max |
| `outputFormat` | LIST |  | png | jpeg \| png \| webp |

## 全能图片G-2.5-极速版-官方版

### `gpt-image-2.5-flare-image-to-image-official-stable-token`

- 名称：全能图片G-2.5-Flare-图生图-官方稳定版-token（gpt-image-2.5/flare/image-to-image-official-stable-token）
- 能力：图生图
- 上游：`sku 2133100000000800378` / `binding 2097594384156594178`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `imageUrls` | IMAGE | ✔ | — | 最多 16 张，数组 |
| `maskUrl` | IMAGE |  | — | 最多 1 张 |
| `aspectRatio` | LIST |  | 16:9 | 1:1 \| 1:2 \| 2:1 \| 1:3 \| 3:1 \| 2:3 \| 3:2 \| 3:4 \| 4:3 \| 4:5 \| 5:4 \| 9:16 \| 21:9 \| 9:21 \| 16:9 |
| `resolution` | LIST | ✔ | 2k | 1k \| 2k \| 4k |
| `background` | LIST |  | auto | auto \| transparent \| opaque |
| `quality` | LIST |  | high | auto \| low \| medium \| high \| xhigh \| max |
| `outputFormat` | LIST |  | png | jpeg \| png \| webp |

### `gpt-image-2.5-flare-text-to-image-official-stable-token`

- 名称：全能图片G-2.5-Flare-文生图-官方稳定版-token（gpt-image-2.5/flare/text-to-image-official-stable-token）
- 能力：文生图
- 上游：`sku 2133100000000800377` / `binding 2097594279718424578`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `aspectRatio` | LIST |  | 16:9 | 1:1 \| 1:2 \| 2:1 \| 1:3 \| 3:1 \| 2:3 \| 3:2 \| 3:4 \| 4:3 \| 4:5 \| 5:4 \| 9:16 \| 21:9 \| 9:21 \| 16:9 |
| `resolution` | LIST | ✔ | 2k | 1k \| 2k \| 4k |
| `background` | LIST |  | auto | auto \| transparent \| opaque |
| `quality` | LIST |  | high | auto \| low \| medium \| high \| xhigh \| max |
| `outputFormat` | LIST |  | png | jpeg \| png \| webp |

## 全能图片V2.1-官方稳定版

### `nano-banana-2.1-image-to-image-official-stable`

- 名称：全能图片V2.1-图生图-官方稳定版（nano-banana-2.1/image-to-image-official-stable）
- 能力：图生图
- 上游：`sku 2134101400000200002` / `binding 2111016845669699585`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `imageUrls` | IMAGE | ✔ | — | 最多 14 张，数组 |
| `prompt` | STRING | ✔ | 操作指令： 参考我上传的这张人物线稿图。必须百分之百忠实于原线稿的线条结构，不得有任何线条的增加或减少。 上色要求： 将其处理成一种复古的日式赛博朋克漫画风格。给头发上色为淡紫色，皮肤为自然的暖色调，衣服赋予银色金属涂层质感。 背景与光影： 背景是一个霓虹闪烁的雨后街道。让蓝绿色的霓虹灯光作为主光源，映射在人物身体的左侧，形成细腻的拉丝晕光。 | — |
| `aspectRatio` | LIST |  | 1:1 | 1:1 \| 16:9 \| 9:16 \| 4:3 \| 3:4 \| 3:2 \| 2:3 \| 5:4 \| 4:5 \| 21:9 \| 1:4 \| 4:1 \| 1:8 \| 8:1 |
| `resolution` | LIST | ✔ | 1k | 1k \| 2k \| 4k |
| `thinkingLevel` | LIST |  | medium | minimal \| medium \| high |

### `nano-banana-2.1-text-to-image-official-stable`

- 名称：全能图片V2.1-文生图-官方稳定版（nano-banana-2.1/text-to-image-official-stable）
- 能力：文生图
- 上游：`sku 2134101400000200001` / `binding 2111016407234908162`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | 一张 21:9 的电影级特写镜头。画面中心是一个复古的霓虹灯牌，上面用清晰的英文字体写着 "全能图片 V2.1"。灯牌背景是雨后的赛博朋克街道，地面有极度真实的积水倒影。五个不同风格的角色（如：戴墨镜的侦探、机械少女等）正围在灯牌旁讨论，光影呈现出细腻的变形镜头（Anamorphic）晕光效果，画质要求 4K 极精细。 | — |
| `aspectRatio` | LIST |  | 1:1 | 1:1 \| 16:9 \| 9:16 \| 4:3 \| 3:4 \| 3:2 \| 2:3 \| 5:4 \| 4:5 \| 21:9 \| 1:4 \| 4:1 \| 1:8 \| 8:1 |
| `resolution` | LIST | ✔ | 1k | 1k \| 2k \| 4k |
| `thinkingLevel` | LIST |  | medium | minimal \| medium \| high |

## 全能图片G-2.6-高质量

### `gpt-image-2.6-sunburst-image-to-image-official-stable-token`

- 名称：全能图片G-2.6-Sunburst-图生图-官方稳定版-token（gpt-image-2.6/sunburst/image-to-image-official-stable-token）
- 能力：图生图
- 上游：`sku 2134110200000200008` / `binding 2119678979312062465`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `imageUrls` | IMAGE | ✔ | — | 最多 16 张，数组 |
| `maskUrl` | IMAGE |  | — | 最多 1 张 |
| `markupUrl` | IMAGE |  | — | 最多 1 张 |
| `size` | STRING |  | auto | — |
| `background` | LIST |  | auto | auto \| transparent \| opaque |
| `quality` | LIST |  | high | auto \| low \| medium \| high \| xhigh \| max |
| `complexity` | LIST | ✔ | low | low \| medium \| high |
| `frameCount` | INT |  | — | — |
| `frameDurationMs` | INT |  | — | — |
| `outputCompression` | INT |  | 100 | — |
| `outputFormat` | LIST |  | png | jpeg \| png \| webp \| gif |

### `gpt-image-2.6-sunburst-text-to-image-official-stable-token`

- 名称：全能图片G-2.6-Sunburst-文生图-官方稳定版-token（gpt-image-2.6/sunburst/text-to-image-official-stable-token）
- 能力：文生图
- 上游：`sku 2134110200000200007` / `binding 2119679406258655233`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `size` | STRING |  | auto | — |
| `background` | LIST |  | auto | auto \| transparent \| opaque |
| `quality` | LIST |  | high | auto \| low \| medium \| high \| xhigh \| max |
| `complexity` | LIST | ✔ | low | low \| medium \| high |
| `moderation` | LIST | ✔ | low | auto \| low |
| `svgModel` | LIST |  | gpt-6-luna | gpt-6-astra \| gpt-6-luna |
| `frameCount` | INT |  | 9 | — |
| `svgReasoningEffort` | LIST |  | — | low \| medium \| high \| xhigh \| max |
| `frameDurationMs` | INT |  | 200 | — |
| `outputCompression` | INT |  | 100 | — |
| `outputFormat` | LIST |  | png | jpeg \| png \| webp \| gif \| svg |

## 全能图片G-2.6-极速版

### `gpt-image-2.6-flare-image-to-image-official-stable-token`

- 名称：全能图片G-2.6-Flare-图生图-官方稳定版-token（gpt-image-2.6/flare/image-to-image-official-stable-token）
- 能力：图生图
- 上游：`sku 2134110200000200010` / `binding 2119677759449075713`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `imageUrls` | IMAGE | ✔ | — | 最多 16 张，数组 |
| `maskUrl` | IMAGE |  | — | 最多 1 张 |
| `markupUrl` | IMAGE |  | — | 最多 1 张 |
| `size` | STRING |  | auto | — |
| `background` | LIST |  | auto | auto \| transparent \| opaque |
| `quality` | LIST |  | high | auto \| low \| medium \| high \| xhigh \| max |
| `complexity` | LIST | ✔ | low | low \| medium \| high |
| `frameCount` | INT |  | — | — |
| `frameDurationMs` | INT |  | — | — |
| `outputCompression` | INT |  | 100 | — |
| `outputFormat` | LIST |  | png | jpeg \| png \| webp \| gif |

### `gpt-image-2.6-flare-text-to-image-official-stable-token`

- 名称：全能图片G-2.6-Flare-文生图-官方稳定版-token（gpt-image-2.6/flare/text-to-image-official-stable-token）
- 能力：文生图
- 上游：`sku 2134110200000200009` / `binding 2119678567607570434`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `size` | STRING |  | auto | — |
| `background` | LIST |  | auto | auto \| transparent \| opaque |
| `quality` | LIST |  | high | auto \| low \| medium \| high \| xhigh \| max |
| `complexity` | LIST | ✔ | low | low \| medium \| high |
| `moderation` | LIST | ✔ | low | auto \| low |
| `svgModel` | LIST |  | gpt-6-luna | gpt-6-astra \| gpt-6-luna |
| `frameCount` | INT |  | 9 | — |
| `svgReasoningEffort` | LIST |  | — | low \| medium \| high \| xhigh \| max |
| `frameDurationMs` | INT |  | 200 | — |
| `outputCompression` | INT |  | 100 | — |
| `outputFormat` | LIST |  | png | jpeg \| png \| webp \| gif \| svg |

## Seedream 5.0 Flash

### `seedream-v5-flash-image-to-image`

- 名称：seedream-v5-flash-图生图（seedream-v5-flash/image-to-image）
- 能力：图生图
- 上游：`sku 2133100000000800390` / `binding 2103100857146019842`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | 保持主体不变，把背景换成干净的浅灰摄影棚，柔和侧光，商业产品摄影。 | — |
| `width` | INT |  | 1024 | — |
| `height` | INT |  | 1024 | — |
| `imageUrls` | IMAGE | ✔ | — | 最多 10 张，数组 |
| `resolution` | LIST |  | 2k | 1k \| 1.5k \| 2k |
| `outputFormat` | LIST |  | jpeg | jpeg \| png |

### `seedream-v5-flash-text-to-image`

- 名称：seedream-v5-flash-文生图（seedream-v5-flash/text-to-image）
- 能力：文生图
- 上游：`sku 2133100000000800389` / `binding 2103100975790297089`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | 高端护肤品电商主图，纯白柔光展台，玻璃精华瓶，商业写实摄影，柔和侧逆光，干净无杂物。16:9 | — |
| `width` | INT |  | 1024 | — |
| `height` | INT |  | 1024 | — |
| `resolution` | LIST |  | 2k | 1k \| 1.5k \| 2k |
| `outputFormat` | LIST |  | jpeg | jpeg \| png |

## 全能图片V2.1

### `nano-banana-2.1-image-to-image-economy`

- 名称：全能图片V2.1-图生图-经济版（nano-banana-2.1/image-to-image/economy）
- 能力：图生图
- 上游：`sku 2134100800000100002` / `binding 2108090476212129794`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `imageUrls` | IMAGE | ✔ | — | 最多 14 张，数组 |
| `prompt` | STRING | ✔ | 操作指令： 参考我上传的这张人物线稿图。必须百分之百忠实于原线稿的线条结构，不得有任何线条的增加或减少。 上色要求： 将其处理成一种复古的日式赛博朋克漫画风格。给头发上色为淡紫色，皮肤为自然的暖色调，衣服赋予银色金属涂层质感。 背景与光影： 背景是一个霓虹闪烁的雨后街道。让蓝绿色的霓虹灯光作为主光源，映射在人物身体的左侧，形成细腻的拉丝晕光。 | — |
| `aspectRatio` | LIST |  | 1:1 | 1:1 \| 16:9 \| 9:16 \| 4:3 \| 3:4 \| 3:2 \| 2:3 \| 5:4 \| 4:5 \| 21:9 \| 1:4 \| 4:1 \| 1:8 \| 8:1 |
| `resolution` | LIST | ✔ | 1k | 1k \| 2k \| 4k |

### `nano-banana-2.1-text-to-image-economy`

- 名称：全能图片V2.1-文生图-经济版（nano-banana-2.1/text-to-image/economy）
- 能力：文生图
- 上游：`sku 2134100800000100001` / `binding 2108090560484085762`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | 一张 21:9 的电影级特写镜头。画面中心是一个复古的霓虹灯牌，上面用清晰的英文字体写着 "全能图片 V2.1"。灯牌背景是雨后的赛博朋克街道，地面有极度真实的积水倒影。五个不同风格的角色（如：戴墨镜的侦探、机械少女等）正围在灯牌旁讨论，光影呈现出细腻的变形镜头（Anamorphic）晕光效果，画质要求 4K 极精细。 | — |
| `aspectRatio` | LIST |  | 1:1 | 1:1 \| 16:9 \| 9:16 \| 4:3 \| 3:4 \| 3:2 \| 2:3 \| 5:4 \| 4:5 \| 21:9 \| 1:4 \| 4:1 \| 1:8 \| 8:1 |
| `resolution` | LIST | ✔ | 1k | 1k \| 2k \| 4k |

## 全能图片G-2.5-高质量-低价版

### `gpt-image-2.5-sunburst-image-to-image-channel-low-price`

- 名称：全能图片G-2.5-Sunburst-图生图-低价渠道版（gpt-image-2.5/sunburst/image-to-image-channel-low-price）
- 能力：图生图
- 上游：`sku 2133100000000800384` / `binding 2097876959114694658`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `imageUrls` | IMAGE | ✔ | — | 最多 10 张，数组 |
| `aspectRatio` | LIST |  | 16:9 | 1:1 \| 2:3 \| 3:2 \| 4:5 \| 5:4 \| 4:3 \| 3:4 \| 16:9 \| 9:16 \| 21:9 |
| `resolution` | LIST |  | 1k | 1k \| 2k \| 4k |

### `gpt-image-2.5-sunburst-text-to-image-channel-low-price`

- 名称：全能图片G-2.5-Sunburst-文生图-低价渠道版（gpt-image-2.5/sunburst/text-to-image-channel-low-price）
- 能力：文生图
- 上游：`sku 2133100000000800383` / `binding 2097877041067200514`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `aspectRatio` | LIST |  | 16:9 | 1:1 \| 3:2 \| 2:3 \| 5:4 \| 4:5 \| 16:9 \| 9:16 \| 21:9 \| 3:4 \| 4:3 |
| `resolution` | LIST |  | 1k | 1k \| 2k \| 4k |

## 全能图片G-2.5-极速版-低价版

### `gpt-image-2.5-flare-image-to-image-channel-low-price`

- 名称：全能图片G-2.5-Flare-图生图-低价渠道版（gpt-image-2.5/flare/image-to-image-channel-low-price）
- 能力：图生图
- 上游：`sku 2133100000000800382` / `binding 2097878797322948609`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `imageUrls` | IMAGE | ✔ | 10 | 最多 10 张，数组 |
| `aspectRatio` | LIST |  | 16:9 | 1:1 \| 2:3 \| 3:2 \| 4:5 \| 5:4 \| 4:3 \| 3:4 \| 16:9 \| 9:16 \| 21:9 |
| `resolution` | LIST |  | 1k | 1k \| 2k \| 4k |

### `gpt-image-2.5-flare-text-to-image-channel-low-price`

- 名称：全能图片G-2.5-Flare-文生图-低价渠道版（gpt-image-2.5/flare/text-to-image-channel-low-price）
- 能力：文生图
- 上游：`sku 2133100000000800381` / `binding 2097878922506145793`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `aspectRatio` | LIST |  | 16:9 | 1:1 \| 3:2 \| 2:3 \| 5:4 \| 4:5 \| 16:9 \| 9:16 \| 21:9 \| 3:4 \| 4:3 |
| `resolution` | LIST |  | 1k | 1k \| 2k \| 4k |

## 全能图片G-2.0-官方版

### `gpt-image-2-image-to-image-official-stable`

- 名称：全能图片G-2-图生图-官方稳定版（gpt-image-2/image-to-image-official-stable）
- 能力：图生图
- 上游：`sku 2046514150500524035` / `binding 2046586338670891014`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `imageUrls` | IMAGE | ✔ | 16 | 最多 16 张，数组 |
| `aspectRatio` | LIST |  | 16:9 | 1:1 \| 2:3 \| 3:2 \| 3:4 \| 4:3 \| 4:5 \| 5:4 \| 9:16 \| 16:9 \| 21:9 |
| `resolution` | LIST | ✔ | 2k | 1k \| 2k \| 4k |
| `quality` | LIST | ✔ | medium | low \| medium \| high |

### `gpt-image-2-text-to-image-official-stable`

- 名称：全能图片G-2-文生图-官方稳定版（gpt-image-2/text-to-image-official-stable）
- 能力：文生图
- 上游：`sku 2046514150500524034` / `binding 2046586338670891013`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `aspectRatio` | LIST | ✔ | 16:9 | 1:1 \| 2:3 \| 3:2 \| 3:4 \| 4:3 \| 4:5 \| 5:4 \| 9:16 \| 16:9 \| 21:9 |
| `resolution` | LIST | ✔ | 2k | 1k \| 2k \| 4k |
| `quality` | LIST | ✔ | medium | low \| medium \| high |

## 全能图片G-2.0-低价版

### `gpt-image-2.0-edit-channel-low-price`

- 名称：全能图片G-2.0-图生图-低价渠道版（gpt-image-2.0/edit-channel-low-price）
- 能力：图生图
- 上游：`sku 2046503667076751361` / `binding 2046586338670891009`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | 在马克杯的正中央，添加一个精致的几何风格狐狸 Logo，Logo 下方清晰地印着文字 "Wild Fox"。请保持原图的光影结构和陶瓷质感完全不变。 然后生成一张产品介绍说明书，比例为21：9 | — |
| `imageUrls` | IMAGE | ✔ | 10 | 最多 10 张，数组 |
| `aspectRatio` | LIST |  | 1:1 | 1:1 \| 2:3 \| 3:2 \| 4:5 \| 5:4 \| 4:3 \| 3:4 \| 16:9 \| 9:16 \| 21:9 |
| `resolution` | LIST |  | 1k | 1k \| 2k \| 4k |

### `gpt-image-2.0-text-to-image-channel-low-price`

- 名称：全能图片G-2.0-文生图-低价渠道版（gpt-image-2.0/text-to-image-channel-low-price）
- 能力：文生图
- 上游：`sku 2046514150500524033` / `binding 2046581921695485954`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | 生成一张充满未来感的咖啡馆宣传海报。画面中央是一个发光的霓虹灯招牌，上面清晰且准确地拼写着英文单词 "CyberBrew"。背景是带有极简主义和现代高级感的城市街道，光影具有强烈的 Stripe UI 风格。 | — |
| `aspectRatio` | LIST |  | 1:1 | 3:2 \| 1:1 \| 2:3 \| 5:4 \| 4:5 \| 16:9 \| 9:16 \| 21:9 \| 3:4 \| 4:3 |
| `resolution` | LIST |  | 1k | 1k \| 2k \| 4k |

## Seedream 5.0 Pro

### `seedream-v5-pro-image-to-image`

- 名称：seedream-v5-pro-图生图（seedream-v5-pro/image-to-image）
- 能力：图生图
- 上游：`sku 2133000000000504074` / `binding 2074451259320205314`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | 横版复古馆藏风美妆宣传海报，藏青深蓝色哑光底，金色细线条分割拼贴版式，画面中心放置透明滴管 5% 烟酰胺亮肤精华瓶，搭配泛黄复古手稿、香氛线稿、茉莉花卉素描、复古静物老照片做拼贴装饰，烫金字体排版，主标题大字「焕亮透亮・烟酰胺精华」，底部留白标注产品核心功效，复古做旧纸张撕边纹理，轻奢高级美术馆展览质感，柔和暖调光影，8K 商业平面广告，层次丰富精致 | — |
| `width` | STRING |  | 1024 | — |
| `height` | STRING |  | 1024 | — |
| `imageUrls` | IMAGE | ✔ | 10 | 最多 10 张，数组 |
| `resolution` | LIST |  | — | 1k \| 2k |
| `outputFormat` | LIST |  | jpeg | jpeg \| png |

### `seedream-v5-pro-text-to-image`

- 名称：seedream-v5-pro-文生图（seedream-v5-pro/text-to-image）
- 能力：文生图
- 上游：`sku 2133000000000504073` / `binding 2074451492317986818`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | 高端护肤品电商主图，纯白柔光展台，玻璃精华瓶，商业写实摄影，柔和侧逆光，干净无杂物。16:9 | — |
| `width` | STRING |  | 1024 | — |
| `height` | STRING |  | 1024 | — |
| `resolution` | LIST |  | 2k | 1k \| 2k |
| `outputFormat` | LIST |  | jpeg | jpeg \| png |

## Seedream V4.7

### `seedream-v4.7-image-to-image`

- 名称：seedream-v4.7-图生图（seedream-v4.7/image-to-image）
- 能力：图生图
- 上游：`sku 2133100000000800386` / `binding 2102298040651091970`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | [动作：更换服装] 针对 [对象：参考图中的女性模特]，将其服装替换为 [目标特征：一件带有精致金色刺绣的高级祖母绿丝绸晚礼服]。[约束：保持主体身份、面部特征、皮肤纹理以及原有的柔和摄影棚光影布局完全一致]。确保布料的垂坠感和光泽度达到照片级写实，边缘细腻。 | — |
| `width` | INT |  | 2048 | — |
| `height` | INT |  | 2048 | — |
| `imageUrls` | IMAGE | ✔ | — | 最多 10 张，数组 |
| `sequentialImageGeneration` | LIST |  | disabled | disabled \| auto |
| `maxImages` | INT |  | 1 | — |
| `resolution` | LIST |  | — | 1k \| 2k \| 4k |

### `seedream-v4.7-text-to-image`

- 名称：seedream-v4.7-文生图（seedream-v4.7/text-to-image）
- 能力：文生图
- 上游：`sku 2133100000000800385` / `binding 2102298301075427330`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | 一组主题为“禅之和谐”的专业 2x2 网格海报系列。 画格 1： 传统日式茶室的极简远景，带有柔和的晨光。 画格 2： 带有细腻竹纹的抹茶刷的微距特写。 画格 3： 陶瓷花瓶中单枝樱花的穿插中景。 画格 4： 陶瓷茶杯中冒出蒸汽的俯视镜头。 设计要求： 所有画格必须共享统一的柔和大地色调和电影级光影。在网格上方中心位置保留一条干净的水平留白区域，作为标题占位符。 | — |
| `width` | INT |  | 2048 | — |
| `height` | INT |  | 2048 | — |
| `sequentialImageGeneration` | LIST |  | disabled | disabled \| auto |
| `maxImages` | INT |  | 1 | — |
| `resolution` | LIST |  | — | 1k \| 2k \| 4k |

## 全能图片V2-lite-官方版

### `nano-banana2-gemini31flash-lite-image-to-image-official-stable`

- 名称：全能图片V2-lite-图生图-官方稳定版（nano-banana2-gemini31flash-lite/image-to-image-official-stable）
- 能力：图生图
- 上游：`sku 2133000000000504060` / `binding 2072264307594526721`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `imageUrls` | IMAGE | ✔ | https://www.runninghub.cn/view?filename=a26ad402794d81e5de31c64e296d10831be7691858a4a45270ac98c26fe53400.png&type=input&subfolder=&Rh-Comfy-Auth=<REDACTED>&Rh-Identify=<REDACTED>&rand=0.7629509252542661 | 最多 4 张，数组 |
| `prompt` | STRING | ✔ | 将背景替换为阳光海滩，保持主体不变。 | — |
| `aspectRatio` | LIST |  | auto | auto \| 1:1 \| 16:9 \| 9:16 \| 4:3 \| 3:4 \| 3:2 \| 2:3 \| 5:4 \| 4:5 \| 21:9 \| 4:1 \| 1:4 \| 8:1 \| 1:8 |

### `nano-banana2-gemini31flash-lite-text-to-image-official-stable`

- 名称：全能图片V2-lite-文生图-官方稳定版（nano-banana2-gemini31flash-lite/text-to-image-official-stable）
- 能力：文生图
- 上游：`sku 2133000000000504059` / `binding 2072264503015538690`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | 黄昏时分的山峦风景，柔和金色光线，画面宁静优美。 | — |
| `aspectRatio` | LIST |  | 1:1 | 1:1 \| 16:9 \| 9:16 \| 4:3 \| 3:4 \| 3:2 \| 2:3 \| 5:4 \| 4:5 \| 21:9 \| 4:1 \| 1:4 \| 8:1 \| 1:8 |

## 全能图片V2-lite-低价版

### `nano-banana2-gemini31flash-lite-image-to-image-channel-low-price`

- 名称：全能图片V2-lite-图生图-低价渠道版（nano-banana2-gemini31flash-lite/image-to-image-channel-low-price）
- 能力：图生图
- 上游：`sku 2072152437223096321` / `binding 2072264000399507457`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `imageUrls` | IMAGE | ✔ | https://www.runninghub.cn/view?filename=61809537148b715e18e027f3a68d286aa010dd048f5a482d93d9bd9581575d18.jpg&type=input&subfolder=&Rh-Comfy-Auth=<REDACTED>&Rh-Identify=<REDACTED>&rand=0.5982331597336877 | 最多 10 张，数组 |
| `prompt` | STRING | ✔ | 请基于我上传的原始图片进行图生图创作，保留人物的真实身份特征、五官比例、脸型基础、发型轮廓和整体气质，不要改变人物身份。将画面转化为电影感雨夜都市街头风格：人物穿着黑色长风衣和白色衬衫，站在东京雨后的街道中央，湿润地面反射霓虹灯光，远处有模糊车辆和行人经过。保持人物面部清晰自然，皮肤质感真实，表情平静、有故事感，眼神看向远方。背景采用浅景深虚化，增强空间层次。整体色调偏青蓝、紫色和霓虹光，光线柔和但有电影级对比度。画面需要真实摄影质感，35mm镜头，4K超高清，高级电影调色，细节丰富，氛围安静、克制、都市感强。不要动漫化，不要过度美颜，不要改变脸部结构，不要生成多余人物，不要让手部和五官变形。 | — |
| `aspectRatio` | LIST |  | 9:16 | 1:1 \| 16:9 \| 9:16 \| 4:3 \| 3:4 \| 3:2 \| 2:3 \| 5:4 \| 4:5 \| 21:9 \| 1:4 \| 4:1 \| 1:8 \| 8:1 |

### `nano-banana2-gemini31flash-lite-text-to-image-channel-low-price`

- 名称：全能图片V2-lite-文生图-低价渠道版（nano-banana2-gemini31flash-lite/text-to-image-channel-low-price）
- 能力：文生图
- 上游：`sku 2072152391396130818` / `binding 2072263712926105602`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | 一级方程式赛车正在摩纳哥赛道高速行驶。镜头采用官方赛事转播风格，无人机俯拍、车载镜头、长焦跟拍相结合。赛车高速过弯，轮胎与地面摩擦产生火花。观众席人群欢呼，现场气氛紧张刺激。镜头快速切换，具有真实电视直播效果。阳光照射在赛车车身上产生金属反射。赛道周围是海岸线和豪华游艇。引擎轰鸣声仿佛穿透画面，空气因高速运动产生轻微扭曲。整体节奏极快，强调速度、竞技和极限操控。真实空气动力学细节，轮胎磨损痕迹清晰可见。电影级运动摄影，高动态范围画面，超高清4K，真实F1赛事直播质感。 | — |
| `aspectRatio` | LIST |  | 9:16 | 1:1 \| 16:9 \| 9:16 \| 4:3 \| 3:4 \| 3:2 \| 2:3 \| 5:4 \| 4:5 \| 21:9 \| 1:4 \| 4:1 \| 1:8 \| 8:1 |

## 全能图片X -Pro-官方版

### `xai-rhart-imagine-image-quality-edit-official-stable`

- 名称：全能图片X-高质量图片编辑-官方稳定版（xai/rhart-imagine-image-quality/edit-official-stable）
- 能力：图生图
- 上游：`sku 2054086928526929954` / `binding 2056302668877676546`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | 主角为年轻女性。使用参考图中的精确面部，保留身份特征和自然皮肤纹理。构图排列如滚动的记忆时间轴，捕捉于重叠的电影画幅和底片中。每一帧展现不同的情感微瞬间：行走时大笑、望向窗外、对镜整理头发、手持咖啡以及温柔的抓拍微笑。 | — |
| `imageUrl` | IMAGE | ✔ | https://www.runninghub.cn/view?filename=b6c99ef689ab9e1bf57af7ba56b4f51c73431d6230192db28de7d843ad7219c9.png&type=input&subfolder=&Rh-Comfy-Auth=<REDACTED>&Rh-Identify=<REDACTED>&rand=0.6937836129730577 | 最多 1 张 |
| `aspectRatio` | LIST |  | auto | auto \| 1:1 \| 16:9 \| 9:16 \| 4:3 \| 3:4 \| 3:2 \| 2:3 |
| `resolution` | LIST | ✔ | 1k | 1k \| 2k |
| `numImages` | LIST | ✔ | 1 | 1 \| 2 \| 3 \| 4 |
| `outputFormat` | LIST |  | jpeg | jpeg \| png \| webp |

### `xai-rhart-imagine-image-quality-text-to-image-official-stable`

- 名称：全能图片X-高质量文生图-官方稳定版（xai/rhart-imagine-image-quality/text-to-image-official-stable）
- 能力：文生图
- 上游：`sku 2054086928526929955` / `binding 2056301302629285890`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ |  角色： 画仙，绝美空灵，眼波灵动，红唇轻启，气质高贵神秘。手持耀目玉笔，旁边有梦马。顶级国风动漫奇幻CG，电影级东方幻想大片质感，画面整体色彩丰富，超现实主义视觉体验。 | — |
| `aspectRatio` | LIST |  | 1:1 | 1:1 \| 16:9 \| 9:16 \| 4:3 \| 3:4 \| 3:2 \| 2:3 |
| `resolution` | LIST | ✔ | 1k | 1k \| 2k |
| `numImages` | LIST | ✔ | 1 | 1 \| 2 \| 3 \| 4 |
| `outputFormat` | LIST |  | jpeg | jpeg \| png \| webp |

## 全能图片X-官方版

### `xai-grok-imagine-image-edit-official-stable`

- 名称：全能图片X-图片编辑-官方稳定版（xai/grok-imagine-image/edit-official-stable）
- 能力：图生图
- 上游：`sku 2046514150500524052` / `binding 2046586338670891016`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | 把图中女孩的衣服换成夏季的连衣裙 | — |
| `image` | IMAGE | ✔ | https://www.runninghub.cn/view?filename=271289577e804e21baf6d8a6fa4cc1dd42016d76aad736d152841b8fbe0cc6e1.png&type=input&subfolder=&Rh-Comfy-Auth=<REDACTED>&Rh-Identify=<REDACTED>&rand=0.36534524330973017 | 最多 1 张 |

### `xai-grok-imagine-image-text-to-image-official-stable`

- 名称：全能图片X-文生图片-官方稳定版（xai/grok-imagine-image/text-to-image-official-stable）
- 能力：文生图
- 上游：`sku 2046514150500524053` / `binding 2046586338670891015`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `aspectRatio` | LIST |  | 1:1 | 2:1 \| 20:9 \| 16:9 \| 4:3 \| 3:2 \| 1:1 \| 2:3 \| 3:4 \| 9:16 \| 9:20 \| 1:2 |
| `outputFormat` | LIST | ✔ | jpeg | jpeg \| png |

## 全能图片Pro-官方版

### `nano-banana-pro-edit-official-stable`

- 名称：全能图片PRO-图生图-官方稳定版（nano-banana-pro/edit-official-stable）
- 能力：图生图
- 上游：`sku 2004544343584849921` / `binding 2044241377988206594`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `imageUrls` | IMAGE | ✔ | 10 | 最多 10 张，数组 |
| `prompt` | STRING | ✔ | — | — |
| `resolution` | LIST | ✔ | 1k | 1k \| 2k \| 4k |
| `aspectRatio` | LIST |  | 3:4 | 1:1 \| 3:2 \| 2:3 \| 3:4 \| 4:3 \| 4:5 \| 5:4 \| 9:16 \| 16:9 \| 21:9 |

### `nano-banana-pro-text-to-image-official-stable`

- 名称：全能图片PRO-文生图-官方稳定版（nano-banana-pro/text-to-image-official-stable）
- 能力：文生图
- 上游：`sku 2004544597055029250` / `binding 2044240918149881857`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `resolution` | LIST | ✔ | 1k | 1k \| 2k \| 4k |
| `prompt` | STRING | ✔ | — | — |
| `aspectRatio` | LIST |  | 3:4 | 1:1 \| 3:2 \| 2:3 \| 3:4 \| 4:3 \| 4:5 \| 5:4 \| 9:16 \| 16:9 \| 21:9 |

## 全能图片Pro-低价版

### `nano-banana-pro-edit-channel-low-price`

- 名称：全能图片PRO-图生图-低价渠道版（nano-banana-pro/edit-channel-low-price）
- 能力：图生图
- 上游：`sku 2004543527918551041` / `binding 2044240668513296385`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `imageUrls` | IMAGE | ✔ | 10 | 最多 10 张，数组 |
| `prompt` | STRING | ✔ | — | — |
| `aspectRatio` | LIST |  | 3:4 | 1:1 \| 16:9 \| 9:16 \| 4:3 \| 3:4 \| 3:2 \| 2:3 \| 5:4 \| 4:5 \| 21:9 |
| `resolution` | LIST | ✔ | 1k | 1k \| 2k \| 4k |

### `nano-banana-pro-text-to-image-channel-low-price`

- 名称：全能图片PRO-文生图-低价渠道版（nano-banana-pro/text-to-image-channel-low-price）
- 能力：文生图
- 上游：`sku 2004543847939751938` / `binding 2044235717485551618`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `aspectRatio` | LIST |  | 9:16 | 1:1 \| 16:9 \| 9:16 \| 4:3 \| 3:4 \| 3:2 \| 2:3 \| 5:4 \| 4:5 \| 21:9 |
| `resolution` | LIST | ✔ | 1k | 1k \| 2k \| 4k |

## 全能图片2.0-官方版

### `nano-banana2-gemini31flash-image-to-image-official-stable`

- 名称：全能图片V2-图生图-官方稳定版（nano-banana2-gemini31flash/image-to-image-official-stable）
- 能力：图生图
- 上游：`sku 2027661818379649025` / `binding 2043957479815327745`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `imageUrls` | IMAGE | ✔ | — | 最多 14 张，数组 |
| `prompt` | STRING | ✔ | — | — |
| `aspectRatio` | LIST |  | 9:16 | 1:1 \| 16:9 \| 9:16 \| 4:3 \| 3:4 \| 3:2 \| 2:3 \| 5:4 \| 4:5 \| 21:9 \| 1:4 \| 4:1 \| 1:8 \| 8:1 |
| `resolution` | LIST | ✔ | 1k | 1k \| 2k \| 4k |

### `nano-banana2-gemini31flash-text-to-image-official-stable`

- 名称：全能图片V2-文生图-官方稳定版（nano-banana2-gemini31flash/text-to-image-official-stable）
- 能力：文生图
- 上游：`sku 2027658953443524610` / `binding 2043958898261831682`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `aspectRatio` | LIST |  | 21:9 | 1:1 \| 16:9 \| 9:16 \| 4:3 \| 3:4 \| 3:2 \| 2:3 \| 5:4 \| 4:5 \| 21:9 \| 1:4 \| 4:1 \| 1:8 \| 8:1 |
| `resolution` | LIST | ✔ | 1k | 1k \| 2k \| 4k |

## 全能图片2.0-低价版

### `nano-banana2-gemini31flash-image-to-image-channel-low-price`

- 名称：全能图片V2-图生图-低价渠道版（nano-banana2-gemini31flash/image-to-image-channel-low-price）
- 能力：图生图
- 上游：`sku 2027196343409463297` / `binding 2043951705349238786`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `imageUrls` | IMAGE | ✔ | — | 最多 10 张，数组 |
| `prompt` | STRING | ✔ | — | — |
| `aspectRatio` | LIST |  | 9:16 | 1:1 \| 16:9 \| 9:16 \| 4:3 \| 3:4 \| 3:2 \| 2:3 \| 5:4 \| 4:5 \| 21:9 \| 1:4 \| 4:1 \| 1:8 \| 8:1 |
| `resolution` | LIST | ✔ | 1k | 1k \| 2k \| 4k |

### `nano-banana2-gemini31flash-text-to-image-channel-low-price`

- 名称：全能图片V2-文生图-低价渠道版（nano-banana2-gemini31flash/text-to-image-channel-low-price）
- 能力：文生图
- 上游：`sku 2027192837726294017` / `binding 2043954826653806594`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `aspectRatio` | LIST |  | 9:16 | 1:1 \| 16:9 \| 9:16 \| 4:3 \| 3:4 \| 3:2 \| 2:3 \| 5:4 \| 4:5 \| 21:9 \| 1:4 \| 4:1 \| 1:8 \| 8:1 |
| `resolution` | LIST | ✔ | 1k | 1k \| 2k \| 4k |

## Seedream 4.6

### `bytedance-jimeng-4.6-image-to-image`

- 名称：即梦图片 4.6 图生图（bytedance/jimeng-4.6/image-to-image）
- 能力：图生图
- 上游：`sku 2055229427329323016` / `binding 2061633857322795010`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | 写实摄影，细节拉满。模特身穿轻奢晚礼服，剪裁精致、装饰精巧。立于古典宫殿大理石楼梯之上，侧身转头回眸，神态温婉动人。宫殿恢弘大气，暖调灯光错落，水晶灯饰流光溢彩，氛围感十足，人像线条优美，电影质感。 | — |
| `imageUrls` | IMAGE | ✔ | https://www.runninghub.cn/view?filename=d505c90c7f9bf50d7c000bb23b451d686fe3d046dbd47959941ceda9c5af05ab.png&type=input&subfolder=&Rh-Comfy-Auth=<REDACTED>&Rh-Identify=<REDACTED>&rand=0.08658842641241848 | 最多 14 张，数组 |
| `width` | STRING |  | — | — |
| `height` | STRING |  | — | — |
| `scale` | LIST |  | 50 | 1 \| 2 \| 3 \| 4 \| 5 \| 6 \| 7 \| 8 \| 9 \| 10 \| 11 \| 12 \| 13 \| 14 \| 15 \| 16 \| 17 \| 18 \| 19 \| 20 \| 21 \| 22 \| 23 \| 24 …（100 项） |
| `forceSingle` | LIST |  | false | true \| false |
| `minRatio` | STRING |  | 0.333333 | — |
| `maxRatio` | STRING |  | 3 | — |

### `bytedance-jimeng-4.6-text-to-image`

- 名称：即梦图片 4.6 文生图（bytedance/jimeng-4.6/text-to-image）
- 能力：文生图
- 上游：`sku 2055229427329323015` / `binding 2061635352055300098`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | 专业日系动漫插画风格，完整全身人像。塑造一位颜值出众的二次元少女，五官刻画精致立体，眼瞳通透莹亮，眼神灵动有神，睫毛纤长分明，脸型线条柔和自然。发型层次丰富，发丝轻盈飘逸，每一缕头发都刻画细腻，光泽感自然。身着设计精巧的特色服饰，布料纹理、蕾丝、蝴蝶结等装饰纹路清晰可见，穿搭风格清新雅致。人物姿态舒展优雅，肢体比例标准自然，动作灵动柔美。背景搭配梦幻唯美的场景，光影层次丰富，柔光漫洒，明暗过渡自然舒适。整体配色通透柔和，色调和谐治愈，线条流畅干净，上色均匀饱满，画面氛围感十足，构图考究大气，人物神态生动鲜活，无五官扭曲、肢体变形等问题，整体呈现出正统番剧原画般的高品质视觉效果。 | — |
| `width` | STRING |  | — | — |
| `height` | STRING |  | — | — |
| `scale` | LIST |  | 50 | 1 \| 2 \| 3 \| 4 \| 5 \| 6 \| 7 \| 8 \| 9 \| 10 \| 11 \| 12 \| 13 \| 14 \| 15 \| 16 \| 17 \| 18 \| 19 \| 20 \| 21 \| 22 \| 23 \| 24 …（100 项） |
| `forceSingle` | LIST |  | false | true \| false |
| `minRatio` | STRING |  | 0.333333 | — |
| `maxRatio` | STRING |  | 3 | — |

## Seedream 5.0 Lite

### `seedream-v5-lite-image-to-image`

- 名称：seedream-v5-lite-图生图（seedream-v5-lite/image-to-image）
- 能力：图生图
- 上游：`sku 2026215209183760386` / `binding 2043944928629043202`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `width` | INT |  | 2048 | — |
| `height` | INT |  | 2048 | — |
| `imageUrls` | IMAGE | ✔ | 10 | 最多 10 张，数组 |
| `sequentialImageGeneration` | LIST |  | disabled | disabled \| auto |
| `maxImages` | INT |  | 1 | — |
| `resolution` | LIST |  | — | 2k \| 3k |

### `seedream-v5-lite-text-to-image`

- 名称：seedream-v5-lite-文生图（seedream-v5-lite/text-to-image）
- 能力：文生图
- 上游：`sku 2026214940576337921` / `binding 2043959790088302594`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `width` | INT |  | 2048 | — |
| `height` | INT |  | 2048 | — |
| `sequentialImageGeneration` | LIST |  | disabled | disabled \| auto |
| `maxImages` | INT |  | 1 | — |
| `toolsType` | LIST |  | web_search | web_search |
| `resolution` | LIST |  | — | 2k \| 3k |

## Seedream 4.0

### `seedream-v4-image-to-image`

- 名称：seedream-v4-图生图（seedream-v4/image-to-image）
- 能力：图生图
- 上游：`sku 2013062293031809026` / `binding 2043960317954043906`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `width` | INT |  | 2048 | — |
| `height` | INT |  | 2048 | — |
| `imageUrls` | IMAGE | ✔ | 10 | 最多 10 张，数组 |
| `sequentialImageGeneration` | LIST |  | disabled | disabled \| auto |
| `maxImages` | INT |  | 1 | — |
| `resolution` | LIST |  | — | 1k \| 2k \| 4k |

### `seedream-v4-text-to-image`

- 名称：seedream-v4-文生图（seedream-v4/text-to-image）
- 能力：文生图
- 上游：`sku 2013061949732220929` / `binding 2043960970222841857`
- 计费：积分（需 `allow_paid=true`）

| 参数 | 类型 | 必填 | 默认 | 可选值 |
|---|---|---|---|---|
| `prompt` | STRING | ✔ | — | — |
| `width` | INT |  | 2048 | — |
| `height` | INT |  | 2048 | — |
| `sequentialImageGeneration` | LIST |  | disabled | disabled \| auto |
| `maxImages` | INT |  | 1 | — |
| `resolution` | LIST |  | — | 1k \| 2k \| 4k |

