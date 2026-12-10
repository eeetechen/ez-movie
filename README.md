# ez-movie · 简单影视下载

Search for movies and TV shows, send a download to qBittorrent or Transmission, and organize completed files into your media library. The web app is built into one executable. M-Team supplies releases and TMDB supplies titles, descriptions, and posters.

在浏览器里搜索电影和剧集，一键添加下载，完成后自动整理到媒体库。支持 qBittorrent 和 Transmission。

## Quick start (Docker) · 快速开始（Docker）

Run the bundled stack from the directory containing [docker-compose.yml](docker-compose.yml) with Docker Compose 2.23.1 or later.

```sh
docker compose up -d
```

Open `http://<NAS-IP>:3000`, test the prefilled qBittorrent connection in the setup wizard, and keep `/library` as the media library. The stack runs on `linux/amd64` and `linux/arm64`.

在包含 Compose 文件的目录运行上面的命令，然后打开 NAS 的 3000 端口。向导会预填 qBittorrent 连接和媒体库路径。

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

## Deploy on a NAS with Docker Compose · NAS 部署

### Bundled downloaders · 内置下载器

The [bundled Compose file](docker-compose.yml) starts ez-movie, qBittorrent, and Transmission. It initializes ownership of the app data, downloads, library, and qBittorrent configuration directories. Set `PUID`, `PGID`, and `TZ` in a local `.env` file to match your NAS account and timezone. The defaults are `1000`, `1000`, and `Etc/UTC`.

| Downloader | Address inside Compose | Initial sign-in |
| --- | --- | --- |
| qBittorrent | `http://qbittorrent:8080` | Username `admin`, public default password `ezmovie2026` |
| Transmission | `http://transmission:9091` | Blank username and password |

The initializer seeds the qBittorrent credentials only when its configuration is absent. The bundled downloaders' web ports bind to the NAS loopback interface. To manage them from another machine, use an SSH tunnel to the NAS. Change the public qBittorrent password through its Web UI and enter the new password in ez-movie Settings or set `EZ_MOVIE_DOWNLOADER_PASSWORD`. The bundled qBittorrent listen port is **51881** for TCP and UDP because some trackers reject port 6881.

Transmission starts without RPC authentication. To enable it, set both `TRANSMISSION_USER` and `TRANSMISSION_PASS` in `.env` and recreate the service with `docker compose up -d`. Enter the same credentials in ez-movie or set `EZ_MOVIE_DOWNLOADER_USERNAME` and `EZ_MOVIE_DOWNLOADER_PASSWORD`. LinuxServer reads authentication from its [`USER` and `PASS` variables](https://docs.linuxserver.io/images/docker-transmission/).

Both downloaders and the app share `./downloads` as `/downloads`. The app writes to `./library` at `/library` and stores settings and caches in `./data`. Separate mounts can require a copy when creating a hardlink. For hardlinks, mount one parent directory into ez-movie and point both the downloaded file paths reported by the downloader and the library path into that mount.

### External downloader · 连接已有下载器

Save this as `compose.external.yml`. Set the downloader address and credentials in the wizard, or uncomment the relevant environment settings. Replace `192.168.x.x` with your downloader's address. Match the container download mount to the **absolute paths reported by the downloader**. Before starting, create the three host directories shown under `volumes` and give the selected UID/GID read access to downloads and write access to data and the library.

```yaml
services:
  ez-movie:
    image: eatonchen12138/ez-movie:latest
    user: "${PUID:-1000}:${PGID:-1000}"
    restart: unless-stopped
    ports:
      - "3000:3000"
    environment:
      EZ_MOVIE_DATA_DIR: /data
      EZ_MOVIE_LIBRARY_DIR: /library
      # EZ_MOVIE_DOWNLOADER_TYPE: qbittorrent
      # EZ_MOVIE_DOWNLOADER_HOST: http://192.168.x.x:8080
      # EZ_MOVIE_DOWNLOADER_USERNAME: admin
      # EZ_MOVIE_DOWNLOADER_PASSWORD: your-downloader-password
      # EZ_MOVIE_MTEAM_API_KEY: your-mteam-api-key
      # EZ_MOVIE_TMDB_API_KEY: your-tmdb-api-key
    volumes:
      - ./data:/data
      - /path/to/downloads:/downloads
      - /path/to/library:/library
```

Start it with `docker compose -f compose.external.yml up -d`. For Transmission, use `transmission` as the type and your RPC base URL, for example `http://192.168.x.x:9091`.

### Environment settings · 环境变量

Environment values take precedence over `config.json`. With a variable unset, the app uses the saved value or its default. Leave username and password empty explicitly for a downloader without authentication. Recreate the container after changing environment variables in Compose. Set these in a local `.env` file when using the bundled file.

| Variable | Default or example |
| --- | --- |
| `EZ_MOVIE_DATA_DIR` | `data` for the binary, `/data` for Compose |
| `EZ_MOVIE_PORT` | `3000`. The bundled Compose file also uses it for the port mapping. |
| `EZ_MOVIE_LIBRARY_DIR` | Set in the wizard for the binary, `/library` for Compose |
| `EZ_MOVIE_LINK_METHOD` | `hardlink` or `copy` |
| `EZ_MOVIE_LANGUAGE` | `zh` or `en`. Defaults to the browser language during setup. |
| `EZ_MOVIE_TMDB_API_KEY` | Built-in key, or supply `your-tmdb-api-key` |
| `EZ_MOVIE_MTEAM_API_KEY` | Built-in key, or supply `your-mteam-api-key` |
| `EZ_MOVIE_DOWNLOADER_TYPE` | `qbittorrent` or `transmission` |
| `EZ_MOVIE_DOWNLOADER_HOST` | `http://qbittorrent:8080` or `http://transmission:9091` |
| `EZ_MOVIE_DOWNLOADER_USERNAME` | `admin` for qBittorrent, empty for Transmission |
| `EZ_MOVIE_DOWNLOADER_PASSWORD` | `ezmovie2026` for qBittorrent, empty for Transmission |
| `EZ_MOVIE_DISCOVER_INTERVAL` | `30m`. Use a positive Go duration such as `15m` or `1h30m`. |

Discovery snapshots and TMDB details persist under `<data dir>/cache/`. The first uncached Home visit may wait for the upstream services. Once a snapshot exists, Home serves it immediately while refreshes run in the background. Search and card availability still use current M-Team results.
