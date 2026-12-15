<div align="center">

<img src="./logo.png" alt="剪驿 ClipBridge Logo" width="72">

# 剪驿 ClipBridge

**跨网络、自托管的加密剪贴板同步工具**

_跨网络实时同步 • 端到端加密 • macOS / Windows • 文本 / 图片 / 文件 / 富文本_

[![Release](https://img.shields.io/github/v/release/mokeyjay/ClipBridge?logo=github)](https://github.com/mokeyjay/ClipBridge/releases/latest)
[![Release CI](https://img.shields.io/github/actions/workflow/status/mokeyjay/ClipBridge/release.yml?label=Release%20CI&logo=githubactions&logoColor=white)](https://github.com/mokeyjay/ClipBridge/actions/workflows/release.yml)
[![Docker](https://img.shields.io/badge/GHCR-amd64%20%7C%20arm64-2496ED?logo=docker&logoColor=white)](https://github.com/mokeyjay/ClipBridge/pkgs/container/clipbridge)
[![Go Version](https://img.shields.io/github/go-mod/go-version/mokeyjay/ClipBridge?filename=server/go.mod&logo=go&logoColor=white)](./go.work)
[![License](https://img.shields.io/github/license/mokeyjay/ClipBridge)](./LICENSE)

</div>

---

<div align="center">
<img src="./app.jpg" alt="剪驿 ClipBridge 主界面" width="500">
</div>

不局限于同一局域网，剪驿通过轻量自托管中继，为 macOS 与 Windows 提供跨网络的实时剪贴板同步体验  
无论是在公司与家里、热点与宽带之间，复制与粘贴都能自然衔接，无需改变既有习惯  
所有剪贴板内容均在离开设备前完成端到端加密，并仅在目标设备上解密  
自托管服务端只承担临时密文中继，送达即删，始终无法读取内容本身

## ✨ 特性

| 能力 | 说明 |
| --- | --- |
| 🌐 **跨网络同步** | 不受同一局域网限制，公网、跨网段、公司与家里随时实时同步 |
| 🔐 **端到端加密** | 内容在设备上加密，服务端无法解密，只能看到「谁发给谁、多大、什么类型」 |
| 🏠 **完全自托管** | 单容器 + SQLite，一条 `docker compose up -d` 跑起来 |
| 📋 **类型丰富** | 文本、图片、单个文件、富文本（RTF / HTML）都能同步 |
| 🖥️ **原生客户端** | macOS 菜单栏 + Windows 托盘应用，安静地待在后台 |
| 🧭 **同步策略** | 可按账号、按设备控制同步类型、大小上限和同步方向 |
| 🧹 **不留历史** | 内容只投递给当前在线的设备，送达即从服务器删除 |
| 🎛️ **Web 控制台** | 用户、设备、配对、日志都在浏览器里管理 |

## 🚀 快速开始

### 1. 启动服务端

```bash
mkdir clipbridge && cd clipbridge
curl -fsSLO https://raw.githubusercontent.com/mokeyjay/ClipBridge/main/docker-compose.yml
docker compose up -d
docker compose logs clipbridge
```

> ⚠️ 首次启动的日志里会打印一次性的管理员账号和密码，请立即保存。

启动后有两个入口：

| 入口 | 地址 | 说明 |
| --- | --- | --- |
| Web 控制台 | `http://127.0.0.1:8080` | 默认只绑定本机；公网使用请套 HTTPS 反向代理 |
| 客户端端口 | `https://<服务器>:8443` | 客户端直连，**不要在它前面套反向代理** |

> 客户端通过核对 `8443` 端口的证书指纹来防中间人，代理会替换证书导致所有设备连不上。反向代理配置、备份、升级等细节见 [Docker 部署](./docs/docker.md)。

### 2. 安装客户端

从 [Releases](https://github.com/mokeyjay/ClipBridge/releases/latest) 下载最新版本对应的压缩包（`<版本>` 即发布 tag，如 `v1.0`）：

| 平台 | 下载文件 |
| --- | --- |
| macOS 13+（Apple Silicon） | `ClipBridge_<版本>_macos_arm64.zip` |
| macOS 13+（Intel） | `ClipBridge_<版本>_macos_amd64.zip` |
| Windows 10 22H2+ / 11（amd64） | `ClipBridge_<版本>_windows_amd64.zip` |

> Windows 10 如果没装过 WebView2 Runtime 需要补一下；Windows 11 已内置。

### 3. 配对设备

1. 用管理员账号登录 Web 控制台，创建一个普通用户
2. 切换到普通用户，在「配对」页生成 6 位配对码
3. 客户端填入 `https://<服务器>:8443` 和配对码，核对并确认证书指纹
4. 回到 Web 控制台批准这个配对请求

每台设备重复一次配对即可。设备同时在线时，复制内容就会自动同步。

## 🧭 常见用法

### 调整同步行为

- 在 Web 控制台设置账号级默认值：允许的类型、大小上限、自动同步阈值等
- 在每台客户端上可以按需覆盖，并选择双向、仅上传或仅下载
- 超过自动同步阈值的内容会弹系统通知让你确认，不会静默传输大文件

### 升级

```bash
# 默认 latest 直接拉取；若在 .env 中固定了 CLIPBRIDGE_VERSION，先改成新版本号
docker compose pull && docker compose up -d
```

数据库迁移在启动时自动完成。升级前的备份方法见 [Docker 部署](./docs/docker.md#升级)。

首个正式版是对外发布的数据基线，不支持从开发期（beta）数据库升级。开发实例请另建数据目录重新初始化，并重新配对设备。

### 忘记管理员密码

```bash
docker compose stop clipbridge
docker compose run --rm clipbridge -reset-admin-password
docker compose start clipbridge
```

### 移除设备

在 Web 控制台禁用或吊销设备，它会立即掉线；想重新加入就再走一次配对。

## ⚠️ 使用须知

- ClipBridge 做的是**在线设备间的实时同步**，不是剪贴板历史云盘——复制时对方不在线，这条内容就不会补发
- 文件同步以**单个文件**为单位，多个文件不会自动打包
- Docker Compose 默认使用 `latest` 镜像，生产环境建议在 `.env` 中固定 `CLIPBRIDGE_VERSION` 并定期备份数据卷

## 📚 进阶文档

- [Docker 部署](./docs/docker.md) —— 端口模型、反向代理、数据卷、备份、升级
- [配置参考](./docs/configuration.md) —— 服务端 `config.yaml`、策略层级、客户端配置与文件位置
- [安全模型](./docs/security.md) —— 加密流程、信任建立、服务端能看到什么
- [自行编译](./docs/building.md) —— 工具链、各平台构建与开发脚本
