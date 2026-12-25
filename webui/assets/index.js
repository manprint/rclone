// ═══════════════════════════════════════════════════════════════
// SECTION 1: TYPE DEFINITIONS & CONSTANTS
// ═══════════════════════════════════════════════════════════════

/**
 * @typedef {object} PathItem
 * @property {"Dir"|"SymlinkDir"|"File"|"SymlinkFile"} path_type
 * @property {string} name
 * @property {number} mtime
 * @property {number} size
 * @property {number=} resume_position
 */

/**
 * @typedef {object} ServerData
 * @property {string} href
 * @property {string} uri_prefix
 * @property {"Index"|"Edit"|"View"} kind
 * @property {PathItem[]} paths
 * @property {boolean} allow_upload
 * @property {boolean} allow_delete
 * @property {boolean} allow_search
 * @property {boolean} allow_archive
 * @property {boolean} auth
 * @property {string}  user
 * @property {boolean} dir_exists
 * @property {string}  editable
 * @property {boolean} playback_resume_enabled
 * @property {boolean} publink_enabled
 * @property {boolean} publink_is_viewer
 * @property {boolean} enable_data_stats
 * @property {boolean} show_concurrent_uploads_settings
 */

const MAX_UPLOADINGS_KEY    = "dufsMaxUploadings";
const MAX_SUBPATHS_COUNT    = 1000;
const MAX_MULTI_ZIP_SELECTION = 200;
const MAX_MULTI_ZIP_PAYLOAD   = 8192;
const PLAYLIST_KEY            = "sdufs_playlist";
const RESUME_NEWS_KEY         = "sdufs_resume";
const FIRST_ROWS              = 200;
const MORE_ROWS               = 1000;

const CHECK_ICON_SUCCESS = `<svg width="16" height="16" viewBox="0 0 16 16"><path d="M13.854 3.646a.5.5 0 0 1 0 .708l-7 7a.5.5 0 0 1-.708 0l-3.5-3.5a.5.5 0 1 1 .708-.708L6.5 10.293l6.646-6.647a.5.5 0 0 1 .708 0z"/></svg>`;

const IFRAME_FORMATS = [".pdf", ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".svg"];

const VIDEO_FORMATS = [".mp4", ".mov", ".avi", ".wmv", ".flv", ".webm", ".mkv"];
const AUDIO_FORMATS = [".mp3", ".ogg", ".wav", ".m4a"];

const ICONS = {
  dir:         `<svg height="16" viewBox="0 0 14 16" width="14"><path fill-rule="evenodd" d="M13 4H7V3c0-.66-.31-1-1-1H1c-.55 0-1 .45-1 1v10c0 .55.45 1 1 1h12c.55 0 1-.45 1-1V5c0-.55-.45-1-1-1zM6 4H1V3h5v1z"></path></svg>`,
  symlinkFile: `<svg height="16" viewBox="0 0 12 16" width="12"><path fill-rule="evenodd" d="M8.5 1H1c-.55 0-1 .45-1 1v12c0 .55.45 1 1 1h10c.55 0 1-.45 1-1V4.5L8.5 1zM11 14H1V2h7l3 3v9zM6 4.5l4 3-4 3v-2c-.98-.02-1.84.22-2.55.7-.71.48-1.19 1.25-1.45 2.3.02-1.64.39-2.88 1.13-3.73.73-.84 1.69-1.27 2.88-1.27v-2H6z"></path></svg>`,
  symlinkDir:  `<svg height="16" viewBox="0 0 14 16" width="14"><path fill-rule="evenodd" d="M13 4H7V3c0-.66-.31-1-1-1H1c-.55 0-1 .45-1 1v10c0 .55.45 1 1 1h12c.55 0 1-.45 1-1V5c0-.55-.45-1-1-1zM1 3h5v1H1V3zm6 9v-2c-.98-.02-1.84.22-2.55.7-.71.48-1.19 1.25-1.45 2.3.02-1.64.39-2.88 1.13-3.73C4.86 8.43 5.82 8 7.01 8V6l4 3-4 3H7z"></path></svg>`,
  file:        `<svg height="16" viewBox="0 0 12 16" width="12"><path fill-rule="evenodd" d="M6 5H2V4h4v1zM2 8h7V7H2v1zm0 2h7V9H2v1zm0 2h7v-1H2v1zm10-7.5V14c0 .55-.45 1-1 1H1c-.55 0-1-.45-1-1V2c0-.55.45-1 1-1h7.5L12 4.5zM11 5L8 2H1v12h10V5z"></path></svg>`,
  download:    `<svg width="16" height="16" viewBox="0 0 16 16"><path d="M.5 9.9a.5.5 0 0 1 .5.5v2.5a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1v-2.5a.5.5 0 0 1 1 0v2.5a2 2 0 0 1-2 2H2a2 2 0 0 1-2-2v-2.5a.5.5 0 0 1 .5-.5z"/><path d="M7.646 11.854a.5.5 0 0 0 .708 0l3-3a.5.5 0 0 0-.708-.708L8.5 10.293V1.5a.5.5 0 0 0-1 0v8.793L5.354 8.146a.5.5 0 1 0-.708.708l3 3z"/></svg>`,
  move:        `<svg width="16" height="16" viewBox="0 0 16 16"><path fill-rule="evenodd" d="M1.5 1.5A.5.5 0 0 0 1 2v4.8a2.5 2.5 0 0 0 2.5 2.5h9.793l-3.347 3.346a.5.5 0 0 0 .708.708l4.2-4.2a.5.5 0 0 0 0-.708l-4-4a.5.5 0 0 0-.708.708L13.293 8.3H3.5A1.5 1.5 0 0 1 2 6.8V2a.5.5 0 0 0-.5-.5z"/></svg>`,
  edit:        `<svg width="16" height="16" viewBox="0 0 16 16"><path d="M12.146.146a.5.5 0 0 1 .708 0l3 3a.5.5 0 0 1 0 .708l-10 10a.5.5 0 0 1-.168.11l-5 2a.5.5 0 0 1-.65-.65l2-5a.5.5 0 0 1 .11-.168l10-10zM11.207 2.5 13.5 4.793 14.793 3.5 12.5 1.207 11.207 2.5zm1.586 3L10.5 3.207 4 9.707V10h.5a.5.5 0 0 1 .5.5v.5h.5a.5.5 0 0 1 .5.5v.5h.293l6.5-6.5zm-9.761 5.175-.106.106-1.528 3.821 3.821-1.528.106-.106A.5.5 0 0 1 5 12.5V12h-.5a.5.5 0 0 1-.5-.5V11h-.5a.5.5 0 0 1-.468-.325z"/></svg>`,
  delete:      `<svg width="16" height="16" viewBox="0 0 16 16"><path d="M6.854 7.146a.5.5 0 1 0-.708.708L7.293 9l-1.147 1.146a.5.5 0 0 0 .708.708L8 9.707l1.146 1.147a.5.5 0 0 0 .708-.708L8.707 9l1.147-1.146a.5.5 0 0 0-.708-.708L8 8.293 6.854 7.146z"/><path d="M14 14V4.5L9.5 0H4a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h8a2 2 0 0 0 2-2zM9.5 3A1.5 1.5 0 0 0 11 4.5h2V14a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V2a1 1 0 0 1 1-1h5.5v2z"/></svg>`,
  view:        `<svg width="16" height="16" viewBox="0 0 16 16"><path d="M4 0a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h8a2 2 0 0 0 2-2V2a2 2 0 0 0-2-2zm0 1h8a1 1 0 0 1 1 1v12a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V2a1 1 0 0 1 1-1"/></svg>`,
  play:        `<svg width="16" height="16" viewBox="0 0 16 16"><path d="M8 15A7 7 0 1 1 8 1a7 7 0 0 1 0 14zm0 1A8 8 0 1 0 8 0a8 8 0 0 0 0 16z"/><path d="M6.271 5.055a.5.5 0 0 1 .52.038l3.5 2.5a.5.5 0 0 1 0 .814l-3.5 2.5A.5.5 0 0 1 6 10.5v-5a.5.5 0 0 1 .271-.445z"/></svg>`,
  link:           `<svg width="16" height="16" viewBox="0 0 16 16"><path d="M4.715 6.542 3.343 7.914a3 3 0 1 0 4.243 4.243l1.828-1.829A3 3 0 0 0 8.586 5.5L8 6.086a1.002 1.002 0 0 0-.154.199 2 2 0 0 1 .861 3.337L6.88 11.45a2 2 0 1 1-2.83-2.83l.793-.792a4.018 4.018 0 0 1-.128-1.287z"/><path d="M6.586 4.672A3 3 0 0 0 7.414 9.5l.775-.776a2 2 0 0 1-.896-3.346L9.12 3.55a2 2 0 1 1 2.83 2.83l-.793.792c.112.42.155.855.128 1.287l1.372-1.372a3 3 0 1 0-4.243-4.243L6.586 4.672z"/></svg>`,
  prevTrack: `<svg width="16" height="16" viewBox="0 0 16 16"><path d="M3.5 1a.5.5 0 0 1 .5.5V6l7.5-4.5a.5.5 0 0 1 .5-.5.5.5 0 0 1 .5.5v12a.5.5 0 0 1-.5.5.5.5 0 0 1-.5-.5L4 9.5v4.5a.5.5 0 0 1-1 0v-13a.5.5 0 0 1 .5-.5z"/></svg>`,
  nextTrack: `<svg width="16" height="16" viewBox="0 0 16 16"><path d="M12.5 1a.5.5 0 0 0-.5.5V6L4.5 1.5A.5.5 0 0 0 4 1a.5.5 0 0 0-.5.5v12a.5.5 0 0 0 .5.5.5.5 0 0 0 .5-.5L12 9.5v4.5a.5.5 0 0 0 1 0v-13a.5.5 0 0 0-.5-.5z"/></svg>`,
  listIcon: `<svg width="16" height="16" viewBox="0 0 16 16"><path fill-rule="evenodd" d="M2.5 12a.5.5 0 0 1 .5-.5h10a.5.5 0 0 1 0 1H3a.5.5 0 0 1-.5-.5zm0-4a.5.5 0 0 1 .5-.5h10a.5.5 0 0 1 0 1H3a.5.5 0 0 1-.5-.5zm0-4a.5.5 0 0 1 .5-.5h10a.5.5 0 0 1 0 1H3a.5.5 0 0 1-.5-.5z"/></svg>`,
  enterFullscreen: `<svg width="16" height="16" viewBox="0 0 16 16"><path d="M1.5 1h4a.5.5 0 0 1 0 1H2v3.5a.5.5 0 0 1-1 0v-4a.5.5 0 0 1 .5-.5zm9 0h4a.5.5 0 0 1 .5.5v4a.5.5 0 0 1-1 0V2h-3.5a.5.5 0 0 1 0-1zM1 10.5a.5.5 0 0 1 1 0V14h3.5a.5.5 0 0 1 0 1h-4a.5.5 0 0 1-.5-.5v-4zm13 0a.5.5 0 0 1 1 0v4a.5.5 0 0 1-.5.5h-4a.5.5 0 0 1 0-1H14v-3.5z"/></svg>`,
  exitFullscreen: `<svg width="16" height="16" viewBox="0 0 16 16"><path d="M5.5 1a.5.5 0 0 1 .5.5v4a.5.5 0 0 1-.5.5h-4a.5.5 0 0 1 0-1H5V1.5a.5.5 0 0 1 .5-.5zm5 0a.5.5 0 0 1 .5.5V5h3.5a.5.5 0 0 1 0 1h-4a.5.5 0 0 1-.5-.5v-4a.5.5 0 0 1 .5-.5zM1 10.5a.5.5 0 0 1 .5-.5h4a.5.5 0 0 1 .5.5v4a.5.5 0 0 1-1 0V11H1.5a.5.5 0 0 1-.5-.5zm9.5-.5h4a.5.5 0 0 1 0 1H11v3.5a.5.5 0 0 1-1 0v-4a.5.5 0 0 1 .5-.5z"/></svg>`,
  seekBack: `<svg width="16" height="16" viewBox="0 0 16 16"><path d="M2 2.5a.5.5 0 0 0-.5.5v10a.5.5 0 0 0 1 0V3a.5.5 0 0 0-.5-.5z"/><path d="M8 2.5 3.5 8 8 13.5V2.5z"/><path d="M13.5 2.5 9 8l4.5 5.5V2.5z"/></svg>`,
  seekForward: `<svg width="16" height="16" viewBox="0 0 16 16"><path d="M14 2.5a.5.5 0 0 1 .5.5v10a.5.5 0 0 1-1 0V3a.5.5 0 0 1 .5-.5z"/><path d="M8 2.5 12.5 8 8 13.5V2.5z"/><path d="M2.5 2.5 7 8l-4.5 5.5V2.5z"/></svg>`,
};

// ═══════════════════════════════════════════════════════════════
// SECTION 2: APPLICATION STATE
// ═══════════════════════════════════════════════════════════════

/**
 * Centralised application state — all mutable runtime state lives here.
 * @type {{ data: ServerData|null, params: object, selection: Set<number>, maxUploads: number }}
 */
const AppState = {
  /** @type {ServerData|null} */
  data: null,
  /** @type {object} URL search params as plain object */
  params: Object.fromEntries(new URLSearchParams(window.location.search).entries()),
  /** @type {Set<number>} indices into data.paths for selected rows */
  selection: new Set(),
  /** max concurrent uploads (persisted in sessionStorage) */
  maxUploads: 1,
  /** @type {Map<number, Uploader>} uploaders waiting for retry */
  failUploaders: new Map(),
  /** line ending of the file open in the editor */
  editorEol: "\n",
};

// ═══════════════════════════════════════════════════════════════
// SECTION 3: DOM ELEMENT CACHE
// ═══════════════════════════════════════════════════════════════

/**
 * Cached DOM element references — populated once in initDOMCache().
 * JS uses only these references; class selectors are for CSS only.
 */
const UI = {};

function initDOMCache() {
  UI.breadcrumb       = document.getElementById("breadcrumb");

  UI.btnDownload      = document.getElementById("btn-download");
  UI.btnMoveFile      = document.getElementById("btn-move-file");
  UI.btnDeleteFile    = document.getElementById("btn-delete-file");
  UI.btnUploadFile    = document.getElementById("btn-upload-file");
  UI.btnUploadFolder  = document.getElementById("btn-upload-folder");
  UI.inputUploadFile  = document.getElementById("input-upload-file");
  UI.inputUploadFolder = document.getElementById("input-upload-folder");
  UI.btnNewFolder     = document.getElementById("btn-new-folder");
  UI.btnNewFile       = document.getElementById("btn-new-file");
  UI.btnSaveFile      = document.getElementById("btn-save-file");

  UI.searchForm       = document.getElementById("search-form");
  UI.searchInput      = document.getElementById("search-input");

  UI.uploadLimit      = document.getElementById("upload-limit");
  UI.uploadLimitInput = document.getElementById("upload-limit-input");
  UI.uploadLimitApply = document.getElementById("upload-limit-apply");
  UI.uploadLimitBadge = document.getElementById("upload-limit-badge");

  UI.btnLogin         = document.getElementById("btn-login");
  UI.btnLogout        = document.getElementById("btn-logout");
  UI.userName         = document.getElementById("user-name");

  UI.selectionToolbar = document.getElementById("selection-toolbar");
  UI.selectionCount   = document.getElementById("selection-count");
  UI.selBtnDownload   = document.getElementById("sel-btn-download");
  UI.selBtnMove       = document.getElementById("sel-btn-move");
  UI.selBtnDelete     = document.getElementById("sel-btn-delete");
  UI.selBtnPlaylist   = document.getElementById("sel-btn-playlist");
  UI.selBtnResumeReset = document.getElementById("sel-btn-resume-reset");
  UI.selBtnClear      = document.getElementById("sel-btn-clear");

  UI.diskStats        = document.getElementById("disk-stats");
  UI.diskStatsValue   = document.getElementById("disk-stats-value");

  UI.indexPage        = document.getElementById("index-page");
  UI.emptyFolder      = document.getElementById("empty-folder");
  UI.uploadersTable   = document.getElementById("uploaders-table");
  UI.uploadersTbody   = document.getElementById("uploaders-body");
  UI.pathsTable       = document.getElementById("paths-table");
  UI.pathsThead       = document.getElementById("paths-thead");
  UI.pathsTbody       = document.getElementById("paths-tbody");

  UI.editorPage       = document.getElementById("editor-page");
  UI.notEditable      = document.getElementById("not-editable");
  UI.editor           = document.getElementById("editor");

  UI.publinkBackdrop  = document.getElementById("publink-backdrop");
  UI.publinkSheet     = document.getElementById("publink-sheet");
  UI.publinkSheetUrl  = document.getElementById("publink-sheet-url");
  UI.publinkSheetCopy = document.getElementById("publink-sheet-copy");
  UI.publinkSheetCurl = document.getElementById("publink-sheet-curl");
  UI.publinkSheetWget = document.getElementById("publink-sheet-wget");
  UI.publinkSheetPlay = document.getElementById("publink-sheet-play");
}

// ═══════════════════════════════════════════════════════════════
// SECTION 4: ENTRY POINT
// ═══════════════════════════════════════════════════════════════

window.addEventListener("DOMContentLoaded", async () => {
  const $tpl = document.getElementById("index-data");
  if (!$tpl) { alert("No data"); return; }

  AppState.data = JSON.parse(decodeBase64($tpl.innerHTML));

  initDOMCache();
  applyFeatureFlags();

  if (AppState.data.enable_data_stats) {
    // Defer di 200ms per non competere con il primo paint della tabella
    setTimeout(loadDiskStatsAsync, 200);
  }

  addBreadcrumb(AppState.data.href, AppState.data.uri_prefix);

  const { kind } = AppState.data;
  if (kind === "Index") {
    document.title = `Index of ${AppState.data.href} - Dufs`;
    show(UI.indexPage);
    await setupIndexPage();
  } else if (kind === "Edit") {
    document.title = `Edit ${AppState.data.href} - Dufs`;
    show(UI.editorPage);
    await setupEditorPage();
  } else if (kind === "View") {
    document.title = `View ${AppState.data.href} - Dufs`;
    show(UI.editorPage);
    document.body.classList.add("view-mode");
    await setupEditorPage();
  }
});

// ═══════════════════════════════════════════════════════════════
// SECTION 5: FEATURE FLAGS
// ═══════════════════════════════════════════════════════════════

/**
 * Apply server-side feature flags to the DOM in one place.
 * Uses body classes for CSS-driven suppression and show() for JS-driven visibility.
 */
function applyFeatureFlags() {
  const d = AppState.data;

  // CSS body classes — entire feature areas suppressed via CSS rules
  if (!d.publink_enabled)   document.body.classList.add("no-publinks");
}

// ═══════════════════════════════════════════════════════════════
// SECTION 6: PAGE SETUP — INDEX MODE
// ═══════════════════════════════════════════════════════════════

async function setupIndexPage() {
  const d = AppState.data;

  if (d.allow_archive) {
    UI.btnDownload.href = baseUrl() + "?zip";
    UI.btnDownload.title = "Download folder as .zip";
    UI.btnDownload.classList.add("dlwt");
    show(UI.btnDownload);
  }

  if (d.allow_upload) {
    if (d.show_concurrent_uploads_settings) {
      setupUploadLimitControl();
    }
    setupDropzone();
    setupUploadFile();
    setupNewFolder();
    setupNewFile();
  }

  if (d.auth) {
    await setupAuth();
  }

  if (d.allow_search) {
    setupSearch();
  }

  renderPathsTableHead();
  renderPathsTableBody();

  if (d.user) {
    setupDownloadWithToken();
  }

  setupMultiSelection();
  setupPublinkSheet();
  setupResumePositionSync();
}

// ═══════════════════════════════════════════════════════════════
// SECTION 7: PAGE SETUP — EDITOR / VIEW MODE
// ═══════════════════════════════════════════════════════════════

async function setupEditorPage() {
  const d = AppState.data;
  const url = baseUrl();

  // Download button in editor mode only (not in resilient player view)
  if (d.kind !== "View") {
    show(UI.btnDownload);
    UI.btnDownload.href = url;
    UI.btnDownload.removeAttribute("download");
  }

  if (d.auth) {
    await setupAuth();
  }

  if (d.kind === "Edit") {
    if (d.allow_delete && d.allow_upload) {
      show(UI.btnMoveFile);
      UI.btnMoveFile.addEventListener("click", async () => {
        const query = location.href.slice(url.length);
        const newFileUrl = await doMovePath(url);
        if (newFileUrl) location.href = newFileUrl + query;
      });
    }

    if (d.allow_delete) {
      show(UI.btnDeleteFile);
      UI.btnDeleteFile.addEventListener("click", async () => {
        const name = baseName(url);
        await doDeletePath(name, url, () => {
          location.href = url.split("/").slice(0, -1).join("/") + "/";
        });
      });
    }
  }

  if (!d.editable) {
    const ext  = extName(baseName(url));
    const fileName = baseName(url);

    if (AppState.params.playlist !== undefined || VIDEO_FORMATS.includes(ext) ||
        IFRAME_FORMATS.includes(ext)) {
      document.body.classList.add("fill-page");
    }

    if (AppState.params.playlist !== undefined) {
      setupPlaylistPlayer(url);
      return;
    }

    if (VIDEO_FORMATS.includes(ext)) {
      UI.notEditable.insertAdjacentHTML("afterend", `
        <div class="video-wrapper">
          <div class="video-toolbar">
            <div class="boost-group">
              <span class="video-toolbar-label">Boost</span>
              <div class="boost-btns">
                <button class="boost-btn active" data-gain="1.0">Off</button>
                <button class="boost-btn" data-gain="1.4">+40%</button>
                <button class="boost-btn" data-gain="1.8">+80%</button>
                <button class="boost-btn" data-gain="2.2">+120%</button>
                <button class="boost-btn" data-gain="2.6">+160%</button>
                <button class="boost-btn" data-gain="3.0">+200%</button>
              </div>
              <button id="resilient-fullscreen" class="fullscreen-btn" type="button"
                title="Enter fitted fullscreen" aria-label="Enter fitted fullscreen"
                aria-controls="resilientVideo" aria-pressed="false">${ICONS.enterFullscreen}</button>
            </div>
          </div>
          <div class="video-toolbar video-toolbar-seek">
            <div class="seek-group">
              <span class="video-toolbar-label">Seek</span>
              <div class="seek-btns">
                <button id="resilient-seek-back" class="seek-btn" type="button"
                  title="Back 30 seconds" aria-label="Back 30 seconds">${ICONS.seekBack}<span>30s</span></button>
                <button id="resilient-seek-forward" class="seek-btn" type="button"
                  title="Forward 30 seconds" aria-label="Forward 30 seconds">${ICONS.seekForward}<span>30s</span></button>
              </div>
            </div>
          </div>
          <div class="video-container">
            <video id="resilientVideo" src="${encodedStr(url)}" controls preload="auto">
              Your browser doesn't support HTML5 video.
            </video>
          </div>
        </div>`);
      setupResilientVideoPlayer();
      return;
    }

    if (AUDIO_FORMATS.includes(ext)) {
      UI.notEditable.insertAdjacentHTML("afterend", `
        <div class="audio-container">
          <h3>${encodedStr(fileName)}</h3>
          <audio id="resilientAudio" src="${encodedStr(url)}" controls preload="metadata">
            Your browser doesn't support HTML5 audio.
          </audio>
        </div>`);
      setupResilientAudioPlayer();
      return;
    }

    if (IFRAME_FORMATS.includes(ext)) {
      UI.notEditable.insertAdjacentHTML("afterend",
        `<iframe class="media-iframe" src="${encodedStr(url)}"></iframe>`);
      return;
    }

    show(UI.notEditable);
    UI.notEditable.textContent = "Cannot edit because file is too large or binary.";
    return;
  }

  show(UI.editor);
  try {
    const res = await fetch(baseUrl());
    await assertResOK(res);
    const encoding = getEncoding(res.headers.get("content-type"));
    const text = new TextDecoder(encoding, { ignoreBOM: true }).decode(await res.arrayBuffer());
    AppState.editorEol = lineEnding(text);
    UI.editor.value = text;
  } catch (err) {
    alert(`Failed to get file, ${err.message}`);
    return;
  }
  // Only now: saving a file which could not be read would empty it
  if (d.kind === "Edit") {
    show(UI.btnSaveFile);
    UI.btnSaveFile.addEventListener("click", saveChange);
  }
}

/**
 * The line ending of a text, for the editor to write it back: a textarea
 * turns every one into "\n". A text which mixes them is left with that.
 * @param {string} text
 * @returns {string}
 */
function lineEnding(text) {
  const windows = text.split("\r\n").length;
  return windows > 1 && windows === text.split("\n").length ? "\r\n" : "\n";
}

// ═══════════════════════════════════════════════════════════════
// SECTION 8: TABLE RENDERING
// ═══════════════════════════════════════════════════════════════

function renderPathsTableHead() {
  const headerItems = [
    { name: "name",  props: `colspan="2"`, text: "Name" },
    { name: "mtime", props: ``,            text: "Last Modified" },
    { name: "size",  props: ``,            text: "Size" },
  ];

  const PARAMS = AppState.params;

  const cols = headerItems.map(item => {
    let svg = `<svg width="11" height="11" viewBox="0 0 16 16"><path fill-rule="evenodd" d="M11.5 15a.5.5 0 0 0 .5-.5V2.707l3.146 3.147a.5.5 0 0 0 .708-.708l-4-4a.5.5 0 0 0-.708 0l-4 4a.5.5 0 1 0 .708.708L11 2.707V14.5a.5.5 0 0 0 .5.5zm-7-14a.5.5 0 0 1 .5.5v11.793l3.146-3.147a.5.5 0 0 1 .708.708l-4 4a.5.5 0 0 1-.708 0l-4-4a.5.5 0 0 1 .708-.708L4 13.293V1.5a.5.5 0 0 1 .5-.5z"/></svg>`;
    let order = "desc";
    if (PARAMS.sort === item.name) {
      if (PARAMS.order === "desc") {
        order = "asc";
        svg = `<svg width="11" height="11" viewBox="0 0 16 16"><path fill-rule="evenodd" d="M8 1a.5.5 0 0 1 .5.5v11.793l3.146-3.147a.5.5 0 0 1 .708.708l-4 4a.5.5 0 0 1-.708 0l-4-4a.5.5 0 0 1 .708-.708L7.5 13.293V1.5A.5.5 0 0 1 8 1z"/></svg>`;
      } else {
        svg = `<svg width="11" height="11" viewBox="0 0 16 16"><path fill-rule="evenodd" d="M8 15a.5.5 0 0 0 .5-.5V2.707l3.146 3.147a.5.5 0 0 0 .708-.708l-4-4a.5.5 0 0 0-.708 0l-4 4a.5.5 0 1 0 .708.708L7.5 2.707V14.5a.5.5 0 0 0 .5.5z"/></svg>`;
      }
    }
    const qs = new URLSearchParams({ ...PARAMS, order, sort: item.name }).toString();
    return `<th class="col-${item.name}" ${item.props}><a href="?${qs}">${item.text}<span>${svg}</span></a></th>`;
  }).join("\n");

  const publinks = AppState.data.publink_enabled
    ? `<th class="col-publink">Public Link</th><th class="col-publink-curl"></th><th class="col-publink-wget"></th>`
    : "";
  const resumeCol = AppState.data.playback_resume_enabled
    ? `<th class="col-resume">Resume</th>`
    : "";

  UI.pathsThead.insertAdjacentHTML("beforeend", `
    <tr>
      <th class="col-checkbox"><input type="checkbox" id="select-all-checkbox" title="Select all"></th>
      ${cols}
      ${resumeCol}
      <th class="col-actions">Actions</th>
      ${publinks}
    </tr>`);
}

function renderPathsTableBody() {
  if (AppState.data.paths && AppState.data.paths.length > 0) {
    show(UI.pathsTable);
    // The rows on screen first: a folder with 10,000 files takes seconds to lay
    // out. Not when going back or reloading, where the browser needs the whole
    // height of the page to scroll to where it was.
    renderRowsFrom(0, isFreshVisit() ? FIRST_ROWS : AppState.data.paths.length);
  } else {
    const note = AppState.params.q
      ? "No results"
      : AppState.data.dir_exists
        ? "Empty folder"
        : "Folder will be created when a file is uploaded";
    UI.emptyFolder.textContent = note;
    show(UI.emptyFolder);
  }
}

/** Whether the page was opened by a link or an address, not by back or reload. */
function isFreshVisit() {
  return !window.location.hash && navigationType() === "navigate";
}

/** @returns {string} "navigate", "reload" or "back_forward" */
function navigationType() {
  return window.performance?.getEntriesByType?.("navigation")[0]?.type ?? "navigate";
}

/**
 * Adds `count` rows starting at `start`, and the others after the browser had
 * the time to show these. A row not there yet is only missing on screen: what
 * is selected, renamed or removed is in `AppState`, and rows are built from it.
 * @param {number} start
 * @param {number} count
 */
function renderRowsFrom(start, count) {
  const { paths } = AppState.data;
  const end = Math.min(start + count, paths.length);
  let html = "";
  for (let i = start; i < end; i++) {
    if (paths[i]) html += buildPathHTML(paths[i], i);
  }
  UI.pathsTbody.insertAdjacentHTML("beforeend", html);
  if (end === paths.length) return;
  const next = () => renderRowsFrom(end, MORE_ROWS);
  // No frames are drawn in a tab in the background.
  if (document.hidden) setTimeout(next);
  else requestAnimationFrame(() => setTimeout(next));
}

/**
 * Builds the HTML string for a single file/directory row (senza toccare il DOM).
 * Usato da renderPathsTableBody per il batch-insert.
 * @param {PathItem} file
 * @param {number}   index
 * @returns {string}
 */
function buildPathHTML(file, index) {
  const d = AppState.data;
  const encodedName = encodedStr(file.name);
  let url = newUrl(file.name);
  const isDir = file.path_type.endsWith("Dir");

  if (isDir) url += "/";

  // ── Action buttons ──────────────────────────────────────────
  let actionDownload = "";
  let actionMove     = "";
  let actionDelete   = "";
  let actionEdit     = "";
  let actionView     = "";
  let actionPlay     = "";

  if (isDir) {
    if (d.allow_archive) {
      actionDownload = `<a class="action-btn dlwt" href="${url}?zip" title="Download folder as .zip" download>${ICONS.download}</a>`;
    }
  } else {
    actionDownload = `<a class="action-btn dlwt" href="${url}" title="Download file" download>${ICONS.download}</a>`;
  }

  if (d.allow_delete) {
    if (d.allow_upload) {
      actionMove = `<div onclick="movePath(${index})" class="action-btn" id="moveBtn${index}" title="Move &amp; Rename">${ICONS.move}</div>`;
      if (!isDir) {
        actionEdit = `<a class="action-btn" title="Edit file" target="_blank" rel="noopener noreferrer" href="${url}?edit">${ICONS.edit}</a>`;
      }
    }
    actionDelete = `<div onclick="deletePath(${index})" class="action-btn" id="deleteBtn${index}" title="Delete">${ICONS.delete}</div>`;
  }

  if (!actionEdit && !isDir) {
    actionView = `<a class="action-btn" title="View file" target="_blank" rel="noopener noreferrer" href="${url}?view">${ICONS.view}</a>`;
  }

  const ext = file.name.toLowerCase();
  const isVideo = VIDEO_FORMATS.some(v => ext.endsWith(v));
  if (!isDir && isVideo) {
    actionPlay = `<a class="action-btn" title="Open in resilient player" target="_blank" rel="noopener noreferrer" href="${url}?view">${ICONS.play}</a>`;
  }

  // ── Public link cells ───────────────────────────────────────
  let publinkCell = "";
  let curlCell    = "";
  let wgetCell    = "";
  let mobilePublinkBtn     = "";
  let mobilePublinkPlayBtn = "";

  // An entry gets public-link cells when the server issued a token for it.
  // Folders are linkable too: their token grants the whole subtree below them.
  // The read-only public-bucket viewer is the one case without tokens, and it
  // stays file-only, exactly as before.
  const hasPublink = d.publink_enabled
    && (d.publink_is_viewer ? !isDir : typeof file.publink_token === "string");

  if (d.publink_enabled) {
    if (hasPublink) {
      const displayFileName    = file.name.split("/").pop() || file.name;
      const isPublicVideo = !isDir && isVideo;

      let publicUrl;
      if (d.publink_is_viewer) {
        // Viewer mode: file is already public, link is the direct viewer URL
        publicUrl = newUrl(file.name);
      } else if (file.publink_token) {
        // The token is an HMAC keyed with a server-side secret: it is issued by
        // the server per entry and cannot be derived in the browser.
        const currentDir   = d.href.replace(/^\/+|\/+$/g, "");
        const relativePath = currentDir ? `${currentDir}/${file.name}` : file.name;
        const encodedRelativePath = relativePath.split("/").map(encodeURIComponent).join("/");
        publicUrl = `${window.location.origin}${d.uri_prefix}@public/${file.publink_token}/${encodedRelativePath}`;
      } else {
        publicUrl = newUrl(file.name);
      }

      const escapedPublicUrl   = escapeForOnclick(publicUrl);
      const resilientBtn  = isPublicVideo
        ? `<a href="${publicUrl}?view" class="copy-link-btn" target="_blank" rel="noopener noreferrer" title="Open in resilient player">${ICONS.play}</a>`
        : "";

      // A folder link browses, but `curl`/`wget` on it would just save a web
      // page. For folders the commands target `?zip`, so they fetch the folder
      // as an archive named after it; files keep the plain URL.
      const downloadUrl     = isDir ? `${publicUrl}?zip` : publicUrl;
      const downloadName    = isDir ? `${displayFileName}.zip` : displayFileName;
      const escapedDownloadUrl  = escapeForOnclick(downloadUrl);
      const escapedDownloadName = escapeForOnclick(downloadName);

      // Desktop: columns
      publinkCell = `
        <td class="col-publink">
          <div class="public-link-container">
            <a href="${publicUrl}" class="public-link-url" target="_blank" rel="noopener noreferrer" title="${publicUrl}">${encodedName}</a>
            <button class="copy-link-btn" onclick="copyPublicLink(this,'${escapedPublicUrl}')" title="Copy public link">
              <svg width="14" height="14" viewBox="0 0 16 16"><path d="M4 1.5H3a2 2 0 0 0-2 2V14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V3.5a2 2 0 0 0-2-2h-1v1h1a1 1 0 0 1 1 1V14a1 1 0 0 1-1 1H3a1 1 0 0 1-1-1V3.5a1 1 0 0 1 1-1h1v-1z"/><path d="M9.5 1a.5.5 0 0 1 .5.5v1a.5.5 0 0 1-.5.5h-3a.5.5 0 0 1-.5-.5v-1a.5.5 0 0 1 .5-.5h3zm-3-1A1.5 1.5 0 0 0 5 1.5v1A1.5 1.5 0 0 0 6.5 4h3A1.5 1.5 0 0 0 11 2.5v-1A1.5 1.5 0 0 0 9.5 0h-3z"/></svg>
            </button>
            ${resilientBtn}
          </div>
        </td>`;
      curlCell = `<td class="col-publink-curl"><button class="copy-command-btn" onclick="copyCurlCommand(this,'${escapedDownloadUrl}','${escapedDownloadName}')" title="Copy curl command">Curl</button></td>`;
      wgetCell = `<td class="col-publink-wget"><button class="copy-command-btn" onclick="copyWgetCommand(this,'${escapedDownloadUrl}','${escapedDownloadName}')" title="Copy wget command">Wget</button></td>`;

      // Mobile: trigger icon in actions column. Folders pass their archive URL
      // so the sheet's curl/wget fetch the zip, not the browsable page.
      mobilePublinkBtn = `<button class="action-btn publink-mobile-btn" onclick="openPublinkSheet('${escapedPublicUrl}','${escapeForOnclick(displayFileName)}',${isPublicVideo ? `'${escapeForOnclick(publicUrl + "?view")}'` : "null"},${isDir},'${escapedDownloadUrl}')\" title=\"Public link\">${ICONS.link}</button>`;
      if (isPublicVideo) {
        mobilePublinkPlayBtn = `<a class="action-btn mobile-publink-play" title="Open public link in resilient player" target="_blank" rel="noopener noreferrer" href="${publicUrl}?view">${ICONS.play}</a>`;
      }
    } else {
      publinkCell = `<td class="col-publink"></td>`;
      curlCell    = `<td class="col-publink-curl"></td>`;
      wgetCell    = `<td class="col-publink-wget"></td>`;
    }
  }

  const [sizeNum, sizeUnit] = isDir
    ? formatDirSizeParts(file.size)
    : formatFileSize(file.size);
  const sizeDisplay = `${sizeNum} ${sizeUnit}`;
  const sizeHtml = `<span class="size-num">${sizeNum}</span><span class="size-unit">${sizeUnit}</span>`;

  const videoClass = !isDir && isVideo ? " video-file" : "";
  const isAudio = AUDIO_FORMATS.some(v => ext.endsWith(v));
  const isMedia = !isDir && (isVideo || isAudio);
  const resumeValue = d.playback_resume_enabled && isMedia && Number.isFinite(file.resume_position)
    ? formatResumeHoursMinutes(file.resume_position)
    : "";
  const mobileResumeSuffix = d.playback_resume_enabled && isMedia
    ? `<span class="resume-mobile-inline" data-resume-inline="${index}">${resumeValue ? ` - (${resumeValue})` : ""}</span>`
    : "";
  const resumeCell = d.playback_resume_enabled
    ? `<td class="col-resume"${isMedia ? ` data-resume-cell="${index}"` : ""}>${resumeValue}</td>`
    : "";

  const isSelected = AppState.selection.has(index);

  return `
    <tr id="addPath${index}" data-index="${index}"${isSelected ? ` class="selected"` : ""}>
      <td class="col-checkbox"><input type="checkbox" class="path-checkbox" data-index="${index}"${isSelected ? " checked" : ""}></td>
      <td class="path col-icon">${getPathSvg(file.path_type)}</td>
      <td class="path col-name">
        <a href="${url}" class="${videoClass.trim()}" data-path="${url}" ${isDir ? "" : `target="_blank" rel="noopener noreferrer"`}>${encodedName}${mobileResumeSuffix}</a>
        <div class="row-meta">
          <span class="row-meta-size">${sizeDisplay}</span>
          <div class="col-actions-inner">
            ${actionDownload}${actionPlay}${actionView}${actionMove}${actionDelete}${actionEdit}${mobilePublinkBtn}${mobilePublinkPlayBtn}
          </div>
        </div>
      </td>
      <td class="col-mtime">${formatMtime(file.mtime)}</td>
      <td class="col-size">${sizeHtml}</td>
      ${resumeCell}
      <td class="col-actions">
        <div class="col-actions-inner">
          ${actionDownload}${actionPlay}${actionView}${actionMove}${actionDelete}${actionEdit}${mobilePublinkBtn}
        </div>
      </td>
      ${d.publink_enabled ? publinkCell + curlCell + wgetCell : ""}
    </tr>`;
}

// ═══════════════════════════════════════════════════════════════
// SECTION 9: UPLOADER CLASS
// ═══════════════════════════════════════════════════════════════

// How much of the end of an interrupted upload is compared with the file
// before the rest is appended to it
const RESUME_CHECK_BYTES = 65536;

class Uploader {
  /**
   * @param {File}     file
   * @param {string[]} pathParts
   */
  constructor(file, pathParts) {
    /** @type {Element|null} */
    this.$status = null;
    this.uploaded     = 0;
    this.uploadOffset = 0;
    this.lastUptime   = 0;
    this.startedAt    = 0;  // when the first transfer began
    this.settled      = false;
    this.retrying     = false;
    this.name = [...pathParts, file.name].join("/");
    this.idx  = Uploader.globalIdx++;
    this.file = file;
    this.url  = newUrl(this.name);
  }

  upload() {
    const { idx, name, url } = this;
    const encodedName = encodedStr(name);
    UI.uploadersTbody.insertAdjacentHTML("beforeend", `
      <tr id="upload${idx}" class="uploader">
        <td class="path col-icon">${getPathSvg()}</td>
        <td class="path col-name uploader-name"><a href="${url}">${encodedName}</a></td>
        <td class="col-progress" id="uploadStatus${idx}"></td>
      </tr>`);
    show(UI.uploadersTable);
    hide(UI.emptyFolder);
    this.$status = document.getElementById(`uploadStatus${idx}`);
    this.$status.innerHTML = "–";
    this.$status.addEventListener("click", e => {
      const m = /^retry(\d+)$/.exec(e.target.id);
      if (m) {
        const up = AppState.failUploaders.get(parseInt(m[1]));
        if (up) up.retry();
      }
    });
    Uploader.queues.push(this);
    Uploader.runQueue();
  }

  ajax() {
    const { url } = this;
    this.uploaded   = 0;
    this.lastUptime = Date.now();
    if (!this.startedAt) this.startedAt = this.lastUptime;
    const appending = this.uploadOffset > 0;

    const xhr = new XMLHttpRequest();
    xhr.upload.addEventListener("progress", e => this.progress(e), false);
    xhr.addEventListener("readystatechange", () => {
      if (xhr.readyState === 4) {
        if (xhr.status >= 200 && xhr.status < 300) {
          this.complete();
        } else if (appending && (xhr.status === 405 || xhr.status === 404)) {
          // The server cannot append, or no longer holds what it had received:
          // send the whole file
          this.uploadOffset = 0;
          this.ajax();
        } else if (xhr.status !== 0) {
          this.fail(`${xhr.status} ${xhr.statusText}`);
        }
      }
    });
    xhr.addEventListener("error",  () => this.fail(), false);
    xhr.addEventListener("abort",  () => this.fail(), false);

    if (appending) {
      xhr.open("PATCH", url);
      xhr.setRequestHeader("X-Update-Range", "append");
      xhr.send(this.file.slice(this.uploadOffset));
    } else {
      xhr.open("PUT", url);
      xhr.send(this.file);
    }
  }

  async retry() {
    // A second click while the first is still asking the server would start
    // two transfers for one row, and `runnings` would count one of them for ever.
    if (!this.settled || this.retrying) return;
    this.retrying = true;
    let offset;
    try {
      offset = await this.resumeOffset();
    } catch {
      // The server cannot be asked: the row stays failed, to be retried later
      return;
    } finally {
      this.retrying = false;
    }
    this.uploadOffset = offset;
    this.settled = false;
    Uploader.runnings++;
    this.ajax();
  }

  /**
   * How much of the file the server already holds from this upload, so that
   * only the rest is sent: 0 to send it all again.
   *
   * The server keeps what it received of an interrupted upload. But a file of
   * that name may as well be one which was there before and which the failed
   * request never reached, and appending to it corrupts it without any error:
   * the old head followed by the new tail, or nothing at all when it is the
   * longer one. What is on the server counts only if it can be this upload's:
   * written since the upload began, and ending with the very bytes of the file
   * at that place.
   * @returns {Promise<number>}
   */
  async resumeOffset() {
    const abort = new AbortController();
    try {
      const res = await fetch(this.url, {
        cache: "no-store",
        headers: { Range: `bytes=-${RESUME_CHECK_BYTES}` },
        signal: abort.signal,
      });
      if (res.status !== 206) return 0;
      // The size is read from Content-Range: a Content-Length is that of the
      // reply, which a server compressing its replies reports smaller.
      const range = /^bytes (\d+)-(\d+)\/(\d+)$/.exec(res.headers.get("content-range") || "");
      if (!range) return 0;
      const [start, end, size] = range.slice(1).map(Number);
      if (end !== size - 1 || size > this.file.size) return 0;

      // Both times are the server's, so its clock need not agree with ours.
      // HTTP dates are in whole seconds, hence the second of allowance.
      const age = Date.parse(res.headers.get("date") || "")
        - Date.parse(res.headers.get("last-modified") || "");
      if (!(age <= Date.now() - this.startedAt + 1000)) return 0;

      const [held, sent] = await Promise.all([
        res.arrayBuffer(),
        this.file.slice(start, size).arrayBuffer(),
      ]);
      return sameBytes(held, sent) ? size : 0;
    } finally {
      // Drops a reply which is not going to be read, such as the whole file
      // from a server which ignores Range
      abort.abort();
    }
  }

  progress(event) {
    const now   = Date.now();
    const elapsed = now - this.lastUptime;
    if (elapsed < 300) return; // throttle update for safari
    const speed = (event.loaded - this.uploaded) / elapsed * 1000;
    const [sv, su] = formatFileSize(speed);
    const pct  = formatPercent(((event.loaded + this.uploadOffset) / this.file.size) * 100);
    const eta  = speed > 0 ? formatDuration((event.total - event.loaded) / speed) : "";
    this.$status.innerHTML =
      `<span style="width:80px">${sv} ${su}/s</span><span>${pct} ${eta}</span>`;
    this.uploaded   = event.loaded;
    this.lastUptime = now;
  }

  complete() {
    if (this.settled) return;
    this.settled = true;
    const replacement = this.$status.cloneNode(true);
    replacement.innerHTML = `✓`;
    this.$status.parentNode.replaceChild(replacement, this.$status);
    this.$status = null;
    AppState.failUploaders.delete(this.idx);
    Uploader.runnings--;
    Uploader.runQueue();
  }

  fail(reason = "") {
    // A single transfer can raise both `error` and `abort`; without this guard
    // `runnings` goes negative and the maxUploads cap stops holding.
    if (this.settled) return;
    this.settled = true;
    this.$status.innerHTML =
      `<span style="width:20px" title="${encodedStr(reason)}">✗</span><span class="retry-btn" id="retry${this.idx}" title="Retry">↻</span>`;
    AppState.failUploaders.set(this.idx, this);
    Uploader.runnings--;
    Uploader.runQueue();
  }
}

Uploader.globalIdx = 0;
Uploader.runnings  = 0;
Uploader.authPromise = null;
/** @type {Uploader[]} */
Uploader.queues = [];

/** Starts the queued uploads there is room for. */
Uploader.runQueue = async () => {
  if (Uploader.runnings >= AppState.maxUploads) return;
  if (Uploader.queues.length === 0) return;
  Uploader.runnings++;
  const uploader = Uploader.queues.shift();
  // Share one in-flight check: setting a flag before awaiting let a second
  // concurrent upload start unauthenticated.
  if (!Uploader.authPromise) {
    Uploader.authPromise = checkAuth().catch(() => { Uploader.authPromise = null; });
  }
  await Uploader.authPromise;
  uploader.ajax();
};

// prevent leaving page while uploads in progress
window.addEventListener('beforeunload', (event) => {
  if (Uploader.queues.length > 0 || Uploader.runnings > 0) {
    event.preventDefault();
    event.returnValue = '';
    return '';
  }
});

// ═══════════════════════════════════════════════════════════════
// SECTION 10: UPLOAD / DROPZONE SETUP
// ═══════════════════════════════════════════════════════════════

function setupDropzone() {
  ["drag","dragstart","dragend","dragover","dragenter","dragleave","drop"].forEach(name => {
    document.addEventListener(name, e => { e.preventDefault(); e.stopPropagation(); });
  });
  document.addEventListener("drop", e => {
    const items = Array.from(e.dataTransfer?.items ?? []);
    if (!items.length) return;
    if (!items[0].webkitGetAsEntry) {
      Array.from(e.dataTransfer.files)
        .filter(f => f.size > 0)
        .forEach(f => new Uploader(f, []).upload());
    } else {
      // Text or a link dropped on the page is not an entry
      addFileEntries(items.map(i => i.webkitGetAsEntry()).filter(Boolean), []);
    }
  });
}

function setupUploadFile() {
  show(UI.btnUploadFile);
  show(UI.btnUploadFolder);
  UI.inputUploadFile.addEventListener("change", e => {
    Array.from(e.target.files).forEach(f => new Uploader(f, []).upload());
    // Choosing the same file again is no change otherwise
    e.target.value = "";
  });
  UI.inputUploadFolder.addEventListener("change", e => {
    Array.from(e.target.files).forEach(f => {
      const parts = f.webkitRelativePath ? f.webkitRelativePath.split("/").slice(0, -1) : [];
      new Uploader(f, parts).upload();
    });
    e.target.value = "";
  });
}

function setupNewFolder() {
  show(UI.btnNewFolder);
  UI.btnNewFolder.addEventListener("click", () => {
    const name = prompt("Enter folder name");
    if (name) createFolder(name);
  });
}

function setupNewFile() {
  show(UI.btnNewFile);
  UI.btnNewFile.addEventListener("click", () => {
    const name = prompt("Enter file name");
    if (name) createFile(name);
  });
}

function normalizeUploadLimit(value) {
  if (!Number.isFinite(value) || value < 1) return 1;
  return Math.min(value, 10);
}

function setupUploadLimitControl() {
  show(UI.uploadLimit);
  const stored  = storageGet(sessionStorage, MAX_UPLOADINGS_KEY);
  const initial = normalizeUploadLimit(stored ? parseInt(stored, 10) : AppState.maxUploads);
  AppState.maxUploads = initial;
  UI.uploadLimitInput.value   = String(initial);
  UI.uploadLimitBadge.textContent = String(initial);

  const applyValue = () => {
    const next = normalizeUploadLimit(parseInt(UI.uploadLimitInput.value, 10));
    UI.uploadLimitInput.value = String(next);
    AppState.maxUploads = next;
    storageSet(sessionStorage, MAX_UPLOADINGS_KEY, String(next));
    UI.uploadLimitBadge.textContent = String(next);
    // Each upload which ends starts one more: a higher limit needs its own start
    for (let i = Uploader.runnings; i < next; i++) Uploader.runQueue();
  };

  UI.uploadLimitApply.addEventListener("click", applyValue);
  UI.uploadLimitInput.addEventListener("keydown", e => {
    if (e.key === "Enter") { e.preventDefault(); applyValue(); }
  });
  UI.uploadLimitInput.addEventListener("blur", () => {
    if (!UI.uploadLimitInput.value) {
      UI.uploadLimitInput.value = String(AppState.maxUploads);
    }
  });
}

async function addFileEntries(entries, dirs) {
  for (const entry of entries) {
    if (entry.isFile) {
      entry.file(f => new Uploader(f, dirs).upload());
    } else if (entry.isDirectory) {
      const reader = entry.createReader();
      const cb = entries => {
        if (entries.length > 0) {
          addFileEntries(entries, [...dirs, entry.name]);
          reader.readEntries(cb);
        }
      };
      reader.readEntries(cb);
    }
  }
}

// ═══════════════════════════════════════════════════════════════
// SECTION 11: SEARCH
// ═══════════════════════════════════════════════════════════════

function setupSearch() {
  show(UI.searchForm);
  UI.searchForm.addEventListener("submit", e => {
    e.preventDefault();
    const q = new FormData(UI.searchForm).get("q");
    location.href = baseUrl() + (q ? "?q=" + encodeURIComponent(q) : "");
  });
  if (AppState.params.q) {
    UI.searchInput.value = AppState.params.q;
  }
}

// ═══════════════════════════════════════════════════════════════
// SECTION 12: AUTHENTICATION
// ═══════════════════════════════════════════════════════════════

async function setupAuth() {
  const d = AppState.data;
  const isPublicPage = window.location.pathname.includes("/@public/");
  if (d.user) {
    show(UI.btnLogout);
    UI.btnLogout.addEventListener("click", logout);
    UI.userName.textContent = d.user;
  } else if (!isPublicPage) {
    show(UI.btnLogin);
    UI.btnLogin.addEventListener("click", async () => {
      try { await checkAuth("login"); } catch {}
      location.reload();
    });
  }
}

async function checkAuth(variant) {
  if (!AppState.data.auth) return;
  const qs  = variant ? `?${variant}` : "";
  const res = await fetch(baseUrl() + qs, { method: "CHECKAUTH" });
  await assertResOK(res);
  hide(UI.btnLogin);
  show(UI.btnLogout);
  UI.userName.textContent = await res.text();
}

function logout() {
  if (!AppState.data.auth) return;
  const url = baseUrl();
  const xhr = new XMLHttpRequest();
  xhr.open("LOGOUT", url, true, AppState.data.user);
  xhr.onload = () => { location.href = url; };
  xhr.send();
}

function setupDownloadWithToken() {
  document.addEventListener("click", async e => {
    const link = e.target.closest("a.dlwt");
    if (!link) return;
    e.preventDefault();
    try {
      const orig = link.getAttribute("href");
      const tUrl = new URL(orig);
      tUrl.searchParams.set("tokengen", "");
      const res = await fetch(tUrl);
      if (!res.ok) throw new Error("Failed to fetch token");
      const token = await res.text();
      const dUrl  = new URL(orig);
      dUrl.searchParams.set("token", token);
      const a = document.createElement("a");
      a.href = dUrl.toString();
      a.download = "";
      document.body.appendChild(a);
      a.click();
      document.body.removeChild(a);
    } catch (err) {
      alert(`Failed to download, ${err.message}`);
    }
  });
}

// ═══════════════════════════════════════════════════════════════
// SECTION 13: FILE OPERATIONS
// ═══════════════════════════════════════════════════════════════

/**
 * Delete a path by row index. Called via inline onclick.
 * @param {number} index
 */
async function deletePath(index) {
  const file = AppState.data.paths[index];
  if (!file) return;
  await doDeletePath(file.name, newUrl(file.name), () => {
    forgetPath(index);
    updateSelectionUI();
    if (!AppState.data.paths.find(v => !!v)) {
      hide(UI.pathsTable);
      const note = AppState.params.q ? "No results"
        : AppState.data.dir_exists ? "Empty folder"
        : "Folder will be created when a file is uploaded";
      UI.emptyFolder.textContent = note;
      show(UI.emptyFolder);
    }
  });
}

async function doDeletePath(name, url, cb) {
  if (!confirm(`Delete \`${name}\`?`)) return;
  try {
    await checkAuth();
    const res = await fetch(url, { method: "DELETE" });
    await assertResOK(res);
    cb();
  } catch (err) {
    alert(`Cannot delete \`${name}\`, ${err.message}`);
  }
}

/**
 * Move/rename a path by row index. Called via inline onclick.
 * @param {number} index
 */
async function movePath(index) {
  const file = AppState.data.paths[index];
  if (!file) return;
  const fileUrl    = newUrl(file.name);
  const newFileUrl = await doMovePath(fileUrl);
  if (newFileUrl) {
    location.href = newFileUrl.split("/").slice(0, -1).join("/");
  }
}

async function doMovePath(fileUrl) {
  const obj    = new URL(fileUrl);
  const prefix = AppState.data.uri_prefix.slice(0, -1);
  const filePath = decodeURIComponent(obj.pathname.slice(prefix.length));

  let newPath = prompt("Enter new path", filePath);
  if (!newPath) return null;
  if (!newPath.startsWith("/")) newPath = "/" + newPath;
  if (filePath === newPath) return null;
  const newFileUrl = obj.origin + prefix + newPath.split("/").map(encodeURIComponent).join("/");

  try {
    await checkAuth();
    const head = await fetch(newFileUrl, { method: "HEAD" });
    if (head.status === 200 && !confirm("Override existing file?")) return null;
    const res = await fetch(fileUrl, {
      method: "MOVE",
      headers: { "Destination": newFileUrl },
    });
    await assertResOK(res);
    return newFileUrl;
  } catch (err) {
    alert(`Cannot move \`${filePath}\` to \`${newPath}\`, ${err.message}`);
    return null;
  }
}

async function createFolder(name) {
  const url = newUrl(name);
  try {
    await checkAuth();
    const res = await fetch(url, { method: "MKCOL" });
    await assertResOK(res);
    location.href = url;
  } catch (err) {
    alert(`Cannot create folder \`${name}\`, ${err.message}`);
  }
}

async function createFile(name) {
  const url = newUrl(name);
  try {
    await checkAuth();
    const head = await fetch(url, { method: "HEAD" });
    if (head.ok) throw new Error("it already exists");
    const res = await fetch(url, { method: "PUT", body: "" });
    await assertResOK(res);
    location.href = url + "?edit";
  } catch (err) {
    alert(`Cannot create file \`${name}\`, ${err.message}`);
  }
}

async function saveChange() {
  try {
    await checkAuth();
    const body = UI.editor.value.replace(/\n/g, AppState.editorEol);
    const res = await fetch(baseUrl(), { method: "PUT", body });
    await assertResOK(res);
    location.reload();
  } catch (err) {
    alert(`Failed to save file, ${err.message}`);
  }
}

function isMediaName(name) {
  const lowerName = name.toLowerCase();
  return VIDEO_FORMATS.some(v => lowerName.endsWith(v)) || AUDIO_FORMATS.some(v => lowerName.endsWith(v));
}

function isDirectoryItem(item) {
  return !!item && item.path_type.endsWith("Dir");
}

function isMediaItem(item) {
  return !!item && !isDirectoryItem(item) && isMediaName(item.name);
}

function buildMediaUrl(pathName) {
  return newUrl(pathName.replace(/^\/+/, "")).split(/[?#]/)[0];
}

function joinPathNames(parent, child) {
  return [parent, child]
    .filter(Boolean)
    .map(part => part.replace(/^\/+|\/+$/g, ""))
    .filter(Boolean)
    .join("/");
}

function buildPlaylistEntry(pathName) {
  const normalizedPath = pathName.replace(/^\/+/, "");
  return {
    name: normalizedPath,
    url: buildMediaUrl(normalizedPath)
  };
}

function buildDirectoryListingUrl(dirName) {
  const url = new URL(newUrl(dirName).split(/[?#]/)[0]);
  if (!url.pathname.endsWith("/")) url.pathname += "/";
  url.search = "";
  url.searchParams.set("json", "");
  return url.toString();
}

async function collectPlaylistEntriesFromDirectory(dirName, playlist, seenFiles, seenDirs) {
  const normalizedDir = dirName.replace(/^\/+|\/+$/g, "");
  if (!normalizedDir || seenDirs.has(normalizedDir)) return;
  seenDirs.add(normalizedDir);

  const res = await fetch(buildDirectoryListingUrl(normalizedDir));
  await assertResOK(res);
  const data = await res.json();
  const paths = Array.isArray(data?.paths) ? data.paths : [];

  for (const item of paths) {
    if (!item || typeof item.name !== "string") continue;

    const fullName = joinPathNames(normalizedDir, item.name);
    if (isDirectoryItem(item)) {
      await collectPlaylistEntriesFromDirectory(fullName, playlist, seenFiles, seenDirs);
      continue;
    }

    if (!isMediaName(fullName) || seenFiles.has(fullName)) continue;
    seenFiles.add(fullName);
    playlist.push(fullName);
  }
}

async function collectSelectedMediaPaths(selectedItems) {
  const mediaPaths = [];
  const seenFiles = new Set();
  const seenDirs = new Set();

  for (const item of selectedItems) {
    if (isDirectoryItem(item)) {
      await collectPlaylistEntriesFromDirectory(item.name, mediaPaths, seenFiles, seenDirs);
      continue;
    }

    if (!isMediaItem(item) || seenFiles.has(item.name)) continue;
    seenFiles.add(item.name);
    mediaPaths.push(item.name);
  }

  return mediaPaths;
}

/**
 * Repaints one row's resume position, in the table cell and in the mobile
 * inline suffix. A non-finite `resumeSeconds` means "no saved position": the
 * cell is blanked, matching how a row is first rendered.
 * @param {number} index
 * @param {number} resumeSeconds
 */
function setRowResumeValue(index, resumeSeconds) {
  const file = AppState.data?.paths?.[index];
  if (!AppState.data?.playback_resume_enabled || !isMediaItem(file)) return;

  const hasPosition = Number.isFinite(resumeSeconds);
  const resumeText = hasPosition ? formatResumeHoursMinutes(resumeSeconds) : "";
  if (hasPosition) file.resume_position = resumeSeconds;
  else delete file.resume_position;

  const resumeCell = document.querySelector(`[data-resume-cell="${index}"]`);
  if (resumeCell) resumeCell.textContent = resumeText;

  const resumeInline = document.querySelector(`[data-resume-inline="${index}"]`);
  if (resumeInline) resumeInline.textContent = hasPosition ? ` - (${resumeText})` : "";
}

/**
 * Re-reads the saved playback positions from the listing endpoint and repaints
 * every media row.
 *
 * The initial page is rendered server-side, so a position saved afterwards (the
 * video was opened in another tab) is only visible after a reload. Polling
 * would keep the column fresh on its own; the caller decides when to run this.
 * @returns {Promise<boolean>} whether anything was repainted
 */
async function refreshResumePositions() {
  const d = AppState.data;
  const askedAt = Date.now();
  if (!d?.playback_resume_enabled || d.kind !== "Index") return false;
  if (!Array.isArray(d.paths) || !d.paths.some(isMediaItem)) return false;

  let listing;
  try {
    const url = new URL(buildDirectoryListingUrl(""));
    // The rows of a search are not those of the folder
    const query = new URL(location.href).searchParams.get("q");
    if (query) url.searchParams.set("q", query);
    const res = await fetch(url.toString());
    if (!res.ok) return false;
    listing = await res.json();
  } catch {
    // Offline or the folder moved: keep whatever is on screen.
    return false;
  }
  if (!Array.isArray(listing?.paths)) return false;

  // Keyed by name: the row order and the listing order are independent, and a
  // row whose file was deleted meanwhile is simply not found and left alone.
  const positions = new Map();
  for (const item of listing.paths) {
    if (isMediaItem(item)) positions.set(item.name, item.resume_position);
  }

  let repainted = false;
  d.paths.forEach((file, index) => {
    if (!isMediaItem(file) || !positions.has(file.name)) return;
    if (resumeNews.get(index) > askedAt - RESUME_NEWS_FRESH_MS) return;
    const position = positions.get(file.name);
    if (file.resume_position === position) return;
    setRowResumeValue(index, position);
    repainted = true;
  });
  return repainted;
}

/** When another tab last announced the position of a row, by row index. */
const resumeNews = new Map();
// A player closing announces its position while still sending it: a listing
// asked for in the meantime may carry the one before
const RESUME_NEWS_FRESH_MS = 5000;

/**
 * Tells the listings open in other tabs of a position the server was sent.
 * @param {string} url  of the media
 * @param {number|null} position  null once cleared
 */
function announceResumePosition(url, position) {
  const { pathname } = new URL(url, location.href);
  // The time makes every value different: an equal one raises no event
  storageSet(localStorage, RESUME_NEWS_KEY, JSON.stringify({ pathname, position, at: Date.now() }));
}

/** @returns {(event: StorageEvent) => void} paints what other tabs announce */
function resumeNewsPainter() {
  let rows = null;
  return event => {
    if (event.key !== RESUME_NEWS_KEY || !event.newValue) return;
    let news;
    try { news = JSON.parse(event.newValue); } catch { return; }
    rows ??= new Map(AppState.data.paths.flatMap((file, index) =>
      isMediaItem(file) ? [[new URL(buildMediaUrl(file.name)).pathname, index]] : []));
    const index = rows.get(news?.pathname);
    if (index === undefined) return;
    resumeNews.set(index, Date.now());
    setRowResumeValue(index, Number.isFinite(news.position) ? Math.floor(news.position) : undefined);
  };
}

/**
 * Keeps the Resume column in sync without a reload: the video player opens in a
 * new tab, so the listing sits in the background while playback progresses and
 * the position only becomes visible once the user comes back to this tab.
 *
 * Both `visibilitychange` and `focus` fire on the way back, and a hidden tab can
 * fire either again, so the refresh is rate-limited rather than debounced: a
 * returning tab updates immediately, and rapid alt-tabbing cannot re-list the
 * directory more than once per interval. What this browser plays does not wait
 * for that: the player announces every position it saves.
 */
function setupResumePositionSync() {
  if (!AppState.data?.playback_resume_enabled || AppState.data.kind !== "Index") return;

  // `null` until the first sync runs: a plain 0 would suppress that first run
  // whenever the clock is still near zero.
  let lastRun = null;
  const MIN_INTERVAL_MS = 30000;
  // Searching slow storage takes much longer than reading a folder, and is
  // repeated less often in proportion
  const INTERVAL_PER_MS = 30;
  let interval = MIN_INTERVAL_MS;

  const sync = () => {
    if (document.hidden) return;
    const now = Date.now();
    if (lastRun !== null && now - lastRun < interval) return;
    lastRun = now;
    interval = Infinity;
    void refreshResumePositions().then(() => {
      interval = Math.max(MIN_INTERVAL_MS, (Date.now() - now) * INTERVAL_PER_MS);
    });
  };

  document.addEventListener("visibilitychange", sync);
  window.addEventListener("focus", sync);
  window.addEventListener("storage", resumeNewsPainter());

  // Back from a player opened in this same tab: the page is the one left, kept
  // by the browser or taken from its cache.
  const refresh = () => { lastRun = null; sync(); };
  window.addEventListener("pageshow", event => { if (event.persisted) refresh(); });
  if (navigationType() === "back_forward") refresh();
}

// ═══════════════════════════════════════════════════════════════
// SECTION 14: MULTI-SELECTION
// ═══════════════════════════════════════════════════════════════

function setupMultiSelection() {
  const $all = document.getElementById("select-all-checkbox");
  if ($all) $all.addEventListener("change", onSelectAll);

  UI.pathsTbody.addEventListener("change", onCheckboxChange);

  UI.selBtnDownload.addEventListener("click", e => { e.preventDefault(); downloadSelectedAsZip(); });
  UI.selBtnMove.addEventListener("click",     e => { e.preventDefault(); moveSelected(); });
  UI.selBtnDelete.addEventListener("click",   e => { e.preventDefault(); deleteSelected(); });
  UI.selBtnPlaylist.addEventListener("click", e => { e.preventDefault(); startPlaylist(); });
  UI.selBtnResumeReset.addEventListener("click", e => { e.preventDefault(); resetSelectedResume(); });
  UI.selBtnClear.addEventListener("click",    e => { e.preventDefault(); clearSelection(); });
}

function onSelectAll(e) {
  const checked = e.target.checked;
  AppState.selection.clear();
  if (checked) {
    AppState.data.paths.forEach((file, index) => { if (file) AppState.selection.add(index); });
  }
  UI.pathsTbody.querySelectorAll(".path-checkbox").forEach($cb => {
    $cb.checked = checked;
    $cb.closest("tr").classList.toggle("selected", checked);
  });
  updateSelectionUI();
}

function onCheckboxChange(e) {
  const idx = parseInt(e.target.dataset.index);
  if (e.target.checked) AppState.selection.add(idx);
  else                  AppState.selection.delete(idx);
  e.target.closest("tr").classList.toggle("selected", e.target.checked);

  const $all  = document.getElementById("select-all-checkbox");
  const total = AppState.data.paths.filter(Boolean).length;
  if ($all) $all.checked = AppState.selection.size === total;

  updateSelectionUI();
}

function updateSelectionUI() {
  const count = AppState.selection.size;
  const d     = AppState.data;

  if (count > 0) {
    show(UI.selectionToolbar);
    UI.selectionCount.textContent = `${count} selected`;

    if (d.allow_archive)                   show(UI.selBtnDownload);
    if (d.allow_delete && d.allow_upload)  show(UI.selBtnMove);
    if (d.allow_delete)                    show(UI.selBtnDelete);

    const hasPlaylistCandidates = Array.from(AppState.selection).some(i => {
      const f = d.paths[i];
      return isDirectoryItem(f) || isMediaItem(f);
    });
    if (hasPlaylistCandidates) show(UI.selBtnPlaylist);
    else hide(UI.selBtnPlaylist);

    if (d.playback_resume_enabled && hasPlaylistCandidates) show(UI.selBtnResumeReset);
    else hide(UI.selBtnResumeReset);
  } else {
    hide(UI.selectionToolbar);
    AppState.selection.clear();
  }
}

/**
 * The current selection as `{ index, file }` pairs, skipping rows that have
 * already been removed. Callers need the index, so it must travel with the
 * entry rather than be recovered by position afterwards.
 * @returns {{index: number, file: PathItem}[]}
 */
function selectedEntries() {
  const d = AppState.data;
  return Array.from(AppState.selection)
    .map(index => ({ index, file: d.paths[index] }))
    .filter(entry => !!entry.file);
}

/**
 * Drop a path from the model, the table and the selection. Leaving a removed
 * index in the selection is what desynchronised the bulk operations.
 * @param {number} index
 */
function forgetPath(index) {
  AppState.data.paths[index] = null;
  document.getElementById(`addPath${index}`)?.remove();
  AppState.selection.delete(index);
}

function clearSelection() {
  AppState.selection.clear();
  document.querySelectorAll(".path-checkbox").forEach($cb => { $cb.checked = false; });
  document.querySelectorAll("tr.selected").forEach(row => row.classList.remove("selected"));
  const $all = document.getElementById("select-all-checkbox");
  if ($all) $all.checked = false;
  updateSelectionUI();
}

async function downloadSelectedAsZip() {
  if (AppState.selection.size === 0) return;
  const d = AppState.data;
  const files = Array.from(AppState.selection)
    .map(i => d.paths[i])
    .filter(Boolean);
  if (!files.length) { alert("No valid files selected"); return; }

  // Single directory → native ZIP
  if (files.length === 1 && files[0].path_type.endsWith("Dir")) {
    const file = files[0];
    let url    = newUrl(file.name) + "/?zip";
    if (d.user) {
      try {
        await checkAuth();
        const tUrl = new URL(url);
        tUrl.searchParams.set("tokengen", "");
        const res = await fetch(tUrl);
        if (!res.ok) throw new Error("Failed to fetch token");
        const token = await res.text();
        const dUrl  = new URL(url);
        dUrl.searchParams.set("token", token);
        url = dUrl.toString();
      } catch (err) {
        alert(`Failed to download: ${err.message}`);
        return;
      }
    }
    const a = document.createElement("a");
    a.href = url; a.download = file.name + ".zip";
    document.body.appendChild(a); a.click(); document.body.removeChild(a);
    return;
  }

  const names = Array.from(new Set(files.map(f => f.name)));
  if (!names.length)                             { alert("No valid files selected"); return; }
  if (names.length > MAX_MULTI_ZIP_SELECTION)    { alert(`Too many items. Max ${MAX_MULTI_ZIP_SELECTION}.`); return; }
  const selectionJson = JSON.stringify(names);
  if (selectionJson.length > MAX_MULTI_ZIP_PAYLOAD) { alert("Selection too large."); return; }

  const base = new URL(baseUrl());
  base.searchParams.set("zip", "multi");
  base.searchParams.set("paths", selectionJson);

  try {
    let downloadUrl = new URL(base.toString());
    if (d.user) {
      await checkAuth();
      const tUrl = new URL(base.toString());
      tUrl.searchParams.set("tokengen", "");
      const res = await fetch(tUrl);
      if (!res.ok) throw new Error("Failed to fetch token");
      downloadUrl = new URL(base.toString());
      downloadUrl.searchParams.set("token", await res.text());
    }
    const head = await fetch(downloadUrl.toString(), { method: "HEAD" });
    if (!head.ok) throw new Error((await head.text()) || `Error ${head.status}`);
    const a = document.createElement("a");
    a.href = downloadUrl.toString(); a.download = "selection.zip";
    document.body.appendChild(a); a.click(); document.body.removeChild(a);
  } catch (err) {
    alert(`Failed to download selection: ${err.message}`);
  }
}

async function moveSelected() {
  if (AppState.selection.size === 0) return;
  const d     = AppState.data;
  // Keep each row's index attached to its entry. Deriving it later from
  // `selection[files.indexOf(file)]` breaks as soon as one selected index has
  // been nulled (the per-row delete button does exactly that): the filtered
  // and unfiltered arrays no longer line up and the wrong row is marked gone.
  const entries = selectedEntries();
  if (!entries.length) { alert("No valid files selected"); return; }
  const files = entries.map(e => e.file);

  const currentPath = d.href.replace(/^\/+|\/+$/g, "");
  const defaultDest = currentPath ? `/${currentPath}/` : "/";
  let destPath = prompt(`Move ${files.length} item(s) to:`, defaultDest);
  if (!destPath) return;
  if (!destPath.startsWith("/")) destPath = "/" + destPath;
  if (!destPath.endsWith("/"))   destPath += "/";

  try {
    await checkAuth();
    let successCount = 0;
    const failedFiles = [];

    for (const { index: idx, file } of entries) {
      const fileUrl = newUrl(file.name);
      const obj     = new URL(fileUrl);
      const prefix  = d.uri_prefix.slice(0, -1);
      const newFilePath = destPath + file.name;
      const newFileUrl  = obj.origin + prefix + newFilePath.split("/").map(encodeURIComponent).join("/");

      try {
        const head = await fetch(newFileUrl, { method: "HEAD" });
        if (head.status === 200) {
          if (!confirm(`File "${file.name}" already exists. Override?`)) {
            failedFiles.push(`${file.name} (skipped)`);
            continue;
          }
        }
        const res = await fetch(fileUrl, {
          method: "MOVE",
          headers: { "Destination": newFileUrl },
        });
        if (res.ok) {
          successCount++;
          forgetPath(idx);
        } else {
          throw new Error((await res.text()) || `Status ${res.status}`);
        }
      } catch (err) {
        failedFiles.push(`${file.name} (${err.message})`);
      }
    }

    let msg = `Moved ${successCount} of ${files.length} item(s)`;
    if (failedFiles.length) msg += `\n\nFailed:\n${failedFiles.join("\n")}`;
    alert(msg);
    clearSelection();
    if (!d.paths.find(v => !!v)) {
      hide(UI.pathsTable);
      UI.emptyFolder.textContent = AppState.params.q ? "No results" : "Empty folder";
      show(UI.emptyFolder);
    }
  } catch (err) {
    alert(`Failed to move files: ${err.message}`);
  }
}

async function deleteSelected() {
  if (AppState.selection.size === 0) return;
  const d     = AppState.data;
  const entries = selectedEntries();
  if (!entries.length) { alert("No valid files selected"); return; }
  const files = entries.map(e => e.file);

  if (!confirm(`Delete ${files.length} item(s)?\n\n${files.map(f => f.name).join(", ")}`)) return;

  try {
    await checkAuth();
    let successCount = 0;
    const failedFiles = [];

    for (const { index: idx, file } of entries) {
      try {
        const res = await fetch(newUrl(file.name), { method: "DELETE" });
        if (res.ok) {
          successCount++;
          forgetPath(idx);
        } else {
          throw new Error((await res.text()) || `Status ${res.status}`);
        }
      } catch (err) {
        failedFiles.push(`${file.name} (${err.message})`);
      }
    }

    let msg = `Deleted ${successCount} of ${files.length} item(s)`;
    if (failedFiles.length) msg += `\n\nFailed:\n${failedFiles.join("\n")}`;
    alert(msg);
    clearSelection();
    if (!d.paths.find(v => !!v)) {
      hide(UI.pathsTable);
      UI.emptyFolder.textContent = AppState.params.q ? "No results" : "Empty folder";
      show(UI.emptyFolder);
    }
  } catch (err) {
    alert(`Failed to delete files: ${err.message}`);
  }
}

// ═══════════════════════════════════════════════════════════════
// SECTION 15: DISK STATISTICS
// ═══════════════════════════════════════════════════════════════

async function loadDiskStatsAsync() {
  try {
    const res = await fetch("?disk-stats");
    if (!res.ok) return;
    const data = await res.json();
    if (data.disk_usage !== undefined) {
      updateDiskStats(data.disk_usage, data.disk_total, data.disk_available);
    }
  } catch {}
}

function updateDiskStats(used, _total, available) {
  if (!UI.diskStats || !UI.diskStatsValue) return;

  if (!used) {
    UI.diskStatsValue.textContent = "Not available";
    show(UI.diskStats);
    return;
  }

  const [usedSize, usedUnit] = formatFileSize(used);
  // >100 TB is typically S3 / network mount — treat as unavailable
  if (!available || available <= 0 || available > 109951162777600) {
    UI.diskStatsValue.textContent = `${usedSize} ${usedUnit} used / not available`;
    show(UI.diskStats);
    return;
  }

  const [availSize, availUnit] = formatFileSize(available);
  UI.diskStatsValue.textContent = `${usedSize} ${usedUnit} used / ${availSize} ${availUnit} available`;
  show(UI.diskStats);
}

// ═══════════════════════════════════════════════════════════════
// SECTION 16: PUBLIC LINKS
// ═══════════════════════════════════════════════════════════════

/** Called from inline onclick in table rows. */
function copyPublicLink(btn, url) {
  copyTextToClipboard(btn, url);
}

/**
 * One shell argument. Double quotes, as always, for what they keep literal in
 * every shell (cmd.exe included); POSIX single quotes for a value with a
 * character double quotes would still interpret, such as `$(...)` in a
 * hostile file name, so pasting the command never runs anything.
 */
function shellArg(value) {
  if (!/[$`"\\!\x00-\x1f\x7f]/.test(value)) return `"${value}"`;
  return `'${value.replace(/'/g, "'\\''")}'`;
}

function curlCommand(url, fileName) {
  return `curl -o ${shellArg(fileName)} -L ${shellArg(url)}`;
}

function wgetCommand(url, fileName) {
  return fileName ? `wget -O ${shellArg(fileName)} ${shellArg(url)}` : `wget ${shellArg(url)}`;
}

function copyCurlCommand(btn, url, fileName) {
  copyTextToClipboard(btn, curlCommand(url, fileName));
}

/**
 * @param {string} url
 * @param {string} [fileName] explicit output name. A folder link is archived
 *   (`?zip`), so naming the file keeps the command predictable instead of
 *   relying on the server's Content-Disposition.
 */
function copyWgetCommand(btn, url, fileName) {
  copyTextToClipboard(btn, wgetCommand(url, fileName));
}

// ── Mobile bottom sheet ──────────────────────────────────────

/** @type {{ url: string, fileName: string, viewUrl: string|null }|null} */
let _sheetData = null;
let _sheetTimer = null;

function setupPublinkSheet() {
  if (!AppState.data.publink_enabled) return;

  UI.publinkBackdrop.addEventListener("click", closePublinkSheet);
  // "Copy" shares the link itself; only curl/wget fetch the archive, because a
  // folder link browses rather than downloads.
  UI.publinkSheetCopy.addEventListener("click", () => {
    if (_sheetData) copyTextToClipboard(UI.publinkSheetCopy, _sheetData.url);
  });
  UI.publinkSheetCurl.addEventListener("click", () => {
    if (_sheetData) {
      copyTextToClipboard(UI.publinkSheetCurl,
        curlCommand(_sheetData.downloadUrl, _sheetData.downloadName));
    }
  });
  UI.publinkSheetWget.addEventListener("click", () => {
    if (_sheetData) {
      copyTextToClipboard(UI.publinkSheetWget,
        wgetCommand(_sheetData.downloadUrl, _sheetData.downloadName));
    }
  });
}

/**
 * Open the mobile public-link bottom sheet.
 * Called from inline onclick on the mobile link icon.
 * @param {string}      url        browsable link, shown in the sheet
 * @param {string}      fileName
 * @param {string|null} viewUrl
 * @param {boolean}     [isDir]     a folder: the commands fetch `?zip` instead
 * @param {string}      [zipUrl]    the archive URL, when `isDir`
 */
function openPublinkSheet(url, fileName, viewUrl, isDir, zipUrl) {
  // A folder browses but is archived for download: `curl`/`wget` on the plain
  // link would only save an HTML page.
  const downloadUrl  = isDir ? (zipUrl || `${url}?zip`) : url;
  const downloadName = isDir ? `${fileName}.zip` : fileName;
  _sheetData = { url, fileName, viewUrl, downloadUrl, downloadName };
  UI.publinkSheetUrl.href        = url;
  UI.publinkSheetUrl.textContent = url;
  if (viewUrl) {
    UI.publinkSheetPlay.href = viewUrl;
    show(UI.publinkSheetPlay);
  } else {
    hide(UI.publinkSheetPlay);
  }
  clearTimeout(_sheetTimer);
  show(UI.publinkBackdrop, UI.publinkSheet);
  requestAnimationFrame(() => {
    UI.publinkBackdrop.classList.add("sheet-open");
    UI.publinkSheet.classList.add("sheet-open");
  });
}

function closePublinkSheet() {
  UI.publinkBackdrop.classList.remove("sheet-open");
  UI.publinkSheet.classList.remove("sheet-open");
  // A timer, not `transitionend`: that never fires for a transition cut short,
  // and the invisible backdrop then swallowed every tap on the page.
  clearTimeout(_sheetTimer);
  _sheetTimer = setTimeout(() => hide(UI.publinkBackdrop, UI.publinkSheet), 300);
}

// ═══════════════════════════════════════════════════════════════
// SECTION 17: RESILIENT VIDEO PLAYER
// ═══════════════════════════════════════════════════════════════

function detectBlackVideoBorders(pixels, width, height) {
  const darkLineRatio = 0.985;
  const darkPixelLimit = 24;
  const meanLumaLimit = 12;

  const isDarkLine = (offset, stride, length) => {
    let darkPixels = 0;
    let lumaTotal = 0;
    for (let i = 0, pos = offset; i < length; i++, pos += stride) {
      const luma = (54 * pixels[pos] + 183 * pixels[pos + 1] +
        19 * pixels[pos + 2]) >> 8;
      lumaTotal += luma;
      if (luma <= darkPixelLimit) darkPixels++;
    }
    return darkPixels / length >= darkLineRatio &&
      lumaTotal / length <= meanLumaLimit;
  };

  let top = 0;
  while (top < height && isDarkLine(top * width * 4, 4, width)) top++;
  let bottom = 0;
  while (bottom < height - top &&
    isDarkLine((height - 1 - bottom) * width * 4, 4, width)) bottom++;
  let left = 0;
  while (left < width && isDarkLine(left * 4, width * 4, height)) left++;
  let right = 0;
  while (right < width - left &&
    isDarkLine((width - 1 - right) * 4, width * 4, height)) right++;

  // Only accept paired, approximately symmetric borders. This avoids treating
  // dark scenes, fades or a deliberately black edge as letterboxing.
  const symmetricPair = (first, second, size) => {
    const minimum = Math.max(2, Math.floor(size * 0.015));
    const tolerance = Math.max(2, Math.floor(size * 0.025));
    return first >= minimum && second >= minimum &&
      Math.abs(first - second) <= tolerance ? [first, second] : [0, 0];
  };

  [top, bottom] = symmetricPair(top, bottom, height);
  [left, right] = symmetricPair(left, right, width);

  // Never discard a candidate large enough to risk hiding real content.
  if (width - left - right < width * 0.55 ||
      height - top - bottom < height * 0.55) {
    return { top: 0, right: 0, bottom: 0, left: 0 };
  }
  return { top, right, bottom, left };
}

/** A fade says nothing about the borders of the picture. */
function isBlackFrame(pixels) {
  for (let i = 0; i < pixels.length; i += 4) {
    if (pixels[i] > 24 || pixels[i + 1] > 24 || pixels[i + 2] > 24) return false;
  }
  return true;
}

function setupAutoLetterboxFit(video) {
  if (!video || video.dataset.autoLetterboxFit === "true") return;
  video.dataset.autoLetterboxFit = "true";

  if (!window.CSS || !CSS.supports("object-view-box", "inset(1%)")) return;

  const canvas = document.createElement("canvas");
  const ctx = canvas.getContext("2d", { willReadFrequently: true });
  if (!ctx) return;

  let sourceKey = "";
  let previousCandidate = null;
  let confirmations = 0;
  let appliedViewBox = "none";
  let lastSampleAt = 0;
  let disabled = false;

  const resetForSource = () => {
    previousCandidate = null;
    confirmations = 0;
    appliedViewBox = "none";
    lastSampleAt = 0;
    video.style.removeProperty("--video-view-box");
  };

  const sameCandidate = (a, b) => a && b &&
    ["top", "right", "bottom", "left"].every(edge =>
      Math.abs(a[edge] - b[edge]) <= 0.008);

  const sampleFrame = () => {
    if (disabled || video.readyState < 2 || !video.videoWidth || !video.videoHeight) return;

    const now = performance.now();
    // Often until the picture is known, then only to notice it changing
    const sampleInterval = confirmations < 3 ? 900 : 8000;
    if (now - lastSampleAt < sampleInterval) return;
    lastSampleAt = now;

    const scale = Math.min(1, 480 / video.videoWidth, 270 / video.videoHeight);
    const width = Math.max(1, Math.round(video.videoWidth * scale));
    const height = Math.max(1, Math.round(video.videoHeight * scale));
    canvas.width = width;
    canvas.height = height;

    try {
      ctx.drawImage(video, 0, 0, width, height);
      const pixels = ctx.getImageData(0, 0, width, height).data;
      if (isBlackFrame(pixels)) return;
      const borders = detectBlackVideoBorders(pixels, width, height);
      const candidate = {
        top: borders.top / height,
        right: borders.right / width,
        bottom: borders.bottom / height,
        left: borders.left / width,
      };

      if (sameCandidate(candidate, previousCandidate)) confirmations++;
      else {
        previousCandidate = candidate;
        confirmations = 1;
      }
      if (confirmations < 3) return;

      const hasBorders = Object.values(candidate).some(value => value > 0);
      const viewBox = hasBorders
        ? `inset(${(candidate.top * 100).toFixed(3)}% ` +
          `${(candidate.right * 100).toFixed(3)}% ` +
          `${(candidate.bottom * 100).toFixed(3)}% ` +
          `${(candidate.left * 100).toFixed(3)}%)`
        : "none";
      if (viewBox === appliedViewBox) return;

      appliedViewBox = viewBox;
      video.style.setProperty("--video-view-box", viewBox);
    } catch {
      // A cross-origin or protected stream cannot be sampled safely. In that
      // case retain the normal, uncropped `contain` behaviour.
      disabled = true;
      resetForSource();
    }
  };

  const scheduleSample = () => requestAnimationFrame(sampleFrame);
  video.addEventListener("loadedmetadata", () => {
    const nextSource = video.currentSrc.split(/[?#]/)[0];
    if (nextSource !== sourceKey) {
      sourceKey = nextSource;
      disabled = false;
      resetForSource();
    }
  });
  video.addEventListener("loadeddata", scheduleSample);
  video.addEventListener("playing", scheduleSample);
  video.addEventListener("timeupdate", scheduleSample);
  video.addEventListener("seeked", scheduleSample);
}

function getFullscreenElement() {
  return document.fullscreenElement || document.webkitFullscreenElement || null;
}

function setupCustomVideoFullscreen({ wrapper, button, toolbar, panel = null, backdrop = null }) {
  // `toolbar` may be a single element (playlist) or a list of toolbars: the
  // resilient player stacks a boost bar and a seek bar, both auto-hidden.
  const toolbars = toolbar == null ? [] :
    (toolbar.length === undefined ? [toolbar] : Array.from(toolbar));
  if (!wrapper || !button || !toolbars.length) return;

  const canRequest = typeof wrapper.requestFullscreen === "function" ||
    typeof wrapper.webkitRequestFullscreen === "function";
  if (!canRequest) {
    button.hidden = true;
    return;
  }

  let hideTimer = null;
  let orientationLockRequested = false;

  const isActive = () => getFullscreenElement() === wrapper;

  const setControlsVisible = visible => {
    toolbars.forEach(bar => bar.classList.toggle("toolbar-hidden", !visible));
    wrapper.classList.toggle("fullscreen-controls-hidden", !visible);
    if (panel) panel.classList.toggle("panel-hidden", !visible);
    if (backdrop) backdrop.classList.toggle("fullscreen-hidden", !visible);
  };

  const clearAutoHide = () => {
    clearTimeout(hideTimer);
    hideTimer = null;
  };

  const scheduleAutoHide = () => {
    clearAutoHide();
    if (!isActive()) return;
    hideTimer = setTimeout(() => setControlsVisible(false), 3000);
  };

  const revealControls = () => {
    if (!isActive()) return;
    setControlsVisible(true);
    scheduleAutoHide();
  };

  const updateButton = active => {
    const label = active ? "Exit fitted fullscreen" : "Enter fitted fullscreen";
    button.innerHTML = active ? ICONS.exitFullscreen : ICONS.enterFullscreen;
    button.title = label;
    button.setAttribute("aria-label", label);
    button.setAttribute("aria-pressed", String(active));
  };

  const lockLandscapeOrientation = async () => {
    const orientation = window.screen?.orientation;
    if (orientationLockRequested || !orientation || typeof orientation.lock !== "function") return;

    orientationLockRequested = true;
    try {
      await orientation.lock("landscape");
    } catch {
      orientationLockRequested = false;
    }
  };

  const unlockOrientation = () => {
    if (!orientationLockRequested) return;
    orientationLockRequested = false;
    try {
      window.screen.orientation.unlock();
    } catch {
      // The fullscreen exit must remain functional when unlock is unsupported.
    }
  };

  const handleFullscreenChange = () => {
    // Also entered on the way back from the video's own fullscreen, opened on
    // top of this one
    const active = isActive();
    wrapper.classList.toggle("custom-fit-fullscreen", active);
    if (!active) unlockOrientation();
    placeVideoMessage();
    updateButton(active);
    clearAutoHide();
    setControlsVisible(true);
    if (active) {
      void lockLandscapeOrientation();
      scheduleAutoHide();
    }
  };

  const requestCustomFullscreen = async () => {
    wrapper.classList.add("custom-fit-fullscreen");
    try {
      if (wrapper.requestFullscreen) await wrapper.requestFullscreen();
      else wrapper.webkitRequestFullscreen();
      if (getFullscreenElement() === wrapper) await lockLandscapeOrientation();
    } catch {
      wrapper.classList.remove("custom-fit-fullscreen");
      unlockOrientation();
      handleFullscreenChange();
    }
  };

  const exitCustomFullscreen = async () => {
    if (document.exitFullscreen) await document.exitFullscreen();
    else if (document.webkitExitFullscreen) document.webkitExitFullscreen();
  };

  button.addEventListener("click", async () => {
    try {
      if (getFullscreenElement() === wrapper) await exitCustomFullscreen();
      else await requestCustomFullscreen();
    } catch {
      wrapper.classList.remove("custom-fit-fullscreen");
      handleFullscreenChange();
    } finally {
      button.blur();
    }
  });

  wrapper.addEventListener("pointermove", revealControls);
  wrapper.addEventListener("pointerdown", revealControls);
  toolbars.forEach(bar => {
    bar.addEventListener("pointerenter", () => {
      if (isActive()) {
        setControlsVisible(true);
        clearAutoHide();
      }
    });
    bar.addEventListener("pointerleave", scheduleAutoHide);
  });
  document.addEventListener("keydown", revealControls);
  document.addEventListener("fullscreenchange", handleFullscreenChange);
  document.addEventListener("webkitfullscreenchange", handleFullscreenChange);
  document.addEventListener("fullscreenerror", handleFullscreenChange);
  document.addEventListener("webkitfullscreenerror", handleFullscreenChange);
  updateButton(false);
}

const SEEK_STEP_SECONDS = 30;

/**
 * Target position for a relative seek, clamped to the playable range.
 * @param {number} currentTime
 * @param {number} delta         seconds, negative to rewind
 * @param {number} duration      total length in seconds
 * @returns {number|null} the new position, or null when the media cannot be
 *   seeked yet (unknown duration, live stream, metadata not loaded)
 */
function clampSeekTime(currentTime, delta, duration) {
  if (!Number.isFinite(duration) || duration <= 0) return null;
  const from = Number.isFinite(currentTime) ? Math.max(0, currentTime) : 0;
  // Stay a hair before the end: seeking exactly to `duration` fires `ended`
  // and stops playback, which is not what a "skip forward" is expected to do.
  return Math.min(Math.max(0, from + delta), Math.max(0, duration - 0.25));
}

/**
 * Wires the resilient player's seek bar: two buttons moving playback by
 * SEEK_STEP_SECONDS in either direction, clamped to the media bounds.
 * @param {HTMLVideoElement} video
 * @param {ParentNode} scope  element containing the .seek-btn buttons
 */
function setupSeekControls(video, scope) {
  const backBtn = scope.querySelector("#resilient-seek-back");
  const forwardBtn = scope.querySelector("#resilient-seek-forward");
  if (!backBtn || !forwardBtn) return;

  const seekBy = delta => {
    const target = clampSeekTime(video.currentTime, delta, video.duration);
    if (target === null) return;
    video.currentTime = target;
  };

  backBtn.addEventListener("click", () => {
    seekBy(-SEEK_STEP_SECONDS);
    backBtn.blur();
  });
  forwardBtn.addEventListener("click", () => {
    seekBy(SEEK_STEP_SECONDS);
    forwardBtn.blur();
  });
}

function setupResilientVideoPlayer() {
  const video = document.getElementById("resilientVideo");
  if (!video) return;
  const wrapper = video.closest(".video-wrapper");
  setupAutoLetterboxFit(video);
  setupCustomVideoFullscreen({
    wrapper,
    button: document.getElementById("resilient-fullscreen"),
    toolbar: wrapper.querySelectorAll(".video-toolbar"),
  });
  setupSeekControls(video, wrapper);

  const videoUrl = video.src.split("?")[0];
  const player = superviseMedia(video, () => videoUrl);
  setupAudioBoost(video, wrapper.querySelectorAll(".boost-btn"), () => videoUrl);

  // On the page of a public link this is the `/@public/<token>/` URL, whose
  // handler answers the resume requests without a login.
  const resumeUrl = new URL(videoUrl).pathname;
  const saver = trackResumePosition(video, player, () => resumeUrl);
  saver.restore();
  video.addEventListener("ended", saver.clear);
}

/**
 * Keeps a media element playing through network failures. The video, audio and
 * playlist players all rely on this one state machine.
 * @param {HTMLMediaElement} media
 * @param {() => string} getUrl  URL of the current media, without a query
 * @param {() => boolean} [onUnplayable]  called when the file itself cannot be
 *   played; returns true when it has dealt with that
 * @returns {{load: () => void, recovering: () => boolean, startAt: (position: number) => void}}
 */
function superviseMedia(media, getUrl, onUnplayable = () => false) {
  // Reconnection budget — server-supplied (CLI/env/YAML), with safe fallbacks.
  // maxRetry: -1 = unlimited, 0 = disabled, N>0 = capped.
  const maxRetry = Number.isInteger(AppState.data.resilient_player_max_retry)
    ? AppState.data.resilient_player_max_retry : 30;
  const reconnectIntervalMs = Math.max(1,
    AppState.data.resilient_player_reconnect_interval ?? 10) * 1000;

  let retryCount      = 0;
  let retryTimeout    = null;
  // Where playback is, or is to go on from: the user's own seeks included,
  // whether or not the data for them ever arrived
  let savedPosition   = 0;
  let wasPlaying      = false;
  let isRecovering    = false;
  // Whether playback is to go on once the stream is back. wasPlaying cannot
  // tell: reloading the element pauses it.
  let autoplayIntent  = false;
  // UA-initiated pause while tab hidden (screen-off) — must not erase play intent
  let autoPaused      = false;
  let pausedByKey     = false;
  // load() was called, and the pause it causes is not the user's
  let loadPending     = false;
  // The retry budget is spent: only the user, or the network, starts it again
  let gaveUp          = false;
  // Cleanup hook for the in-flight recovery attempt's listeners/timers
  let recoveryCleanup = null;
  // What recovery reloads: the URL already loaded, until that proves useless
  // (see recoverPlayback)
  let mediaUrl        = getUrl();
  let freshUrlNext    = false;
  let recoveredAt     = null;  // position the last reload resumed from
  let decodeRetryAt   = null;  // position a decoding error was last retried from
  let lastRefresh     = -Infinity;
  let sourceId        = 0;
  let judging         = false;  // see judgeSource
  // Where a seek which has not completed goes. WebKit forgets it when the
  // request for it fails, and goes on from where it was.
  let seekTarget      = null;
  // The last error whose consequences are over (see isErrorPause)
  let settledError    = null;

  media.preload = "auto";

  media.addEventListener("timeupdate", () => {
    if (isRecovering || media.currentTime <= 0) return;
    savedPosition = media.currentTime;
    const wellPast = position => position !== null &&
      Math.abs(savedPosition - position) >= RECOVERY_PROGRESS_SECONDS;
    if (wellPast(recoveredAt)) recoveredAt = null;
    if (wellPast(decodeRetryAt)) decodeRetryAt = null;
  });
  // `timeupdate` follows a seek only once its data has arrived. If it never
  // does, playback must still go on from where the user asked for.
  const noteSeek = () => {
    if (!loadPending && media.readyState > 0) savedPosition = seekTarget = media.currentTime;
  };
  media.addEventListener("seeking", noteSeek);
  media.addEventListener("seeked", () => { seekTarget = null; });

  // Only a network error leaves the element something to play on from
  const healthy = () => seekTarget === null && !media.seeking && progress.healthy() &&
    media.error?.code !== MediaError.MEDIA_ERR_DECODE;

  // Chrome pauses a playing element as soon as it has failed: not the user's
  // doing, unlike a pause which comes later.
  const isErrorPause = () => Boolean(media.error) && media.error !== settledError;

  // The element says it is playing but the position is not moving: it will
  // not get out of that by itself, so there is nothing to wait for.
  const progress = trackPlaybackProgress(media, () => {
    if (!wasPlaying || judging) return;
    if (!isRecovering) triggerRecovery({ immediate: true });
    // An attempt which is only waiting for its turn has its answer already
    else attemptNow();
  });

  const buffering = trackVideoBuffering(media, () => wasPlaying && !isRecovering,
    () => triggerRecovery({ immediate: true }));

  trackDownloadStall(media, () => wasPlaying && !isRecovering, refreshStream);

  function refreshStream(stalledEnd) {
    if (isRecovering || maxRetry === 0 || Date.now() - lastRefresh < STREAM_REFRESH_COOLDOWN_MS) return;
    lastRefresh = Date.now();
    autoplayIntent = true;
    isRecovering = true;
    clearTimeout(retryTimeout);
    recoverPlayback(stalledEnd);
  }

  media.addEventListener("play", () => {
    wasPlaying = true;
    autoPaused = false;
    loadPending = false;
    if (isRecovering) {
      autoplayIntent = true;
    } else if (gaveUp) {
      gaveUp = false;
      retryCount = 0;
      autoplayIntent = true;
      isRecovering = true;
      showVideoMessage("Reconnecting…");
      recoverPlayback();
    }
  });
  media.addEventListener("pause", () => {
    if (isErrorPause() && !loadPending) {
      // There is one for each error: the next is the user's
      settledError = media.error;
      // The controls go on offering the pause button: with the element paused
      // already, the user had no way to ask for it.
      if (isRecovering && autoplayIntent) media.play().catch(() => {});
      return;
    }
    const byUser = !loadPending && (!document.hidden || pausedByKey);
    autoPaused = document.hidden && !byUser && wasPlaying;
    pausedByKey = loadPending = false;
    wasPlaying = false;
    buffering.reset();
    // Paused while the stream was away: it comes back, and stays paused
    if (isRecovering && byUser) autoplayIntent = false;
  });
  // Reset retryCount only when playback is actually running (not just on play call)
  const playbackRunning = () => {
    wasPlaying = true;
    isRecovering = false;
    autoplayIntent = false; // clear intent — playback confirmed running
    autoPaused = false;
    loadPending = false;
    gaveUp = false;
    retryCount = 0;
    buffering.reset();
    // The browser often resumes by itself while a reconnection is still
    // scheduled. Left armed, that one reloaded the stream which had just come
    // back, and left it paused: the play intent was cleared above.
    clearTimeout(retryTimeout);
    retryTimeout = null;
    cancelRecoveryAttempt();
    clearVideoStatus();
  };
  media.addEventListener("playing", playbackRunning);
  media.addEventListener("ended", buffering.reset);

  // A pause from a headset or the lock screen is the user's, though the page
  // is hidden just as when the browser pauses it by itself.
  try {
    navigator.mediaSession?.setActionHandler("pause", () => {
      pausedByKey = !media.paused;
      media.pause();
    });
    navigator.mediaSession?.setActionHandler("play", () => { media.play().catch(() => {}); });
  } catch {
    // Not every browser knows both actions; the default ones stay in place
  }

  // Safari fires `error` on src reassignment and on user/UA aborts; treating
  // those as "lost connection" causes an infinite reconnect loop.
  media.addEventListener("error", () => {
    const error = media.error;
    setTimeout(() => { settledError = error; }, ERROR_PAUSE_MS);
    // WebKit does not even fire `seeking` when the request fails at once
    if (media.seeking) noteSeek();
    if (isRecovering) return;
    const code = error?.code;
    if (!code || code === MediaError.MEDIA_ERR_ABORTED) return;
    if (code === MediaError.MEDIA_ERR_DECODE ||
        code === MediaError.MEDIA_ERR_SRC_NOT_SUPPORTED) {
      judgeSource(code);
      return;
    }
    triggerRecovery();
  });

  /**
   * An error which blames the file. A decoder may die under a good one (a GPU
   * reset, a tab put to sleep), and an element which fails before it knows the
   * media reports "not supported" for a server which is away too.
   */
  function judgeSource(code) {
    if (code === MediaError.MEDIA_ERR_DECODE && savedPosition > 0 && decodeRetryAt === null) {
      decodeRetryAt = savedPosition;
      triggerRecovery({ force: true, immediate: true });
      return;
    }
    const judged = sourceId;
    judging = true;
    const probe = new AbortController();
    const limit = setTimeout(() => probe.abort(), PROBE_LIMIT_MS);
    isMediaServerReachable(getUrl(), probe.signal).then(reachable => {
      clearTimeout(limit);
      if (judged !== sourceId) return;
      judging = false;
      if (isRecovering || !media.error) return;
      if (reachable) unplayable();
      else triggerRecovery();
    });
  }

  /** Has the controls offer the play button, once nothing else will play. */
  function stopElement() {
    if (media.paused) return;
    loadPending = true;
    media.pause();
  }

  function unplayable() {
    wasPlaying = false;
    autoplayIntent = false;
    // Another part of the file may still play: the user can move there
    gaveUp = media.error?.code === MediaError.MEDIA_ERR_DECODE;
    buffering.reset();
    stopElement();
    if (!onUnplayable()) showVideoMessage("Playback error: media cannot be decoded.");
  }

  window.addEventListener("online", () => {
    // An interface change isn't a media failure. Let a buffering video
    // continue unless we're already recovering from a failure.
    if (!isRecovering && !media.error && !media.paused &&
        (media.readyState < 3 || media.seeking)) return;
    if (autoplayIntent || wasPlaying || isRecovering) {
      const forceRecovery = autoplayIntent || isRecovering;
      if (!forceRecovery && healthy()) return;
      if (!isRecovering) autoplayIntent = autoplayIntent || wasPlaying;
      retryCount = 0;
      // Force-restart even if a recovery cycle is already in progress:
      // the previous attempts all failed due to no connectivity.
      clearTimeout(retryTimeout);
      cancelRecoveryAttempt();
      triggerRecovery({ force: forceRecovery, immediate: forceRecovery });
    }
  });

  // D: recover when tab becomes visible again after being hidden (screen-off, tab switch).
  // autoPaused covers UA-initiated pauses that already cleared wasPlaying.
  document.addEventListener("visibilitychange", () => {
    if (document.hidden) return;
    // The timers of a hidden page are throttled: do not wait for one now
    if (isRecovering) { attemptNow(); return; }
    if (!(wasPlaying || autoPaused)) return;
    autoPaused = false;
    if (media.readyState >= 3 && media.paused && !media.ended) {
      // Stream still healthy — a plain play() is enough
      media.play().catch(err => {
        if (err?.name === "NotAllowedError") return;
        autoplayIntent = true;
        retryCount = 0;
        triggerRecovery();
      });
    } else if (media.paused) {
      autoplayIntent = true;
      retryCount = 0;
      triggerRecovery();
    }
  });

  function cancelRecoveryAttempt() {
    if (recoveryCleanup) { recoveryCleanup(); recoveryCleanup = null; }
  }

  function attemptNow() {
    if (recoveryCleanup) return;
    clearTimeout(retryTimeout);
    recoverPlayback();
  }

  function triggerRecovery(options = {}) {
    const force = options.force === true;
    const immediate = options.immediate === true;
    if (isRecovering && !force) return;
    // Healthy-state guard: a spurious error fired while playback is fine
    // (e.g. Safari aborting an already-superseded range request) must not
    // tear down a perfectly working stream. "Fine" means the position moves:
    // readyState and paused alone keep saying so in Firefox after a network
    // error has frozen playback at the end of the buffer.
    if (!force && healthy()) return;
    // Only the first trigger reads the intent: once recovery runs, it follows
    // what the user does with the controls.
    if (!isRecovering && !autoplayIntent) autoplayIntent = wasPlaying;
    // Playback died where the last reload had resumed it: the URL reloaded
    // then is not worth reloading again.
    if (!isRecovering && recoveredAt !== null) {
      if (Math.abs(savedPosition - recoveredAt) < RECOVERY_PROGRESS_SECONDS) freshUrlNext = true;
      recoveredAt = null;
    }
    buffering.clearMessage();
    clearTimeout(retryTimeout);
    isRecovering = true;
    retryCount++;
    if (maxRetry === 0 || (maxRetry > 0 && retryCount > maxRetry)) {
      isRecovering = false;
      gaveUp = true;
      showVideoMessage(`Playback failed after ${retryCount - 1} retries. Press play to try again.`);
      stopElement();
      return;
    }
    gaveUp = false;
    const label = maxRetry > 0 ? `${retryCount}/${maxRetry}` : `${retryCount}`;
    showVideoMessage(`Reconnecting… (attempt ${label})`);
    retryTimeout = setTimeout(recoverPlayback, immediate ? 0 : reconnectIntervalMs);
  }

  // One reconnection attempt. It first asks the server whether it is there,
  // and reloads the player only if it answers: while it does not, a reload
  // cannot succeed and would only throw away what the player still holds —
  // its buffer, and the browser's own retries, which resume the stream without
  // any help as soon as the server is back.
  //
  // The reload reuses the URL already loaded, so that the browser can serve
  // again from its cache what it had downloaded. A unique URL starts from
  // nothing, which made every seek back after a recovery download the data a
  // second time. It remains the fallback for when the server answers and the
  // URL already loaded still does not play (freshUrlNext).
  function recoverPlayback(refreshFrom = null, probesLeft = 1) {
    // Playback came back by itself while this attempt was scheduled, with a
    // `playing` event or, when it had never really stopped, without one
    if (!isRecovering) return;
    const refresh = refreshFrom !== null;
    if (!refresh && healthy()) { playbackRunning(); return; }
    // What was left in the buffer has played on since, or the user has moved
    // an element too broken to report it. Zero is an element being reloaded.
    if (seekTarget !== null) savedPosition = seekTarget;
    else if (media.currentTime > 0) savedPosition = media.currentTime;
    // Detach any listeners/timers left over from a previous attempt
    cancelRecoveryAttempt();

    let settleTimer  = null;
    let attemptTimer = null;
    let attemptLimit = 0;
    let reloaded     = false;
    let resumed      = false;
    // Set once the attempt has ended, or was dropped for whatever came next.
    // What it had started may still report: play() rejects when the next
    // attempt reloads the player, and that is not a failure of the next one.
    let over         = false;
    const probe = new AbortController();

    const cleanup = () => {
      over = true;
      probe.abort();
      media.removeEventListener("loadedmetadata", resume);
      media.removeEventListener("canplay", resume);
      media.removeEventListener("progress", armAttemptTimer);
      media.removeEventListener("error",   onError);
      clearTimeout(settleTimer);
      clearTimeout(attemptTimer);
    };

    const leave = () => {
      autoplayIntent = false;
      succeed();
    };

    const fail = (immediate = false) => {
      if (over) return;
      if (refresh && !reloaded && !media.error && (media.paused || healthy())) {
        if (immediate && probesLeft > 0 && !media.paused) {
          cleanup();
          recoveryCleanup = null;
          recoverPlayback(refreshFrom, probesLeft - 1);
        } else {
          leave();
        }
        return;
      }
      cleanup();
      recoveryCleanup = null;
      // It is the file after all: the same error, on a stream just reloaded
      if (reloaded && decodeRetryAt !== null && media.error?.code === MediaError.MEDIA_ERR_DECODE) {
        isRecovering = false;
        unplayable();
        return;
      }
      // The server was there and the reload still failed
      if (reloaded) freshUrlNext = true;
      triggerRecovery({ force: true, immediate: immediate === true });
    };

    const succeed = () => {
      if (over) return;
      cleanup();
      recoveryCleanup = null;
      isRecovering = false;
      loadPending = false;
      hideVideoMessage();
    };

    // A dead tunnel may leave a request pending without an error event, so an
    // attempt which gets nothing is given up. One which receives data is not:
    // on a slow link the header of a long film alone takes longer than this.
    const armAttemptTimer = () => {
      clearTimeout(attemptTimer);
      attemptTimer = setTimeout(() => fail(true), attemptLimit);
    };
    const limitAttempt = ms => { attemptLimit = ms; armAttemptTimer(); };

    const reload = () => {
      if (refresh) {
        if (!media.error && (media.paused ||
            bufferedEndFrom(media, media.currentTime) > refreshFrom + BUFFER_RANGE_TOLERANCE)) {
          leave();
          return;
        }
        savedPosition = seekTarget ?? media.currentTime;
        showVideoMessage("Reconnecting…");
      }
      reloaded = true;
      if (freshUrlNext) {
        freshUrlNext = false;
        mediaUrl = getUrl() + "?t=" + Date.now();
      }
      buffering.reset();
      loadPending = true;
      seekTarget = null;
      media.src = mediaUrl;
      media.load();
      media.addEventListener("loadedmetadata", resume);
      media.addEventListener("canplay", resume);
      media.addEventListener("progress", armAttemptTimer);
      // Settle window: Safari emits a transient `error` while swapping `src`.
      // Arming the recovery error listener immediately would re-trigger recovery on
      // that ghost event and ping-pong forever. Wait 1s before listening; if a real
      // error already landed inside the window (the server went away again right
      // after answering), media.error is set — treat the attempt as failed instead
      // of waiting for an event that will never fire again.
      settleTimer = setTimeout(() => {
        if (media.error) { fail(); return; }
        media.addEventListener("error", onError);
      }, 1000);
      // The server has just answered: the reload gets a full interval of its own
      limitAttempt(Math.max(reconnectIntervalMs, RELOAD_IDLE_LIMIT_MS));
    };

    // The stream is back. Seeking as soon as the media is known, without
    // waiting for the start of the file to become playable, spares downloading
    // that. Whether playback starts is up to play() from here: the position
    // asked for may take its time to arrive.
    const resume = () => {
      if (resumed) return;
      resumed = true;
      loadPending = false;
      clearTimeout(settleTimer);
      media.addEventListener("error", onError);
      limitAttempt(SEEK_IDLE_LIMIT_MS);
      recoveredAt = savedPosition;
      if (savedPosition > 0) seekLoadedMedia(media, savedPosition);
      if (!autoplayIntent) { succeed(); return; }
      // autoplayIntent cleared by the "playing" event listener on success
      media.play().then(succeed, err => {
        if (over) return;
        if (media.error || !media.paused) { fail(); return; }
        // Paused again meanwhile, or not allowed to start without a click:
        // the stream itself is fine
        leave();
        if (err?.name === "NotAllowedError") showVideoMessage("Press play to continue.", 5000);
      });
    };
    const onError = () => fail();

    // Stays set until the attempt has ended, for whatever replaces it to drop it
    recoveryCleanup = cleanup;
    limitAttempt(refresh ? PROBE_LIMIT_MS : Math.max(reconnectIntervalMs, PROBE_LIMIT_MS));
    isMediaServerReachable(getUrl(), probe.signal).then(reachable => {
      if (over) return;
      if (reachable) reload();
      else fail();
    });
  }

  return {
    /** Loads the URL getUrl() now returns, forgetting all about the one before. */
    load() {
      sourceId++;
      cancelRecoveryAttempt();
      clearTimeout(retryTimeout);
      buffering.reset();
      isRecovering = autoplayIntent = autoPaused = gaveUp = freshUrlNext = judging = false;
      savedPosition = retryCount = 0;
      recoveredAt = decodeRetryAt = seekTarget = null;
      lastRefresh = -Infinity;
      hideVideoMessage();
      // No cache-buster here. A track change is an ordinary navigation, and a
      // unique URL means the browser can never reuse what it already has: going
      // back one track, or round again in shuffle, re-downloaded the whole file
      // every time. Measured in Chromium over the real page: 4.47MB per
      // revisited track, zero cache hits.
      mediaUrl = getUrl();
      loadPending = true;
      media.src = mediaUrl;
      media.load();
    },
    recovering: () => isRecovering,
    /** Where a recovery goes if it comes before playback has got anywhere. */
    startAt(position) { if (savedPosition === 0) savedPosition = position; },
  };
}

/** Where each media element was last sent by the page, not by the user. */
const ownSeeks = new WeakMap();

/**
 * Seeks a media element which has just loaded. Safari on iOS may drop a seek
 * made before it has data, so it is repeated if playback is still at the start
 * when the element could play.
 * @param {HTMLMediaElement} media
 * @param {number} position
 */
function seekLoadedMedia(media, position) {
  ownSeeks.set(media, position);
  media.currentTime = position;
  if (media.readyState >= 3) return;
  const source = media.src;
  media.addEventListener("canplay", () => {
    if (media.src === source && media.currentTime < 1 && position >= 1) media.currentTime = position;
  }, { once: true });
}

// How often the position of a playing media element is looked at
const PROGRESS_SAMPLE_MS = 1000;
// A position which has not moved for this long is not "playing" any more
const PLAYBACK_STALL_MS = 4000;
// ...and for this long is frozen: nothing but a reload gets it going again
const PLAYBACK_FROZEN_MS = 8000;
// An element which has reported an error gets far less: its stream is gone,
// and it was only playing what was left in the buffer
const PLAYBACK_FAILED_MS = 2000;
// Playback which gets this far from where a reload resumed it was really back
const RECOVERY_PROGRESS_SECONDS = 5;
const BUFFER_RANGE_TOLERANCE = 0.05;
const DOWNLOAD_STALL_MS = 6000;
const DOWNLOAD_STALL_MAX_AHEAD_SECONDS = 20;
const STREAM_REFRESH_COOLDOWN_MS = 60000;
const PROBE_LIMIT_MS = 5000;
// For how long a reload, and then its seek, may go without receiving anything
const RELOAD_IDLE_LIMIT_MS = 10000;
const SEEK_IDLE_LIMIT_MS = 30000;
// For how long playback short of data may go without receiving any
const BUFFERING_IDLE_MS = 30000;
const BUFFERING_TOTAL_MS = 45000;
// ...when it is to start from there, which nothing has tried again yet
const STARTING_IDLE_MS = 12000;
// How long after an error the pause it causes may come
const ERROR_PAUSE_MS = 100;
const MEDIA_NETWORK_LOADING = 2;

/**
 * Follows the position of a media element to tell a stream which plays from
 * one which only says so. After a network error Firefox stops at the end of
 * the buffer with readyState still HAVE_ENOUGH_DATA and `paused` false, so the
 * element's own state cannot be trusted to mean that playback is running.
 * @param {HTMLMediaElement} media
 * @param {() => void} onFrozen  called once each time playback freezes
 * @returns {{healthy: () => boolean, frozen: () => boolean, stop: () => void}}
 */
function trackPlaybackProgress(media, onFrozen) {
  const claimsToPlay = () => media.readyState >= 3 && !media.paused && !media.ended;

  let lastTime = media.currentTime;
  let lastTick = Date.now();
  // For how long the element has claimed to play with the position not moving.
  // Time spent short of data does not count: that is buffering, which the
  // buffer watchdog judges with far more patience.
  let stuckMs  = 0;
  let frozen   = false;
  const frozenAfter = () => media.error ? PLAYBACK_FAILED_MS : PLAYBACK_FROZEN_MS;

  const timer = setInterval(() => {
    const now = Date.now();
    // Only the time the page was running counts. After the machine has slept,
    // or a throttled timer has skipped, the clock is far ahead of a position
    // which had no chance to move.
    const elapsed = Math.min(now - lastTick, 2 * PROGRESS_SAMPLE_MS);
    lastTick = now;
    // A hidden page is left alone: browsers suspend media there in ways which
    // `paused` does not always tell, and a reload would not change that.
    const shouldMove = claimsToPlay() && !media.seeking && media.playbackRate !== 0 &&
      !document.hidden;
    stuckMs = shouldMove && media.currentTime === lastTime ? stuckMs + elapsed : 0;
    lastTime = media.currentTime;
    const wasFrozen = frozen;
    frozen = stuckMs >= frozenAfter();
    if (frozen && !wasFrozen) onFrozen();
  }, PROGRESS_SAMPLE_MS);

  return {
    healthy: () => claimsToPlay() && stuckMs < Math.min(PLAYBACK_STALL_MS, frozenAfter()),
    frozen: () => claimsToPlay() && frozen,
    stop: () => clearInterval(timer),
  };
}

/**
 * Watches an unpaused video that has run out of data, independently of
 * stalled/waiting events: those do not say whether the request has failed.
 * One waiting for the start of a file, or for a seek to complete, is given
 * less: it has no buffer to have tried another connection under.
 */
function trackVideoBuffering(video, shouldWatch, onTimeout) {
  let lastTick = Date.now();
  let lastPosition = video.currentTime;
  let bufferedEnd = 0;
  let idleMs = 0;
  let totalMs = 0;
  let timedOut = false;
  let showing = false;
  let received = false;

  // Data which is not playable yet does not show in `buffered`
  video.addEventListener("progress", () => { received = true; });

  function clearMessage() {
    if (showing) hideVideoMessage();
    showing = false;
  }

  function reset() {
    bufferedEnd = idleMs = totalMs = 0;
    timedOut = false;
    clearMessage();
  }

  setInterval(() => {
    const now = Date.now();
    // Don't count suspended/throttled time as time spent stalled.
    const elapsed = Math.max(0, Math.min(now - lastTick, 2 * PROGRESS_SAMPLE_MS));
    lastTick = now;
    const position = video.currentTime;
    const moved = position !== lastPosition;
    lastPosition = position;
    if (!shouldWatch() || video.error || video.paused || video.ended ||
        document.hidden || video.playbackRate === 0 || moved ||
        // WebKit keeps the readyState of before while it seeks
        (video.readyState >= 3 && !video.seeking)) {
      reset();
      return;
    }
    if (timedOut) return;

    const end = bufferedEndFrom(video, position);
    if (!showing) {
      bufferedEnd = end;
      showing = true;
      showVideoMessage("Buffering…");
    }
    const starting = video.seeking || video.readyState === 0;
    // The header of a long film can take its time, as long as it is arriving
    if (video.readyState > 0) totalMs += elapsed;
    if (end > bufferedEnd + BUFFER_RANGE_TOLERANCE || (starting && received)) {
      bufferedEnd = Math.max(bufferedEnd, end);
      idleMs = 0;
    } else {
      idleMs += elapsed;
    }
    received = false;
    if (idleMs >= (starting ? STARTING_IDLE_MS : BUFFERING_IDLE_MS) ||
        totalMs >= BUFFERING_TOTAL_MS) {
      timedOut = true;
      clearMessage();
      onTimeout();
    }
  }, PROGRESS_SAMPLE_MS);

  return { reset, clearMessage };
}

/**
 * Where the data buffered from a position ends. A range buffered after a gap
 * cannot advance playback from there.
 * @param {HTMLMediaElement} media
 * @param {number} position
 * @returns {number}
 */
function bufferedEndFrom(media, position) {
  const ranges = media.buffered;
  for (let i = 0; i < ranges.length; i++) {
    if (ranges.start(i) > position + BUFFER_RANGE_TOLERANCE) break;
    if (ranges.end(i) > position) return ranges.end(i);
  }
  return position;
}

/**
 * Watches the download under a video which still plays from its buffer. The
 * browser asking for data (NETWORK_LOADING) with none arriving for
 * DOWNLOAD_STALL_MS means a stuck connection, which the browser waits on until
 * the buffer has run out. Some mobile networks leave long-lived connections in
 * that state. Reported once per stall, while the buffer ahead is short enough
 * for the browser to be fetching in any case.
 * @param {HTMLVideoElement} video
 * @param {() => boolean} shouldWatch
 * @param {(bufferedEnd: number) => void} onStall
 */
function trackDownloadStall(video, shouldWatch, onStall) {
  let lastTick = Date.now();
  let bufferedEnd = 0;
  let stuckMs = 0;
  let reported = false;

  setInterval(() => {
    const now = Date.now();
    const elapsed = Math.max(0, Math.min(now - lastTick, 2 * PROGRESS_SAMPLE_MS));
    lastTick = now;
    const position = video.currentTime;
    const end = bufferedEndFrom(video, position);
    if (!shouldWatch() || video.error || video.paused || video.ended || video.seeking ||
        document.hidden || video.playbackRate === 0 || video.readyState < 3 ||
        video.networkState !== MEDIA_NETWORK_LOADING ||
        end >= video.duration - BUFFER_RANGE_TOLERANCE ||
        Math.abs(end - bufferedEnd) > BUFFER_RANGE_TOLERANCE) {
      bufferedEnd = end;
      stuckMs = 0;
      reported = false;
      return;
    }
    stuckMs += elapsed;
    if (!reported && stuckMs >= DOWNLOAD_STALL_MS &&
        end - position < DOWNLOAD_STALL_MAX_AHEAD_SECONDS) {
      reported = true;
      onStall(end);
    }
  }, PROGRESS_SAMPLE_MS);
}

/**
 * Asks the server for the headers of a media file, past the HTTP cache, to
 * tell an outage from a stream which needs to be reloaded.
 * @param {string} url
 * @param {AbortSignal} signal
 * @returns {Promise<boolean>} false while the server cannot be reached, or a
 *   proxy in front of it answers in its place (5xx)
 */
function isMediaServerReachable(url, signal) {
  return fetch(url, { method: "HEAD", cache: "no-store", signal })
    .then(res => res.status < 500, () => false);
}

let videoMessageTimer = null;

/**
 * Shows a message over the player.
 * @param {string} message
 * @param {number} [duration]  milliseconds, for one which goes away by itself
 */
function showVideoMessage(message, duration = 0) {
  let el = document.getElementById("video-retry-message");
  if (!el) {
    el = document.createElement("div");
    el.id        = "video-retry-message";
    el.className = "video-message";
    el.setAttribute("role", "status");
  }
  clearTimeout(videoMessageTimer);
  videoMessageTimer = duration > 0 ? setTimeout(hideVideoMessage, duration) : null;
  el.textContent = message;
  placeVideoMessage(el);
  show(el);
}

/** Only what is inside the fullscreen element is on screen, and on top. */
function placeVideoMessage(el = document.getElementById("video-retry-message")) {
  if (!el) return;
  const fullscreen = getFullscreenElement();
  const host = fullscreen?.classList.contains("custom-fit-fullscreen") ? fullscreen : document.body;
  if (el.parentNode !== host) host.appendChild(el);
}

function hideVideoMessage() {
  clearTimeout(videoMessageTimer);
  videoMessageTimer = null;
  const el = document.getElementById("video-retry-message");
  if (el) hide(el);
}

/** Playback runs: what was said about it is over, a timed notice is not. */
function clearVideoStatus() {
  if (videoMessageTimer === null) hideVideoMessage();
}

// ═══════════════════════════════════════════════════════════════
// SECTION 18: RESILIENT AUDIO PLAYER
// ═══════════════════════════════════════════════════════════════

function setupResilientAudioPlayer() {
  const audio = document.getElementById("resilientAudio");
  if (!audio) return;
  const audioUrl = audio.src.split("?")[0];
  const player = superviseMedia(audio, () => audioUrl);
  const resumeUrl = new URL(audioUrl).pathname;
  const saver = trackResumePosition(audio, player, () => resumeUrl);
  saver.restore();
  audio.addEventListener("ended", saver.clear);
}

// ═══════════════════════════════════════════════════════════════
// SECTION 19: PLAYBACK RESUME & AUDIO BOOST
// ═══════════════════════════════════════════════════════════════

/**
 * Saves where a media element is on the server, and restores it.
 * @param {HTMLMediaElement} media
 * @param {{recovering: () => boolean, startAt: (position: number) => void}} player
 * @param {() => string} getUrl  URL the `?resume-*` requests go to
 * @param {object} [hooks]
 * @param {() => boolean} [hooks.canSave]
 * @param {() => void}    [hooks.onSave]
 */
function trackResumePosition(media, player, getUrl, { canSave = () => true, onSave = () => {} } = {}) {
  const enabled = AppState.data.playback_resume_enabled === true;
  // Nothing is sent again for a position the server already has
  let lastSaved = "";
  let inFlight = Promise.resolve();
  // Set until the server has told the position saved for the current media:
  // saving before that would replace it with the start of the file
  let restoring = null;
  const keyOf = position => `${getUrl()}@${position}`;

  const save = (leaving = false) => {
    const position = media.currentTime;
    if (!enabled || !(position > 0) || media.ended || player.recovering() || !canSave()) return;
    if (restoring?.isCurrent()) return;
    const key = keyOf(position);
    if (key === lastSaved) return;
    lastSaved = key;
    onSave();
    const url = getUrl();
    if (leaving) {
      sendResumeBeacon(url, position, media.duration);
      announceResumePosition(url, position);
      return;
    }
    inFlight = saveResumePosition(url, position, media.duration).then(saved => {
      if (saved) announceResumePosition(url, position);
      else if (lastSaved === key) lastSaved = "";
    });
  };

  if (enabled) {
    setInterval(save, 5000);
    media.addEventListener("pause", () => save());
    // Not `beforeunload`: it also fires for a download, which leaves the page
    // where it is, and mobile browsers skip it when they discard a page.
    window.addEventListener("pagehide", () => save(true));
    document.addEventListener("visibilitychange", () => { if (document.hidden) save(true); });
  }

  return {
    /** Saves the position now, before another media takes the element. */
    save: () => save(),
    /** Forgets the saved position, after any save still on its way. */
    clear() {
      if (!enabled) return;
      const url = getUrl();
      inFlight.then(() => clearResumePosition(url)).then(cleared => {
        if (cleared) announceResumePosition(url, null);
      });
    },
    /** @param {() => boolean} [isCurrent] false once another media was loaded */
    restore(isCurrent = () => true) {
      if (!enabled) return;
      // Nothing seeks before the saved position is applied except the user, and
      // a position the user has picked is not to be replaced by the saved one.
      let userSeeked = false;
      const url = getUrl();
      const waiting = restoring = { isCurrent };
      const settle = () => { if (restoring === waiting) restoring = null; };
      const onSeeking = () => {
        // A reconnection seeks too, back to where it had got
        if (Math.abs(ownSeeks.get(media) - media.currentTime) < 0.1) return;
        media.removeEventListener("seeking", onSeeking);
        userSeeked = true;
        settle();
      };
      media.addEventListener("seeking", onSeeking);

      const ask = () => loadResumePosition(url).then(resumeData => {
        if (userSeeked || !isCurrent()) return;
        if (resumeData === undefined) {
          setTimeout(() => { if (!userSeeked && isCurrent()) ask(); }, RESUME_RETRY_MS);
          return;
        }
        settle();
        const position = resumeData ? resumeData.position - RESUME_REWIND_SECONDS : 0;
        if (!(position > 0)) return;
        player.startAt(position);
        const apply = () => {
          media.removeEventListener("loadedmetadata", apply);
          media.removeEventListener("canplay", apply);
          // If a recovery cycle started meanwhile, it owns the seek position
          if (userSeeked || player.recovering() || !isCurrent()) return;
          lastSaved = keyOf(position);
          seekLoadedMedia(media, position);
          showVideoMessage(`Resumed from ${formatTime(position)}`, 2000);
        };
        // The reply can arrive after the media has loaded. Waiting for the next
        // such event then applied the saved position on the user's first seek
        // instead, throwing playback back to it.
        if (media.readyState >= 1) apply();
        else {
          media.addEventListener("loadedmetadata", apply);
          media.addEventListener("canplay", apply);
        }
      });
      ask();
    },
  };
}

// How far before the saved position playback resumes
const RESUME_REWIND_SECONDS = 10;
// How long after a failed request the saved position is asked for again
const RESUME_RETRY_MS = 3000;

/**
 * Wires the volume boost buttons of a player. The gain is remembered per file.
 * @param {HTMLMediaElement} media
 * @param {Iterable<HTMLElement>} buttons
 * @param {() => string} getUrl  URL of the current media
 * @returns {() => void} applies the gain saved for the current media
 */
function setupAudioBoost(media, buttons, getUrl) {
  let audioCtx = null;
  let gainNode = null;
  let gain     = 1;

  // One key for a file, opened by itself, in a playlist or by a public link
  const storageKey = () => "sdufs_boost:" +
    new URL(getUrl()).pathname.replace(/\/@public\/[^/]+\//, "/");

  const apply = () => {
    // Routing the element through Web Audio cannot be undone: not for nothing
    if (!audioCtx && gain !== 1) {
      audioCtx = new (window.AudioContext || window.webkitAudioContext)();
      const src  = audioCtx.createMediaElementSource(media);
      gainNode   = audioCtx.createGain();
      const comp = audioCtx.createDynamicsCompressor();
      comp.threshold.value = -6; comp.knee.value = 3; comp.ratio.value = 4;
      comp.attack.value = 0.005; comp.release.value = 0.1;
      src.connect(gainNode); gainNode.connect(comp); comp.connect(audioCtx.destination);
    }
    if (!audioCtx) return;
    gainNode.gain.value = gain;
    // Created without a user gesture, or interrupted by a phone call, the
    // context is not running, and the player is silent until it is.
    if (audioCtx.state !== "running") audioCtx.resume().catch(() => {});
  };

  const sync = () => {
    gain = parseFloat(storageGet(localStorage, storageKey())) || 1;
    buttons.forEach(btn => btn.classList.toggle("active", parseFloat(btn.dataset.gain) === gain));
    // An AudioContext needs a user gesture: a first one is made on `play`
    if (audioCtx) apply();
  };

  buttons.forEach(btn => btn.addEventListener("click", () => {
    storageSet(localStorage, storageKey(), btn.dataset.gain);
    sync();
    apply();
  }));
  media.addEventListener("play", apply);
  document.addEventListener("visibilitychange", () => {
    if (!document.hidden && audioCtx && !media.paused) apply();
  });

  sync();
  return sync;
}

// ── Resume API ───────────────────────────────────────────────

function resumeSaveUrl(videoPath, position, duration) {
  const url = `${videoPath}?resume-save=${position}`;
  return Number.isFinite(duration) ? `${url}&duration=${duration}` : url;
}

async function persistResumePosition(videoPath, position, duration) {
  const res = await fetch(resumeSaveUrl(videoPath, position, duration), { method: "GET" });
  await assertResOK(res);
}

/** @returns {Promise<boolean>} whether the server has the position */
async function saveResumePosition(videoPath, position, duration) {
  try {
    await persistResumePosition(videoPath, position, duration);
    return true;
  } catch {
    return false;
  }
}

/**
 * @returns {Promise<{position: number}|null|undefined>} null when the server
 *   has none, undefined when it could not be asked
 */
async function loadResumePosition(videoPath) {
  try {
    const res = await fetch(`${videoPath}?resume-get`);
    if (res.ok) return await res.json();
    return res.status < 500 ? null : undefined;
  } catch {
    return undefined;
  }
}

/** @returns {Promise<boolean>} whether the server has forgotten the position */
async function clearResumePosition(videoPath) {
  try {
    return (await fetch(`${videoPath}?resume-clear`, { method: "GET" })).ok;
  } catch {
    return false;
  }
}

// Unload-safe resume save. sendBeacon issues a POST, which the server's
// @public handler rejects (GET/HEAD only) — use a keepalive GET instead.
function sendResumeBeacon(videoPath, position, duration) {
  try {
    fetch(resumeSaveUrl(videoPath, position, duration), { method: "GET", keepalive: true })
      .catch(() => {});
  } catch {}
}

async function resetSelectedResume() {
  const d = AppState.data;
  const selectedItems = Array.from(AppState.selection)
    .map(i => d.paths[i])
    .filter(Boolean);
  if (!selectedItems.length || !d.playback_resume_enabled) return;

  const resetButton = UI.selBtnResumeReset;
  const wasDisabled = resetButton.disabled;

  resetButton.disabled = true;
  resetButton.setAttribute("aria-busy", "true");

  try {
    const mediaPaths = await collectSelectedMediaPaths(selectedItems);
    if (!mediaPaths.length) {
      alert("No media files found in the selected items");
      return;
    }

    for (const pathName of mediaPaths) {
      await persistResumePosition(buildMediaUrl(pathName), 0);
    }

    Array.from(AppState.selection).forEach(index => {
      if (isMediaItem(d.paths[index])) {
        setRowResumeValue(index, 0);
      }
    });
  } catch (err) {
    alert(`Failed to reset resume, ${err.message}`);
  } finally {
    resetButton.disabled = wasDisabled;
    resetButton.removeAttribute("aria-busy");
  }
}

// ═══════════════════════════════════════════════════════════════
// SECTION 20: BREADCRUMB
// ═══════════════════════════════════════════════════════════════

/**
 * Renders the path of the page, each folder above it a link.
 * @param {string} href        path of the page below the root, e.g. "/a/b"
 * @param {string} uri_prefix  URL of the root, ending with a slash. On the
 *   page of a public link the root is the shared folder, the only one its
 *   token opens. Empty when there is no folder to go to: a file shared alone.
 */
function addBreadcrumb(href, uri_prefix) {
  const $bc = UI.breadcrumb;
  let parts = href === "/" ? [""] : href.split("/");
  const len = parts.length;
  let path  = uri_prefix;

  for (let i = 0; i < len; i++) {
    const name = parts[i];
    if (i > 0) {
      if (!path.endsWith("/")) path += "/";
      path += encodeURIComponent(name);
    }
    const encoded = encodedStr(name);
    if (i === 0) {
      $bc.insertAdjacentHTML("beforeend",
        `<a ${uri_prefix ? `href="${encodedStr(path)}" ` : ""}title="Root"><svg width="16" height="16" viewBox="0 0 16 16"><path d="M6.5 14.5v-3.505c0-.245.25-.495.5-.495h2c.25 0 .5.25.5.5v3.5a.5.5 0 0 0 .5.5h4a.5.5 0 0 0 .5-.5v-7a.5.5 0 0 0-.146-.354L13 5.793V2.5a.5.5 0 0 0-.5-.5h-1a.5.5 0 0 0-.5.5v1.293L8.354 1.146a.5.5 0 0 0-.708 0l-6 6A.5.5 0 0 0 1.5 7.5v7a.5.5 0 0 0 .5.5h4a.5.5 0 0 0 .5-.5z"/></svg></a>`);
    } else if (i === len - 1) {
      $bc.insertAdjacentHTML("beforeend", `<b>${encoded}</b>`);
    } else {
      $bc.insertAdjacentHTML("beforeend", `<a href="${encodedStr(path)}">${encoded}</a>`);
    }
    if (i !== len - 1) {
      $bc.insertAdjacentHTML("beforeend", `<span class="separator">/</span>`);
    }
  }
}

// ═══════════════════════════════════════════════════════════════
// SECTION 21: UTILITIES
// ═══════════════════════════════════════════════════════════════

// ── Storage helpers ──────────────────────────────────────────
// Every access is guarded: Safari private browsing and blocked site data make
// the accessor itself throw SecurityError, which would abort player setup.

/**
 * @param {Storage} store
 * @param {string}  key
 * @returns {string|null}
 */
function storageGet(store, key) {
  try { return store.getItem(key); } catch { return null; }
}

/**
 * @param {Storage} store
 * @param {string}  key
 * @param {string}  value
 * @returns {boolean} whether the value was persisted
 */
function storageSet(store, key, value) {
  try { store.setItem(key, value); return true; } catch { return false; }
}

// ── DOM helpers ──────────────────────────────────────────────

const show = (...els) => els.forEach(el => el?.classList.remove("is-hidden"));
const hide = (...els) => els.forEach(el => el?.classList.add("is-hidden"));

// ── URL helpers ──────────────────────────────────────────────

function newUrl(name) {
  let url = baseUrl();
  if (!url.endsWith("/")) url += "/";
  return url + name.split("/").map(encodeURIComponent).join("/");
}

function baseUrl() {
  return location.href.split(/[?#]/)[0];
}

function baseName(url) {
  const name = url.split("/").filter(v => v.length > 0).slice(-1)[0];
  // A URL typed by hand may hold a bare `%`
  try { return decodeURIComponent(name); } catch { return name; }
}

function extName(filename) {
  const i = filename.lastIndexOf(".");
  if (i === -1 || i === 0 || i === filename.length - 1) return "";
  return filename.substring(i).toLowerCase();
}

// ── Formatting helpers ───────────────────────────────────────

function formatMtime(mtime) {
  if (!mtime) return "";
  const d = new Date(mtime);
  return `${d.getFullYear()}-${pad(d.getMonth()+1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function pad(v) { return String(v).padStart(2, "0"); }

function formatDirSize(size) {
  const [num, unit] = formatDirSizeParts(size);
  return `${num} ${unit}`;
}

function formatDirSizeParts(size) {
  const unit = size === 1 ? "item" : "items";
  const num  = size >= MAX_SUBPATHS_COUNT ? `>${MAX_SUBPATHS_COUNT - 1}` : `${size}`;
  return [num, unit];
}

function formatFileSize(size) {
  if (size == null) return [0, "B"];
  if (size === 0)   return [0, "B"];
  const sizes = ["B", "KB", "MB", "GB", "TB", "PB"];
  const i     = Math.min(sizes.length - 1, Math.max(0, Math.floor(Math.log(size) / Math.log(1024))));
  const ratio = i >= 3 ? 100 : 1;
  return [Math.round(size * ratio / Math.pow(1024, i)) / ratio, sizes[i]];
}

function formatDuration(seconds) {
  seconds = Math.ceil(seconds);
  const h = Math.floor(seconds / 3600);
  const m = Math.floor((seconds - h * 3600) / 60);
  const s = seconds - h * 3600 - m * 60;
  return `${pad(h)}:${pad(m)}:${pad(s)}`;
}

function formatPercent(pct) {
  return pct > 10 ? pct.toFixed(1) + "%" : pct.toFixed(2) + "%";
}

function formatTime(seconds) {
  const h = Math.floor(seconds / 3600);
  const m = Math.floor(seconds % 3600 / 60);
  const s = Math.floor(seconds % 60);
  return h > 0 ? `${h}:${pad(m)}:${pad(s)}` : `${m}:${pad(s)}`;
}

function formatResumeHoursMinutes(seconds) {
  const totalSeconds = Math.max(0, Math.floor(seconds));
  const hours = Math.floor(totalSeconds / 3600);
  const minutes = Math.floor((totalSeconds % 3600) / 60);
  const secs = totalSeconds % 60;
  return `${String(hours).padStart(2, "0")}:${String(minutes).padStart(2, "0")}:${String(secs).padStart(2, "0")}`;
}

// ── String helpers ───────────────────────────────────────────

function encodedStr(raw) {
  return raw.replace(/[\u00A0-\u9999<>&"]/g, c => "&#" + c.charCodeAt(0) + ";");
}

/**
 * @param {ArrayBuffer} a
 * @param {ArrayBuffer} b
 * @returns {boolean}
 */
function sameBytes(a, b) {
  if (a.byteLength !== b.byteLength) return false;
  const x = new Uint8Array(a);
  const y = new Uint8Array(b);
  for (let i = 0; i < x.length; i++) {
    if (x[i] !== y[i]) return false;
  }
  return true;
}

function escapeForOnclick(value) {
  // `&` MUST be escaped first. The HTML parser decodes entities inside the
  // attribute before the JS is parsed, so a file named `a&#39;+alert(1)+&#39;.txt`
  // would otherwise close the string literal and execute — stored XSS.
  return value
    .replace(/&/g, "&amp;")
    .replace(/\\/g, "\\\\")
    .replace(/\n/g, "\\n")
    .replace(/\r/g, "\\r")
    .replace(/'/g, "\\'")
    .replace(/"/g, "&quot;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;");
}

// Decode base64 → UTF-8 string (handles Unicode correctly)
function decodeBase64(b64) {
  const bin  = atob(b64);
  const len  = bin.length;
  const bytes = new Uint8Array(len);
  const arr  = new Uint32Array(bytes.buffer, 0, Math.floor(len / 4));
  let i = 0;
  for (; i < arr.length; i++) {
    arr[i] = bin.charCodeAt(i*4) |
             (bin.charCodeAt(i*4+1) << 8) |
             (bin.charCodeAt(i*4+2) << 16) |
             (bin.charCodeAt(i*4+3) << 24);
  }
  for (i = i * 4; i < len; i++) bytes[i] = bin.charCodeAt(i);
  return new TextDecoder().decode(bytes);
}

// ── Network helpers ──────────────────────────────────────────

async function assertResOK(res) {
  if (!(res.status >= 200 && res.status < 300)) {
    throw new Error((await res.text()) || `Invalid status ${res.status}`);
  }
}

function getEncoding(contentType) {
  const charset = contentType?.split(";")[1];
  if (/charset/i.test(charset)) {
    const enc = charset.split("=")[1];
    if (enc) return enc.toLowerCase();
  }
  return "utf-8";
}

// ── Clipboard ────────────────────────────────────────────────

function copyTextToClipboard(btn, text) {
  const showSuccess = () => {
    // Still showing the last copy: its icon is not the one to go back to
    if (!btn || btn.dataset.copied) return;
    btn.dataset.copied = "true";
    const orig  = btn.innerHTML;
    const title = btn.getAttribute("title");
    btn.innerHTML = CHECK_ICON_SUCCESS;
    btn.setAttribute("title", "Copied!");
    setTimeout(() => {
      delete btn.dataset.copied;
      btn.innerHTML = orig;
      if (title) btn.setAttribute("title", title);
      else       btn.removeAttribute("title");
    }, 1500);
  };

  const fallback = () => {
    try {
      const el = document.createElement("input");
      el.value = text;
      document.body.appendChild(el);
      el.select();
      const copied = document.execCommand("copy"); // eslint-disable-line -- fallback for older browsers
      document.body.removeChild(el);
      if (!copied) throw new Error("copy refused");
      showSuccess();
    } catch {
      alert("Clipboard not supported");
    }
  };

  if (!btn) { fallback(); return; }

  if (navigator.clipboard?.writeText) {
    navigator.clipboard.writeText(text).then(showSuccess).catch(fallback);
  } else {
    fallback();
  }
}

// ── SVG icon helper ──────────────────────────────────────────

function getPathSvg(path_type) {
  switch (path_type) {
    case "Dir":        return ICONS.dir;
    case "SymlinkFile": return ICONS.symlinkFile;
    case "SymlinkDir":  return ICONS.symlinkDir;
    default:            return ICONS.file;
  }
}

// ═══════════════════════════════════════════════════════════════
// SECTION 22: PLAYLIST PLAYER
// ═══════════════════════════════════════════════════════════════

async function startPlaylist() {
  const d = AppState.data;
  const selectedItems = Array.from(AppState.selection)
    .map(i => d.paths[i])
    .filter(Boolean);
  if (!selectedItems.length) return;

  const playlistButton = UI.selBtnPlaylist;
  const wasDisabled = playlistButton.disabled;

  playlistButton.disabled = true;
  playlistButton.setAttribute("aria-busy", "true");

  try {
    const mediaPaths = await collectSelectedMediaPaths(selectedItems);
    const playlist = mediaPaths.map(buildPlaylistEntry);

    if (!playlist.length) {
      alert("No media files found in the selected items");
      return;
    }

    storageSet(sessionStorage, PLAYLIST_KEY, JSON.stringify({
      files: playlist,
      currentIndex: 0,
      mode: "sequential",
      resumeOnLoad: false
    }));

    clearSelection();
    window.location.href = playlist[0].url + "?view&playlist";
  } catch (err) {
    alert(`Failed to build playlist, ${err.message}`);
  } finally {
    playlistButton.disabled = wasDisabled;
    playlistButton.removeAttribute("aria-busy");
  }
}

function setupPlaylistPlayer(currentUrl) {
  let plData;
  try {
    plData = JSON.parse(storageGet(sessionStorage, PLAYLIST_KEY));
    if (!plData || !plData.files || !plData.files.length) throw new Error("No data");
  } catch {
    UI.notEditable.insertAdjacentHTML("afterend",
      `<p class="empty-notice">Playlist data not found. Go back and select files.</p>`);
    show(UI.notEditable);
    return;
  }

  const files = plData.files;
  let currentIndex = files[plData.currentIndex] ? plData.currentIndex : 0;
  let currentMode = plData.mode || "sequential";
  let resumeOnLoad = plData.resumeOnLoad === true;
  // Tracks played before this one, for "previous" to go back to
  const played = [];
  const resumeEnabled = AppState.data.playback_resume_enabled === true;
  const fallbackTrackUrl = currentUrl.split(/[?#]/)[0];

  const plHTML = buildPlaylistHTML(files, currentIndex, currentMode);
  UI.notEditable.insertAdjacentHTML("afterend", plHTML);

  const video = document.getElementById("playlistVideo");
  const trackInfo = document.getElementById("playlist-track-info");
  const prevBtn = document.getElementById("playlist-prev");
  const nextBtn = document.getElementById("playlist-next");
  const panel = document.getElementById("playlist-panel");
  const backdrop = document.getElementById("playlist-backdrop");
  const toggleBtn = document.getElementById("playlist-toggle");
  const fileListEl = document.getElementById("playlist-files");
  const countEl = document.getElementById("playlist-count");
  setupAutoLetterboxFit(video);
  setupCustomVideoFullscreen({
    wrapper: video.closest(".playlist-wrapper"),
    button: document.getElementById("playlist-fullscreen"),
    toolbar: document.querySelector(".playlist-toolbar"),
    panel,
    backdrop,
  });

  // Until a track has loaded, the element's position is not that track's
  let trackLoading = true;
  let loadSequence = 0;
  // Guards against endless skip-cycling when every file in the list is broken
  let consecutiveSkips = 0;

  const player = superviseMedia(video, () => getTrackUrl(), skipUnplayable);
  const saver = trackResumePosition(video, player, () => getTrackUrl(), {
    canSave: () => !trackLoading,
    onSave: markCurrentTrackResumable,
  });
  const syncPlaylistBoost = setupAudioBoost(video,
    document.querySelectorAll(".playlist-toolbar .boost-btn"), () => getTrackUrl());

  countEl.textContent = `${files.length} file${files.length !== 1 ? "s" : ""}`;

  function updatePlaylistStorage() {
    storageSet(sessionStorage, PLAYLIST_KEY, JSON.stringify({
      files, currentIndex, mode: currentMode, resumeOnLoad
    }));
  }

  function getTrackUrl(index = currentIndex) {
    return files[index]?.url || fallbackTrackUrl;
  }

  function markCurrentTrackResumable() {
    if (!resumeEnabled || resumeOnLoad) return;
    resumeOnLoad = true;
    updatePlaylistStorage();
  }

  function loadFile(index, options = {}) {
    if (index < 0 || index >= files.length) return;
    const loadId = ++loadSequence;
    currentIndex = index;
    resumeOnLoad = options.restoreResume === true;
    trackLoading = true;
    player.load();
    trackInfo.textContent = `${index + 1}/${files.length} - ${files[index].name}`;
    fileListEl.querySelectorAll(".pl-file").forEach((li, i) => {
      li.classList.toggle("active", i === index);
    });
    updatePlaylistStorage();
    syncPlaylistBoost();
    if (resumeOnLoad) saver.restore(() => loadSequence === loadId);
  }

  function getNextIndex() {
    if (currentMode === "shuffle") {
      if (files.length === 1) return 0;
      let next;
      do { next = Math.floor(Math.random() * files.length); } while (next === currentIndex);
      return next;
    }
    return (currentIndex + 1) % files.length;
  }

  function playTrack(index) {
    saver.save();
    loadFile(index);
    video.play().catch(() => {});
  }

  function playNext() {
    played.push(currentIndex);
    playTrack(getNextIndex());
  }

  function playPrev() {
    // In shuffle mode the track before in the list is not the one played before
    const last = currentMode === "shuffle" ? played.pop() : undefined;
    playTrack(last ?? (currentIndex === 0 ? files.length - 1 : currentIndex - 1));
  }

  // A broken/unsupported file must not block the playlist
  function skipUnplayable() {
    consecutiveSkips++;
    if (files.length < 2 || currentMode === "single" || consecutiveSkips >= files.length) return false;
    playNext();
    showVideoMessage("Unplayable file, skipped to next.", 3000);
    return true;
  }

  // Render file list
  files.forEach((file, i) => {
    const li = document.createElement("li");
    li.className = "pl-file" + (i === currentIndex ? " active" : "");
    li.innerHTML = `<span class="pl-file-idx">${i + 1}</span><span class="pl-file-name">${encodedStr(file.name)}</span>`;
    li.addEventListener("click", () => { played.push(currentIndex); playTrack(i); });
    fileListEl.appendChild(li);
  });

  // Load initial file
  loadFile(currentIndex, { restoreResume: resumeEnabled && resumeOnLoad });

  video.addEventListener("loadedmetadata", () => { trackLoading = false; });
  video.addEventListener("timeupdate", () => {
    if (!trackLoading && !player.recovering() && video.currentTime > 0) markCurrentTrackResumable();
  });
  video.addEventListener("playing", () => {
    trackLoading = false;
    consecutiveSkips = 0;
  });
  video.addEventListener("ended", () => {
    saver.clear();
    resumeOnLoad = false;
    updatePlaylistStorage();
    if (currentMode === "single") {
      video.currentTime = 0;
      video.play().catch(() => {});
    } else {
      playNext();
    }
  });

  // Navigation buttons
  prevBtn.addEventListener("click", playPrev);
  nextBtn.addEventListener("click", playNext);

  document.addEventListener("keydown", (e) => {
    if (!e.shiftKey || e.ctrlKey || e.altKey || e.metaKey) return;
    if (e.key === "N") { e.preventDefault(); playNext(); }
    if (e.key === "P") { e.preventDefault(); playPrev(); }
  });

  // Mode buttons
  document.querySelectorAll(".playlist-mode-btn").forEach(btn => {
    btn.addEventListener("click", () => {
      document.querySelectorAll(".playlist-mode-btn").forEach(b => b.classList.remove("active"));
      btn.classList.add("active");
      currentMode = btn.dataset.mode;
      updatePlaylistStorage();
    });
  });

  // Sidebar toggle
  toggleBtn.addEventListener("click", () => {
    const open = panel.classList.toggle("panel-open");
    toggleBtn.title = open ? "Hide playlist" : "Show playlist";
    backdrop.classList.toggle("is-hidden", !open);
  });
  backdrop.addEventListener("click", () => {
    panel.classList.remove("panel-open");
    backdrop.classList.add("is-hidden");
    toggleBtn.title = "Show playlist";
  });
}

function buildPlaylistHTML(files, currentIndex, mode) {
  const makeModeBtn = (m, label) =>
    `<button class="playlist-mode-btn${mode === m ? " active" : ""}" data-mode="${m}">${label}</button>`;

  return `
<div class="playlist-wrapper">
  <div class="playlist-toolbar">
    <div class="playlist-toolbar-left">
      <button id="playlist-prev" class="playlist-nav-btn" title="Previous (Shift+P)">${ICONS.prevTrack}</button>
      <span id="playlist-track-info" class="playlist-track-info">${currentIndex + 1}/${files.length} - ${encodedStr(files[currentIndex].name)}</span>
      <button id="playlist-next" class="playlist-nav-btn" title="Next (Shift+N)">${ICONS.nextTrack}</button>
    </div>
    <div class="playlist-toolbar-center">
      <span class="video-toolbar-label">Mode</span>
      ${makeModeBtn("sequential", "Seq")}
      ${makeModeBtn("shuffle", "Shuffle")}
      ${makeModeBtn("single", "Repeat")}
    </div>
    <div class="playlist-toolbar-right">
      <div class="boost-btns">
        <button class="boost-btn active" data-gain="1.0">Off</button>
        <button class="boost-btn" data-gain="1.4">+40%</button>
        <button class="boost-btn" data-gain="1.8">+80%</button>
        <button class="boost-btn" data-gain="2.2">+120%</button>
        <button class="boost-btn" data-gain="2.6">+160%</button>
        <button class="boost-btn" data-gain="3.0">+200%</button>
      </div>
      <button id="playlist-fullscreen" class="fullscreen-btn" type="button"
        title="Enter fitted fullscreen" aria-label="Enter fitted fullscreen"
        aria-controls="playlistVideo" aria-pressed="false">${ICONS.enterFullscreen}</button>
      <button id="playlist-toggle" class="playlist-nav-btn" title="Show playlist">${ICONS.listIcon}</button>
    </div>
  </div>
  <div class="playlist-body">
    <div class="playlist-player-col">
      <div class="video-container">
        <video id="playlistVideo" controls preload="auto"></video>
      </div>
    </div>
    <div id="playlist-panel" class="playlist-panel">
      <div class="playlist-panel-header">
        <span>Playlist</span>
        <span id="playlist-count" class="playlist-count"></span>
      </div>
      <ul id="playlist-files" class="playlist-files"></ul>
    </div>
  </div>
  <div id="playlist-backdrop" class="playlist-backdrop is-hidden"></div>
</div>`;
}
