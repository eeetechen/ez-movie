# ez-movie · 简单影视下载

Search for movies and TV shows, send a download to qBittorrent or Transmission, and organize completed files into your media library. The web app is built into one executable. M-Team supplies releases and TMDB supplies titles, descriptions, and posters.

在浏览器里搜索电影和剧集，一键添加下载，完成后自动整理到媒体库。支持 qBittorrent 和 Transmission。

## Quick start (Docker) · 快速开始（Docker）

```sh
docker run -d --name ez-movie \
  -p 3000:3000 \
  -v ez-movie-data:/data \
  eatonchen12138/ez-movie:latest
```

Or with `docker compose`:

```sh
docker compose up -d
```

Then open `http://<host>:3000`. 多平台镜像支持 `linux/amd64` 和 `linux/arm64`（NAS 树莓派通吃）。

For qBittorrent/Transmission running on the same host, add `--network host` (Linux) or mount the downloader's download directory so the app can see the completed files, e.g. `-v /path/to/downloads:/downloads`（下载器里报告的下载路径需与本容器挂载路径一致，或在设置里填写容器内可见路径）。

## Quick start (binary) · 快速开始（二进制）

1. Run `./ezmovie` on your NAS from a directory the app can write to. Open `http://<NAS-IP>:3000` in a browser on your home network.
2. In the four-step setup wizard, enter the web address and sign-in details of your running qBittorrent or Transmission instance. Select **Test connection** before continuing. The M-Team and TMDB keys are prefilled under **Advanced settings**.
3. Enter the full path of your media library, such as `/volume1/media`. The app needs permission to read the download files at the paths reported by your downloader and to write to the library. For containers, mount those paths so the app can see them.
4. Save, search for a title, open its card, and select **Download**. Follow its progress in **Downloads**.

首次启动后，按向导连接下载工具、测试连接并选择媒体库文件夹。保存后即可开始搜索。二进制运行时设置保存在启动目录下的 `data/config.json`；Docker 运行时保存在 `/data` 卷（可用环境变量 `EZ_MOVIE_DATA_DIR` 改）。

## Library layout · 媒体库

```text
media/
  Movies/
    Fight Club (1999)/
      Fight Club (1999) [2160p].mkv
  TV/
    Example Show (2024)/
      Season 01/
        Example Show S01E01 [1080p].mkv
```

By default the app shares the original file with the library using a hardlink. If sharing fails, such as when the folders are on different drives, it makes a copy. The original stays in your downloader so it can continue sharing. Choose **Make a copy** in Settings to always create a separate file.

## Account prompt · 下载前确认

Downloads that don’t count toward your M-Team total start immediately. If a download would bring the total you’ve downloaded up to or above the total you’ve shared, the app shows both totals and the size of this download and asks before proceeding.

如果本次下载计入用量，且下载总量将达到或超过已分享总量，应用会显示用量并请你确认。还没有分享记录时，计入用量的下载也会先询问。

## Build from source · 从源码构建

Use Node.js and npm for the frontend and the Go version specified in `go.mod`.

```sh
cd frontend
npm ci
npm run build
cd ..
go build -o ezmovie .
```

## Deploy on a NAS with docker compose · NAS 部署（含下载器全家桶）

```yaml
services:
  qbittorrent:
    image: linuxserver/qbittorrent:latest
    environment: [PUID=1000, PGID=10, TZ=Asia/Shanghai, WEBUI_PORT=8080]
    volumes: [./config/qbittorrent:/config, /volume1/ez-movie/downloads:/downloads]
    ports: ["8080:8080", "51881:51881", "51881:51881/udp"]   # avoid port 6881: PT sites blacklist it
  transmission:
    image: linuxserver/transmission:latest
    environment: [PUID=1000, PGID=10, TZ=Asia/Shanghai]
    volumes: [./config/transmission:/config, /volume1/ez-movie/downloads:/downloads]
    ports: ["9091:9091", "51413:51413", "51413:51413/udp"]
  ez-movie:
    image: eatonchen12138/ez-movie:latest
    environment:
      - TZ=Asia/Shanghai
      - HTTP_PROXY=http://<proxy-host>:7897        # needed for M-Team/TMDB access in CN
      - HTTPS_PROXY=http://<proxy-host>:7897
      - NO_PROXY=localhost,127.0.0.1,qbittorrent,transmission
    volumes: [./config/ez-movie:/data, /volume1/ez-movie/downloads:/downloads, /volume1/ez-movie/library:/library]
    ports: ["3000:3000"]
    depends_on: [qbittorrent, transmission]
```

qBittorrent 5.x note: the downloader API speaks both the classic (200 + `Ok.`) and the new (204 / 409) response conventions. Compatible with qBittorrent v4 and v5.
