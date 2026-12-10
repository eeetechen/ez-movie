# ez-movie frontend

Build the frontend in `frontend/` using Vue 3, Vite, TypeScript, and hand-written CSS. Use native controls and Vue components. UI component libraries and jQuery are prohibited. Use the HTTP shapes and error codes in [api-contract.md](api-contract.md).

## Pages and user flows

| Route | Layout and behavior |
| --- | --- |
| `/` | Search form above a responsive wall of discovery cards. Put the Settings entry at the bottom of the side navigation, accessible on narrow screens. Show Downloads in the navigation. Request 6, 12, or 20 cards as the viewport allows. Keep cards distinct by `cardId` and show a poster, localized title, and year on each card. |
| `/search?q=…` | Preserve the query in the form and URL. Submit it to `POST /api/search` and show one card per title. Show a loading state, an empty state, or a retry action when appropriate. |
| `/card/:tmdbType/:tmdbId` | Show one poster, the title and year, the synopsis, and one Download button. When the API reports that a download is unavailable, disable the button and show the reason. On successful submission, offer the Downloads link in the confirmation toast. |
| `/downloads` | Show current downloads and history with progress, localized status, the chosen raw name, and the archive method when available. Refresh active jobs while the page is open. Use a native progress indicator with an accessible label. |
| `/setup` | When `setupRequired` is true, open the four-step wizard. Keep the entered values when moving between steps. |
| `/settings` | Edit connection details, library directory, file handling, language, API keys, and port. Include Test connection and Save. Show the restart message when `requiresRestart` is true. |

The first wizard step lets users begin immediately. Put the preset service keys under a collapsed Advanced settings disclosure. On the downloader step, default to qBittorrent, collect the base URL and credentials, and run Test connection before continuing. On the library step, collect an absolute directory on the NAS and default to hardlinks. Save in the Done step, then open Home. Keep the wizard visible on validation or save failure.

Task 5 uses bundled Compose defaults. qBittorrent uses `http://qbittorrent:8080`, `admin`, and the public default password `ezmovie2026`. Transmission uses `http://transmission:9091` and empty credentials. On a type change, replace fields individually if empty or equal to the outgoing type's default. Keep custom values. Settings must explicitly clear the password when switching to the empty Transmission default. Wizard host and username come from effective backend settings. The API omits the password, so omit the password from wizard test/save requests when the initial connection and password input are untouched. This lets the backend use a configured password without exposing it. Prefill the public password for the default qBittorrent host and username. Send an explicit password after an edit or when applying a default after a type switch.

Use the API's `confirm_required` response to open a dialog with the three byte quantities from `details.quota`. Select the zero-sharing copy when `projectedRatio` is null. Confirm with the quoted `cardId`. Cancel, Escape, and dialog dismissal return to the detail page. Place focus on Cancel initially and restore focus to the Download button on close. If a confirmation expires, close the dialog and let the user request the download again.

## Components

| Component | Responsibility |
| --- | --- |
| `AppShell` | Main navigation, language selector, and page content. |
| `SearchForm` | Labeled query field and submit action shared by Home and Search results. |
| `MediaCard`, `MediaGrid`, `PosterImage` | Poster fetching via the backend proxy, missing-image state, responsive grid, and navigation to detail. |
| `PageState`, `ToastRegion` | Localized loading, empty, and error states with a retry action when appropriate, plus action feedback. |
| `SetupWizard`, `DownloaderFields`, `LibraryFields`, `ServiceKeyFields` | Wizard steps and shared Settings fields, validation, and connection testing. |
| `MediaDetail`, `DownloadConfirmDialog` | Synopsis, single Download action, and confirmation flow. |
| `DownloadList`, `DownloadRow` | Active jobs and history with progress, names, status, and archive method. |

## Complete English and Simplified Chinese dictionary

Keep this dictionary in one file, `frontend/src/i18n.ts`. Resolve the default language from the browser, choosing Chinese for a `zh` locale and English otherwise. Persist a language selection locally immediately and include it in the next configuration save. Apply the matching language to the document and format numbers, file sizes, percentages, and dates with the locale. Interpolate brace-delimited variables as text. API values such as movie titles, years, paths, raw names, and product names may appear verbatim.

```ts
export const messages = {
  appName: { zh: "ez-movie", en: "ez-movie" },
  navLabel: { zh: "主导航", en: "Main navigation" },
  navHome: { zh: "首页", en: "Home" },
  navDownloads: { zh: "下载", en: "Downloads" },
  navSettings: { zh: "设置", en: "Settings" },
  language: { zh: "语言", en: "Language" },
  languageZh: { zh: "简体中文", en: "简体中文" },
  languageEn: { zh: "English", en: "English" },
  back: { zh: "上一步", en: "Back" },
  next: { zh: "下一步", en: "Next" },
  save: { zh: "保存", en: "Save" },
  saving: { zh: "正在保存…", en: "Saving…" },
  cancel: { zh: "取消", en: "Cancel" },
  close: { zh: "关闭", en: "Close" },
  retry: { zh: "重试", en: "Try again" },
  loading: { zh: "正在加载…", en: "Loading…" },
  showAdvanced: { zh: "高级设置", en: "Advanced settings" },
  searchLabel: { zh: "搜索电影和剧集", en: "Search movies and TV shows" },
  searchPlaceholder: { zh: "输入电影或剧集名称", en: "Enter a movie or TV show title" },
  search: { zh: "搜索", en: "Search" },
  searching: { zh: "正在搜索…", en: "Searching…" },
  searchTitle: { zh: "“{query}”的搜索结果", en: "Results for “{query}”" },
  searchEmpty: { zh: "没有找到匹配的电影或剧集。", en: "No matching movies or TV shows." },
  searchRequired: { zh: "请输入要搜索的名称。", en: "Enter a title to search for." },
  discover: { zh: "发现", en: "Discover" },
  discoverEmpty: { zh: "暂时没有可推荐的电影或剧集。", en: "There are no movies or TV shows to recommend right now." },
  posterAlt: { zh: "《{title}》海报", en: "Poster for {title}" },
  posterMissing: { zh: "暂无海报", en: "Poster unavailable" },
  synopsis: { zh: "简介", en: "Synopsis" },
  synopsisMissing: { zh: "暂无简介。", en: "A synopsis is unavailable." },
  download: { zh: "下载", en: "Download" },
  downloadSubmitting: { zh: "正在添加下载…", en: "Adding download…" },
  downloadUnavailable: { zh: "暂时没有可下载的版本。", en: "A downloadable version is currently unavailable." },
  downloadAdded: { zh: "已添加《{title}》的下载。", en: "Added {title} to your downloads." },
  openDownloads: { zh: "查看下载", en: "View downloads" },
  downloadsEmpty: { zh: "还没有下载记录。", en: "You have no downloads yet." },
  downloadProgress: { zh: "《{title}》的下载进度", en: "Download progress for {title}" },
  downloadStatus: { zh: "状态", en: "Status" },
  chosenName: { zh: "下载文件", en: "Download file" },
  archiveMethod: { zh: "归档方式", en: "Library file method" },
  statusQueued: { zh: "等待下载", en: "Waiting to download" },
  statusDownloading: { zh: "正在下载", en: "Downloading" },
  statusOrganizing: { zh: "正在整理到媒体库", en: "Adding to library" },
  statusCompleted: { zh: "已添加到媒体库", en: "Added to library" },
  statusFailed: { zh: "失败", en: "Failed" },
  hardlink: { zh: "共用文件（硬链接）", en: "Share one file (hardlink)" },
  copy: { zh: "另存副本", en: "Make a copy" },
  hardlinkHelp: { zh: "共用文件可以节省空间。如果无法共用，应用会自动另存副本。", en: "Sharing one file saves space. The app makes a copy if it cannot share the file." },
  copyHelp: { zh: "在媒体库中保存一份独立副本。", en: "Store a separate copy in your library." },
  confirmTitle: { zh: "要继续下载吗？", en: "Continue with this download?" },
  confirmBody: { zh: "下载完成后，你下载的总量将达到或超过已分享的总量。可以先等等，让账号保持良好状态。", en: "This download will bring your total downloaded amount up to or above what you’ve shared. You can wait to keep your account in good standing." },
  confirmNoSharing: { zh: "你的账号还没有分享记录。可以先等等，让账号保持良好状态。", en: "Your account has no recorded sharing yet. You can wait to keep your account in good standing." },
  confirmShared: { zh: "已分享", en: "You’ve shared" },
  confirmDownloaded: { zh: "已下载", en: "You’ve downloaded" },
  confirmSize: { zh: "本次下载", en: "This download adds" },
  confirmDownload: { zh: "继续下载", en: "Continue download" },
  setupProgress: { zh: "第 {step} 步，共 {total} 步", en: "Step {step} of {total}" },
  setupWelcome: { zh: "欢迎使用 ez-movie", en: "Welcome to ez-movie" },
  setupWelcomeBody: { zh: "连接下载工具并选择媒体库文件夹，即可开始搜索和下载。", en: "Connect your downloader and choose a library folder to start finding and downloading media." },
  setupStart: { zh: "开始设置", en: "Start setup" },
  setupDownloader: { zh: "连接下载工具", en: "Connect your downloader" },
  setupDownloaderBody: { zh: "输入 NAS 上下载工具的网页地址和登录信息。", en: "Enter the web address and sign-in details for the downloader on your NAS." },
  setupLibrary: { zh: "选择媒体库文件夹", en: "Choose your library folder" },
  setupLibraryBody: { zh: "下载完成后，应用会将电影和剧集归档到这个文件夹。", en: "The app organizes completed downloads into this folder." },
  setupDone: { zh: "设置完成", en: "Ready to go" },
  setupDoneBody: { zh: "保存设置后，就可以开始搜索电影和剧集。", en: "Save your settings to start finding movies and TV shows." },
  setupFinish: { zh: "保存并开始使用", en: "Save and go to Home" },
  setupSuccess: { zh: "设置已保存。", en: "Setup saved." },
  downloaderType: { zh: "下载工具", en: "Downloader" },
  downloaderHost: { zh: "网页地址", en: "Web address" },
  downloaderHostHelp: { zh: "输入完整地址，例如 http://nas.local:8080。", en: "Enter the full address, such as http://nas.local:8080." },
  downloaderUsername: { zh: "用户名", en: "Username" },
  downloaderPassword: { zh: "密码", en: "Password" },
  clearPassword: { zh: "清除已保存的密码", en: "Clear the saved password" },
  testConnection: { zh: "测试连接", en: "Test connection" },
  testingConnection: { zh: "正在测试连接…", en: "Testing connection…" },
  connectionSuccess: { zh: "连接成功。", en: "Connection successful." },
  connectionRequired: { zh: "请先成功测试连接。", en: "Run a successful connection test first." },
  libraryDir: { zh: "媒体库文件夹", en: "Library folder" },
  libraryDirHelp: { zh: "输入 NAS 上的完整路径，例如 /volume1/media。", en: "Enter the full path on your NAS, such as /volume1/media." },
  fileHandling: { zh: "文件保存方式", en: "How library files are stored" },
  port: { zh: "网页端口", en: "Web port" },
  mteamApiKey: { zh: "M-Team 访问密钥", en: "M-Team access key" },
  tmdbApiKey: { zh: "TMDB 访问密钥", en: "TMDB access key" },
  savedCredentialHelp: { zh: "留空以保留当前值。", en: "Leave blank to keep the current value." },
  settingsSaved: { zh: "设置已保存。", en: "Settings saved." },
  restartRequired: { zh: "请重启 ez-movie以启用新端口。", en: "Restart ez-movie to use the new port." },
  validationHost: { zh: "请输入有效的 HTTP 或 HTTPS 网页地址。", en: "Enter a valid HTTP or HTTPS web address." },
  validationLibrary: { zh: "请输入 NAS 上以 / 开头的完整路径。", en: "Enter a full NAS path beginning with /." },
  validationPort: { zh: "请输入 1 到 65535 之间的整数。", en: "Enter a whole number from 1 to 65535." },
  errorGeneric: { zh: "发生错误，请重试。", en: "Something went wrong. Try again." },
  errorNetwork: { zh: "无法连接到 ez-movie，请重试。", en: "Couldn’t reach ez-movie. Try again." },
  errorInvalidRequest: { zh: "请检查输入后重试。", en: "Check your entries and try again." },
  errorNotFound: { zh: "找不到此内容。", en: "This item couldn’t be found." },
  errorMethodNotAllowed: { zh: "当前无法执行此操作。", en: "This action is unavailable." },
  errorSetupRequired: { zh: "请先完成设置。", en: "Complete setup to continue." },
  errorConfirmationExpired: { zh: "确认已过期，请重新点击下载。", en: "That confirmation expired. Select Download again." },
  errorUpstreamUnavailable: { zh: "暂时无法获取电影或剧集信息，请稍后重试。", en: "Media information is temporarily unavailable. Try again later." },
  errorDownloaderUnavailable: { zh: "无法连接下载工具，请检查网页地址和登录信息。", en: "Couldn’t reach the downloader. Check its web address and sign-in details." },
  errorInternal: { zh: "应用遇到错误，请稍后重试。", en: "The app encountered an error. Try again later." },
  errorDownloadFailed: { zh: "下载失败，请检查下载工具。", en: "The download failed. Check your downloader." },
  errorOrganizeFailed: { zh: "无法将文件添加到媒体库，请检查文件夹路径和权限。", en: "The app couldn’t add the file to your library. Check the folder path and permissions." },
  errorSave: { zh: "无法保存设置，请重试。", en: "Couldn’t save your settings. Try again." }
} as const
```

Map each API code to the corresponding dictionary key. Use `downloadUnavailable` for `no_candidates` and open the confirmation dialog for `confirm_required`. For failed actions, keep entered form values and use the specific message when the API provides a recognized code.

## Acceptance

- From `frontend/`, `npm run build` type-checks and writes `../dist/index.html` and its assets. Configure Vite to use `../dist` as the output directory and clear only that build output before writing.
- Build the Go binary from the repo root, then verify it serves the built index and its assets from the embedded filesystem. Verify that navigating directly to an app route loads the matching page after SPA routing is integrated.
- On a fresh launch, follow all four setup steps. Verify test-connection success and failure, config persistence, and the disappearance of the wizard after a successful save.
- Exercise Home at narrow and wide widths, test search and direct detail visits, and check the empty, error, and missing-poster states. Each card has a single poster and title and year when available.
- Exercise Download with immediate acceptance, cancellation on confirmation, and confirmed submission. Verify progress, failure messages, and the displayed archive method in Downloads.
- Switch between English and Simplified Chinese, reload, and verify the chosen language and every visible label, toast, and dialog.
