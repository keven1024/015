<div align="center"><a name="readme-top"></a>

# 015

015 (/ˈzɪərəʊ wʌn faɪv/, "zero-one-five") 是一个支持selfhosted的临时文件分享平台。专注于提供一次性，临时的文件和文本上传，处理，分享服务。项目名称来源于DARLING in the FRANXX的 [莓](https://darling-in-the-franxx.fandom.com/wiki/Ichigo)

一个基于 Vue 3 + Nuxt 4 + Go 构建的现代文件分享网站，支持文件上传、文本分享、图片压缩、并发处理、秒传功能等，具备完整的分享管理和访问控制体系。

![015 Platform Overview](/.github/image/0.png)

[English](README.md) | 中文

</div>

## 🌟 功能特性

### 核心功能

- 🖼️ **高性能文件上传** - 支持大文件切片上传，前端计算文件哈希实现秒传
- 📱 **响应式设计** - 基于 Tailwind V4 + Reka UI 的现代化 UI，适配各种设备
- ⚡ **并发处理** - 使用 Web Worker 进行前端 Hash 计算，后端队列系统处理任务
- 🌐 **多语言支持** - 支持简体中文、繁体中文、英语、日语、韩语、法语和德语
- 🔗 **分享管理** - 灵活的分享链接生成和管理系统

### 文件处理

- 🔄 **智能秒传** - 基于文件哈希和文件大小的前端秒传检测，避免重复上传
- 📷 **图片压缩** - 支持对上传图片进行异步压缩处理
- 🖼️ **文件预览** - 支持图片和视频内容预览，并展示其他文件的类型与基本信息
- 📊 **上传统计** - 实时显示上传进度和文件信息
- 🌈 **断点续传** - 支持上传中断后的续传功能

### 高级功能

- 🎛️ **分享控制** - 支持密码保护、下载次数限制、过期时间设置
- 🔍 **取件码系统** - 支持取件码分享，简化分享难度
- ⚡ **队列处理** - 基于 Redis + Asynq 的异步任务处理系统
- 🗂️ **文件管理** - 完整的文件生命周期管理
- 📷 **图片处理** - 图片压缩、格式转换等处理功能
- 🏷️ **下载控制** - 基于 JWT 的下载令牌管理系统

## 📸 截图预览

| 选择文件上传页面          | 输入文本上传页面          |
| ------------------------- | ------------------------- |
| ![](/.github/image/1.png) | ![](/.github/image/2.png) |

| 多选文件上传              | 文件上传进度热力图        |
| ------------------------- | ------------------------- |
| ![](/.github/image/3.png) | ![](/.github/image/4.png) |

| 文件上传进度条            | 文件上传成功页面          |
| ------------------------- | ------------------------- |
| ![](/.github/image/5.png) | ![](/.github/image/6.png) |

## 🚀 快速开始

### Docker Compose

需要 Docker 和 Docker Compose。下载本仓库的 [docker-compose.yml](docker-compose.yml) 和 [config.example.yaml](config.example.yaml)，放在同一目录，然后：

```bash
cp config.example.yaml config.yaml
# 编辑 config.yaml，然后启动
docker compose up -d
```

将 `share.download_secret`、`share.password_salt` 和 `share.session_salt` 替换为不同的随机密钥，并将 `site.url` 设置为实际访问地址（本机示例为 `http://localhost:8080`）。示例 Compose 中 Redis 的地址为 `redis://redis:6379/0`，容器内上传路径为 `/uploads`；可按需配置上传容量、功能开关和 SMTP。

启动后访问 `http://localhost:8080`。上传文件保存在当前目录的 `uploads/`；示例 Compose 未为 Redis 配置持久化卷，正式使用时请根据需要配置持久化和备份。

应用镜像默认信任 Cloudflare 的代理 IP 段和 Docker 网桥代理地址段 `172.17.0.0/24`。如需覆盖，可在 Compose 的 app `environment` 中设置 `TRUSTED_PROXY_IPS`，值为以空格分隔的 IP 地址或 CIDR 网段（参见 `docker-compose.yml` 中的示例）。请及时更新网段，并仅保留可信代理的地址。`CLIENT_IP_HEADERS` 设置 Caddy 用于识别客户端 IP 的请求头，多个请求头以空格分隔，默认为 `CF-Connecting-IP`；请确保受信任代理安全地设置这些请求头。修改环境变量后需重新创建 app 容器。

## 🏗️ 技术架构

### 前端技术栈

- **Vue 3** - 渐进式 JavaScript 框架
- **Nuxt 4** - Vue.js 全栈框架
- **TypeScript** - 完整的类型安全
- **Tailwind CSS** - 原子化 CSS 框架
- **Reka UI** - 现代化组件库
- **Pinia** - 状态管理
- **TanStack Query** - 数据获取和缓存
- **Nuxt 文件路由** - 页面与路由管理
- **Nuxt I18n / Vue I18n** - 国际化支持

### 后端技术栈

- **Go 1.26.10** - 高性能服务器端语言
- **Echo** - 高性能 HTTP 框架
- **Redis** - 缓存和会话存储
- **Asynq** - 异步任务队列
- **JWT** - 下载访问令牌
- **Zap** - 结构化日志

### 构建系统

- **Node.js** - 服务器端运行时
- **pnpm** - 快速包管理器
- **Lefthook** - Git hooks 管理
- **Prettier** - 代码格式化

### 存储架构

- **文件存储** - 本地文件系统存储
- **Redis 缓存** - 分享信息、文件元数据缓存
- **队列系统** - 异步任务处理队列

## 📁 项目结构

```
015/
├── front/                    # 前端应用 (Vue 3 + Nuxt 4)
│   ├── components/           # Vue 组件与 UI 组件
│   ├── pages/                # 文件路由页面
│   ├── composables/          # 组合式函数
│   ├── i18n/                 # 前端国际化资源
│   ├── assets/               # 样式等静态资源
│   ├── plugins/              # Nuxt 插件
│   └── server/               # Nuxt 服务端配置接口
├── backend/                  # API 服务 (Go + Echo)
│   ├── internal/
│   │   ├── controllers/      # HTTP 控制器
│   │   ├── services/         # 业务逻辑
│   │   └── utils/            # 后端工具
│   └── middleware/           # HTTP 中间件
├── worker/                   # 异步任务处理 (Go + Asynq)
│   ├── internal/
│   │   ├── services/         # 文件、图片、通知与文本服务
│   │   ├── tasks/            # 队列任务处理器
│   │   └── utils/            # Worker 工具
│   └── middleware/           # Worker 中间件
├── pkg/                      # Go Workspace 公共模块
│   ├── geoip/                # IP 地理位置
│   ├── i18n/                 # 后端国际化
│   ├── infra/                # 配置、Redis 和队列基础设施
│   ├── mail/                 # 邮件模板与发送模块
│   ├── models/               # Redis 数据模型
│   ├── services/             # 公共服务
│   └── utils/                # 公共工具
├── go.work                   # Go Workspace 配置
└── pnpm-workspace.yaml       # pnpm Workspace 配置
```

## 🔧 开发指南

### 本地开发

需要 Node.js、pnpm（版本见根目录 `package.json`）、Go 1.26.10 和 Redis。在仓库根目录运行：

```bash
cp config.example.yaml config.yaml
# 编辑 config.yaml 并启动 Redis
pnpm install
pnpm dev
```

编辑 `config.yaml`：设置随机密钥，将 `redis.url` 指向本机 Redis（例如 `redis://localhost:6379/0`），并将 `upload.path` 设为本机已存在且可写的目录的绝对路径。前端默认运行在 `http://localhost:5000`，API 默认运行在 `http://localhost:5001`；`site.url` 应与前端访问地址一致。`pnpm install` 的准备脚本会安装 Lefthook hooks 和 Go 的 Air 热重载工具；`pnpm dev` 会生成邮件模板并启动前端、API 和 Worker。图片处理还需要 ImageMagick、pngquant、oxipng、jpegoptim、gifsicle 和 svgo 等工具（参见 [worker/Dockerfile](worker/Dockerfile)）。

### 检查与构建

```bash
pnpm lint              # 前端类型检查及 Go lint（需要 golangci-lint）
pnpm test              # 后端和 Worker 测试
pnpm --dir front build
(go build -o /tmp/015-backend ./backend)
(pnpm gen:mail && go build -o /tmp/015-worker ./worker)
```

Lefthook 会在提交时格式化暂存的前端和 Go 文件；Go 格式化需要安装 `golangci-lint`。

## 📝 开发计划

### 已完成功能 ✅

- 前端计算哈希和秒传
- 并发切片上传及使用 Web Worker 计算哈希
- 文件上传/文本上传和分享
- 支持多文件上传
- 上传统计页面
- 多语言支持
- 最大上传限制
- 后端队列系统和 Worker 处理文件
- 断点续传 (后端计算已上传部分并返回)
- 图片格式转换和压缩

### 计划功能 🚧

- 图片 OCR 复制
- 文档转 Markdown
- 文本翻译/总结

## 🤝 贡献指南

欢迎提交 Issue 和 Pull Request 来改进这个项目。

## 📄 许可证

本项目采用 [GNU AGPL v3](LICENSE) 许可证。

## 🔗 相关链接

- [Vue 3 文档](https://vuejs.org/)
- [Nuxt 4 文档](https://nuxt.com/)
- [Echo 框架文档](https://echo.labstack.com/)
- [Asynq 文档](https://github.com/hibiken/asynq)
