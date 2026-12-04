<div align="center"><a name="readme-top"></a>

# 015

015 (/ˈzɪərəʊ wʌn faɪv/, "zero-one-five") is a self-hosted temporary file sharing platform. Focused on providing one-time, temporary file and text upload, processing, and sharing services. The project name originates from [Ichigo](https://darling-in-the-franxx.fandom.com/wiki/Ichigo) from DARLING in the FRANXX.

A modern file sharing website built with Vue 3 + Nuxt 4 + Go, supporting file upload, text sharing, image compression, concurrent processing, instant transfer functionality, and more, featuring a complete sharing management and access control system.

![015 Platform Overview](/.github/image/0.png)

English | [中文](README-zh.md)

</div>

## 🌟 Features

### Core Functionality

- 🖼️ **High-Performance File Upload** - Supports large file chunked uploads with frontend file hash calculation for instant transfer
- 📱 **Responsive Design** - Modern UI based on Tailwind V4 + Reka UI, adapts to various devices
- ⚡ **Concurrent Processing** - Uses a Web Worker for frontend hash calculation and a backend queue for task processing
- 🌐 **Multi-language Support** - Supports Simplified Chinese, Traditional Chinese, English, Japanese, Korean, French, and German
- 🔗 **Share Management** - Flexible share link generation and management system

### File Processing

- 🔄 **Smart Instant Transfer** - Detects existing uploads from the file hash and size to avoid uploading duplicate data
- 📷 **Image Compression** - Supports asynchronous compression of uploaded images
- 🖼️ **File Preview** - Previews image and video content and displays type and basic information for other files
- 📊 **Upload Statistics** - Displays upload progress and file information in real time
- 🌈 **Resumable Uploads** - Resumes uploads from chunks already stored by the server

### Advanced Features

- 🎛️ **Share Control** - Supports password protection, download count limits, and expiration settings
- 🔍 **Pickup Code System** - Provides short pickup codes for easier sharing
- ⚡ **Queue Processing** - Asynchronous task processing based on Redis and Asynq
- 🗂️ **File Management** - Complete file lifecycle management
- 📷 **Image Processing** - Image compression and format conversion
- 🏷️ **Download Control** - JWT-based download token management

## 📸 Screenshots

| File Selection Upload Page | Text Input Upload Page    |
| -------------------------- | ------------------------- |
| ![](/.github/image/1.png)  | ![](/.github/image/2.png) |

| Multiple File Upload       | Upload Progress Heatmap   |
| -------------------------- | ------------------------- |
| ![](/.github/image/3.png)  | ![](/.github/image/4.png) |

| Upload Progress Bar        | Upload Success Page       |
| -------------------------- | ------------------------- |
| ![](/.github/image/5.png)  | ![](/.github/image/6.png) |

## 🚀 Quick Start

### Docker Compose

Docker and Docker Compose are required. Download [docker-compose.yml](docker-compose.yml) and [config.example.yaml](config.example.yaml) from this repository into the same directory, then run:

```bash
cp config.example.yaml config.yaml
# Edit config.yaml, then start the services
docker compose up -d
```

Replace `share.download_secret`, `share.password_salt`, and `share.session_salt` with distinct random secrets. Set `site.url` to the address used to access the site (`http://localhost:8080` for the local example). The example Compose uses `redis://redis:6379/0` for Redis and `/uploads` for the container upload path. Adjust the upload limit, feature flags, and SMTP settings as needed.

Visit `http://localhost:8080`. Uploaded files are stored in `uploads/` in the current directory. The example Compose does not configure a persistent Redis volume; configure persistence and backups as appropriate for your deployment.

The app image defaults to trusting Cloudflare's proxy IP ranges and `172.17.0.0/24` for Docker bridge proxies. To override them, set `TRUSTED_PROXY_IPS` in the app's Compose `environment` to a space-separated list of IP addresses or CIDR ranges (see the example in `docker-compose.yml`). Keep the list current and restrict it to proxies you trust. `CLIENT_IP_HEADERS` sets the space-separated headers Caddy uses to identify the client IP, defaulting to `CF-Connecting-IP`; ensure trusted proxies set these headers safely. Recreate the app container after changing the environment.

## 🏗️ Technical Architecture

### Frontend Tech Stack

- **Vue 3** - Progressive JavaScript framework
- **Nuxt 4** - Vue.js full-stack framework
- **TypeScript** - Complete type safety
- **Tailwind CSS** - Atomic CSS framework
- **Reka UI** - Modern component library
- **Pinia** - State management
- **TanStack Query** - Data fetching and caching
- **Nuxt File-based Routing** - Page and route management
- **Nuxt I18n / Vue I18n** - Internationalization support

### Backend Tech Stack

- **Go 1.26.10** - High-performance server-side language
- **Echo** - High-performance HTTP framework
- **Redis** - Caching and session storage
- **Asynq** - Asynchronous task queue
- **JWT** - Download access tokens
- **Zap** - Structured logging

### Build System

- **Node.js** - Server-side runtime
- **pnpm** - Fast package manager
- **Lefthook** - Git hooks management
- **Prettier** - Code formatting

### Storage Architecture

- **File Storage** - Local file system storage
- **Redis Cache** - Share information and file metadata caching
- **Queue System** - Asynchronous task processing queue

## 📁 Project Structure

```
015/
├── front/                    # Frontend application (Vue 3 + Nuxt 4)
│   ├── components/           # Vue and UI components
│   ├── pages/                # File-based page routes
│   ├── composables/          # Composable functions
│   ├── i18n/                 # Frontend localization resources
│   ├── assets/               # Styles and static assets
│   ├── plugins/              # Nuxt plugins
│   └── server/               # Nuxt server configuration endpoint
├── backend/                  # API service (Go + Echo)
│   ├── internal/
│   │   ├── controllers/      # HTTP controllers
│   │   ├── services/         # Business logic
│   │   └── utils/            # Backend utilities
│   └── middleware/           # HTTP middleware
├── worker/                   # Asynchronous task processing (Go + Asynq)
│   ├── internal/
│   │   ├── services/         # File, image, notification, and text services
│   │   ├── tasks/            # Queue task handlers
│   │   └── utils/            # Worker utilities
│   └── middleware/           # Worker middleware
├── pkg/                      # Shared Go Workspace modules
│   ├── geoip/                # IP geolocation
│   ├── i18n/                 # Backend localization
│   ├── infra/                # Configuration, Redis, and queue infrastructure
│   ├── mail/                 # Email templates and delivery
│   ├── models/               # Redis data models
│   ├── services/             # Shared services
│   └── utils/                # Shared utilities
├── go.work                   # Go Workspace configuration
└── pnpm-workspace.yaml       # pnpm Workspace configuration
```

## 🔧 Development Guide

### Local Development

Install Node.js, pnpm (see the version in the root `package.json`), Go 1.26.10, and Redis. From the repository root, run:

```bash
cp config.example.yaml config.yaml
# Edit config.yaml and start Redis
pnpm install
pnpm dev
```

Edit `config.yaml`: set random secrets, point `redis.url` to your local Redis instance (for example `redis://localhost:6379/0`), and set `upload.path` to an absolute path to an existing writable local directory. The frontend defaults to `http://localhost:5000` and the API to `http://localhost:5001`; set `site.url` to the frontend address. The `pnpm install` prepare script installs Lefthook hooks and the Go Air reload tool; `pnpm dev` generates email templates and starts the frontend, API, and Worker. Image processing also requires tools including ImageMagick, pngquant, oxipng, jpegoptim, gifsicle, and svgo (see [worker/Dockerfile](worker/Dockerfile)).

### Checks and Builds

```bash
pnpm lint              # Frontend type checking and Go lint (requires golangci-lint)
pnpm test              # Backend and Worker tests
pnpm --dir front build
(go build -o /tmp/015-backend ./backend)
(pnpm gen:mail && go build -o /tmp/015-worker ./worker)
```

Lefthook formats staged frontend and Go files on commit; Go formatting requires `golangci-lint`.

## 📝 Development Roadmap

### Completed Features ✅

- Frontend hash calculation and instant transfer
- Concurrent chunked uploads and hash calculation using a Web Worker
- File upload/text upload and sharing
- Multiple file upload support
- Upload statistics page
- Multi-language support
- Maximum upload limits
- Backend queue system and Worker file processing
- Resume upload (backend calculates uploaded parts and returns)
- Image format conversion and compression

### Planned Features 🚧

- Image OCR copy
- Document to Markdown conversion
- Text translation/summarization

## 🤝 Contributing

Welcome to submit Issues and Pull Requests to improve this project.

## 📄 License

This project is licensed under the [GNU AGPL v3](LICENSE).

## 🔗 Related Links

- [Vue 3 Documentation](https://vuejs.org/)
- [Nuxt 4 Documentation](https://nuxt.com/)
- [Echo Framework Documentation](https://echo.labstack.com/)
- [Asynq Documentation](https://github.com/hibiken/asynq)
