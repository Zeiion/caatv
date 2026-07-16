#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

#[cfg(windows)]
use std::fs;
use std::{
    collections::hash_map::RandomState,
    hash::{BuildHasher, Hasher},
    io::{Read, Write},
    net::{SocketAddr, TcpStream},
    process::{Child, Command, Stdio},
    sync::{mpsc, Mutex, OnceLock},
    time::{Duration, Instant, SystemTime, UNIX_EPOCH},
};
#[cfg(windows)]
use std::{
    ffi::{c_void, OsStr},
    os::windows::{ffi::OsStrExt, process::CommandExt},
};
use tauri::{
    menu::MenuBuilder,
    tray::{MouseButton, MouseButtonState, TrayIconBuilder, TrayIconEvent},
    Manager, WebviewWindow, WindowEvent,
};

const MAIN_WINDOW: &str = "main";
const CAST_CONTENT_READY_TIMEOUT: Duration = Duration::from_secs(20);
struct ManagedSidecar {
    child: Child,
    shutdown_token: String,
}

fn managed_sidecar() -> &'static Mutex<Option<ManagedSidecar>> {
    SIDECAR_CHILD.get_or_init(|| Mutex::new(None))
}

fn saved_cast_window_state() -> &'static Mutex<Option<CastWindowState>> {
    CAST_WINDOW_STATE.get_or_init(|| Mutex::new(None))
}

fn cast_presentation_gate() -> &'static Mutex<CastPresentationGate> {
    CAST_PRESENTATION_GATE.get_or_init(|| Mutex::new(CastPresentationGate::default()))
}

fn clear_cast_presentation_gate() {
    if let Ok(mut gate) = cast_presentation_gate().lock() {
        gate.clear();
    }
}

fn cast_window_restore_pending() -> bool {
    saved_cast_window_state()
        .lock()
        .map(|state| state.is_some())
        .unwrap_or(false)
}

#[derive(Clone, Copy)]
struct CastWindowState {
    visible: bool,
    minimized: bool,
    maximized: bool,
    fullscreen: bool,
    always_on_top: bool,
    position: tauri::PhysicalPosition<i32>,
    size: tauri::PhysicalSize<u32>,
}

#[derive(Default, serde::Deserialize, serde::Serialize)]
#[serde(rename_all = "camelCase")]
struct LocalCastStatus {
    active: bool,
    #[serde(default)]
    id: String,
    #[serde(default)]
    mode: String,
    #[serde(default)]
    receiver_kind: String,
    #[serde(default)]
    presentation_status: String,
    #[serde(default)]
    presentation_seq: u64,
    #[serde(default)]
    receiver_display_id: String,
    #[serde(default)]
    receiver_display_x: i32,
    #[serde(default)]
    receiver_display_y: i32,
    #[serde(default)]
    receiver_display_width: u32,
    #[serde(default)]
    receiver_display_height: u32,
}

#[derive(Clone, Debug, PartialEq, Eq)]
struct CastPresentationTarget {
    id: String,
    seq: u64,
}

#[derive(serde::Deserialize)]
#[serde(rename_all = "camelCase")]
struct CastContentReadyReport {
    cast_id: String,
    presentation_seq: u64,
}

#[derive(Default)]
struct CastPresentationGate {
    window_presented: Option<CastPresentationTarget>,
    window_presented_at: Option<Instant>,
    content_ready: Option<CastPresentationTarget>,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
enum CastContentReadiness {
    WindowPending,
    ContentPending,
    Ready,
    TimedOut,
}

impl CastPresentationGate {
    fn mark_window_presented(&mut self, target: CastPresentationTarget, now: Instant) {
        if self.window_presented.as_ref() != Some(&target) {
            self.content_ready = None;
        }
        self.window_presented = Some(target);
        self.window_presented_at = Some(now);
    }

    fn mark_content_ready(
        &mut self,
        target: &CastPresentationTarget,
        now: Instant,
    ) -> Result<(), String> {
        if self.window_presented.as_ref() != Some(target) {
            return Err("投屏窗口尚未完成当前会话的几何呈现".to_string());
        }
        if self.window_presented_at.is_some_and(|started| {
            now.saturating_duration_since(started) >= CAST_CONTENT_READY_TIMEOUT
        }) {
            return Err("投屏接收内容就绪消息已超过握手时限".to_string());
        }
        self.content_ready = Some(target.clone());
        Ok(())
    }

    fn readiness(&self, target: &CastPresentationTarget, now: Instant) -> CastContentReadiness {
        if self.window_presented.as_ref() != Some(target) {
            return CastContentReadiness::WindowPending;
        }
        if self.content_ready.as_ref() == Some(target) {
            return CastContentReadiness::Ready;
        }
        if self.window_presented_at.is_some_and(|started| {
            now.saturating_duration_since(started) >= CAST_CONTENT_READY_TIMEOUT
        }) {
            return CastContentReadiness::TimedOut;
        }
        CastContentReadiness::ContentPending
    }

    fn clear(&mut self) {
        self.window_presented = None;
        self.window_presented_at = None;
        self.content_ready = None;
    }
}

#[derive(Clone, Copy, PartialEq, Eq, serde::Deserialize)]
#[serde(rename_all = "camelCase")]
struct CastDisplayBounds {
    x: i32,
    y: i32,
    width: u32,
    height: u32,
}

impl LocalCastStatus {
    fn display_bounds(&self) -> Option<CastDisplayBounds> {
        if self.receiver_display_width == 0 || self.receiver_display_height == 0 {
            return None;
        }
        Some(CastDisplayBounds {
            x: self.receiver_display_x,
            y: self.receiver_display_y,
            width: self.receiver_display_width,
            height: self.receiver_display_height,
        })
    }

    fn presentation_target(&self) -> Option<CastPresentationTarget> {
        let id = self.id.trim();
        if id.is_empty() || self.presentation_seq == 0 {
            return None;
        }
        Some(CastPresentationTarget {
            id: id.to_string(),
            seq: self.presentation_seq,
        })
    }

    fn is_pending_tauri_media_target(&self, target: &CastPresentationTarget) -> bool {
        self.active
            && !self.mode.eq_ignore_ascii_case("page")
            && !self.receiver_kind.eq_ignore_ascii_case("browser")
            && self.presentation_status.eq_ignore_ascii_case("pending")
            && self.presentation_target().as_ref() == Some(target)
    }
}

fn should_restore_active_media_window(
    status: &LocalCastStatus,
    has_tracked_presentation: bool,
    has_saved_window_state: bool,
) -> bool {
    status.active
        && status.mode != "page"
        && (status.receiver_kind.eq_ignore_ascii_case("browser")
            || matches!(status.presentation_status.as_str(), "preparing" | "error"))
        && (has_tracked_presentation || has_saved_window_state)
}

fn stop_sidecar_impl() -> Result<(), String> {
    let mut guard = managed_sidecar().lock().map_err(to_message)?;
    if let Some(mut sidecar) = guard.take() {
        if sidecar.child.try_wait().map_err(to_message)?.is_some() {
            return Ok(());
        }
        let graceful = local_http_request_with_header(
            "POST",
            "/api/shutdown",
            "",
            Some(("X-CAATV-Shutdown", &sidecar.shutdown_token)),
        )
        .is_ok();
        if graceful {
            let deadline = Instant::now() + Duration::from_secs(20);
            while Instant::now() < deadline {
                if sidecar.child.try_wait().map_err(to_message)?.is_some() {
                    return Ok(());
                }
                std::thread::sleep(Duration::from_millis(100));
            }
        }
        let _ = sidecar.child.kill();
        let _ = sidecar.child.wait();
    }
    Ok(())
}

fn ensure_sidecar_impl() -> Result<u32, String> {
    let mut guard = managed_sidecar().lock().map_err(to_message)?;
    if let Some(sidecar) = guard.as_mut() {
        match sidecar.child.try_wait().map_err(to_message)? {
            None => return Ok(sidecar.child.id()),
            Some(_) => {
                *guard = None;
            }
        }
    }

    if local_service_ready() {
        return Err(
            "127.0.0.1:4545 已被未受桌面端管理的 CAATV 服务占用，请先关闭旧的 caatv-server.exe"
                .to_string(),
        );
    }

    let sidecar = spawn_sidecar_impl()?;
    let pid = sidecar.child.id();
    *guard = Some(sidecar);
    Ok(pid)
}

fn spawn_sidecar_impl() -> Result<ManagedSidecar, String> {
    let sidecar_path = resolve_sidecar_path()?;
    let work_dir = sidecar_path
        .parent()
        .ok_or_else(|| "找不到内置服务目录".to_string())?;
    let parent_pid = std::process::id().to_string();
    let shutdown_token = generate_shutdown_token();
    let mut command = Command::new(&sidecar_path);
    command
        .arg("--addr")
        .arg(":4545")
        .arg("--name")
        .arg("CAATV Desktop")
        .arg("--parent-pid")
        .arg(parent_pid)
        .arg("--shutdown-token")
        .arg(&shutdown_token)
        .current_dir(work_dir)
        .stdin(Stdio::null())
        .stdout(Stdio::null())
        .stderr(Stdio::null());
    #[cfg(windows)]
    command.creation_flags(0x08000000);
    let child = command.spawn().map_err(to_message)?;
    Ok(ManagedSidecar {
        child,
        shutdown_token,
    })
}

fn generate_shutdown_token() -> String {
    let seed = RandomState::new();
    let now = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .unwrap_or_default()
        .as_nanos();
    let mut first = seed.build_hasher();
    first.write_u128(now);
    first.write_u32(std::process::id());
    let mut second = seed.build_hasher();
    second.write_u128(now.rotate_left(37));
    second.write_usize((&first as *const _) as usize);
    format!("{:016x}{:016x}", first.finish(), second.finish())
}

fn resolve_sidecar_path() -> Result<std::path::PathBuf, String> {
    extract_embedded_sidecar()
}

#[cfg(all(windows, target_arch = "x86_64"))]
fn extract_embedded_sidecar() -> Result<std::path::PathBuf, String> {
    let sidecar_dir = local_app_data_dir()
        .join("com.zeiion.caatv.desktop")
        .join("sidecar");
    fs::create_dir_all(&sidecar_dir).map_err(to_message)?;

    let hash = fnv1a64(SIDECAR_BYTES);
    let sidecar_path = sidecar_dir.join(format!("caatv-server-{hash:016x}.exe"));
    let needs_write = match fs::read(&sidecar_path) {
        Ok(existing) => existing != SIDECAR_BYTES,
        Err(_) => true,
    };

    if needs_write {
        let temp_path = sidecar_dir.join(format!("caatv-server-{hash:016x}.tmp"));
        fs::write(&temp_path, SIDECAR_BYTES).map_err(to_message)?;
        if sidecar_path.exists() {
            let _ = fs::remove_file(&sidecar_path);
        }
        fs::rename(&temp_path, &sidecar_path).map_err(to_message)?;
    }

    cleanup_stale_sidecar_files(&sidecar_dir, &sidecar_path);
    Ok(sidecar_path)
}

#[cfg(all(windows, target_arch = "x86_64"))]
fn cleanup_stale_sidecar_files(sidecar_dir: &std::path::Path, active_path: &std::path::Path) {
    let Ok(entries) = fs::read_dir(sidecar_dir) else {
        return;
    };
    for entry in entries.flatten() {
        let path = entry.path();
        if path == active_path {
            continue;
        }
        let Some(name) = path.file_name().and_then(|name| name.to_str()) else {
            continue;
        };
        if is_hashed_sidecar_cache_file(name) {
            let _ = fs::remove_file(path);
        }
    }
}

#[cfg(any(all(windows, target_arch = "x86_64"), test))]
fn is_hashed_sidecar_cache_file(name: &str) -> bool {
    let Some(name) = name.strip_prefix("caatv-server-") else {
        return false;
    };
    let hash = name
        .strip_suffix(".exe")
        .or_else(|| name.strip_suffix(".tmp"));
    matches!(hash, Some(hash) if hash.len() == 16 && hash.bytes().all(|byte| byte.is_ascii_hexdigit()))
}

#[cfg(not(all(windows, target_arch = "x86_64")))]
fn extract_embedded_sidecar() -> Result<std::path::PathBuf, String> {
    Err("当前仅配置 Windows x64 内置 CAATV 服务".to_string())
}

#[cfg(all(windows, target_arch = "x86_64"))]
fn local_app_data_dir() -> std::path::PathBuf {
    std::env::var_os("LOCALAPPDATA")
        .map(std::path::PathBuf::from)
        .unwrap_or_else(std::env::temp_dir)
}

#[cfg(all(windows, target_arch = "x86_64"))]
fn fnv1a64(bytes: &[u8]) -> u64 {
    let mut hash = 0xcbf29ce484222325_u64;
    for byte in bytes {
        hash ^= u64::from(*byte);
        hash = hash.wrapping_mul(0x100000001b3);
    }
    hash
}

fn local_service_ready() -> bool {
    let addr: SocketAddr = match "127.0.0.1:4545".parse() {
        Ok(value) => value,
        Err(_) => return false,
    };
    let timeout = Duration::from_millis(750);
    let mut stream = match TcpStream::connect_timeout(&addr, timeout) {
        Ok(value) => value,
        Err(_) => return false,
    };
    let _ = stream.set_read_timeout(Some(timeout));
    let _ = stream.set_write_timeout(Some(timeout));
    if stream
        .write_all(b"GET /api/host HTTP/1.1\r\nHost: 127.0.0.1\r\nConnection: close\r\n\r\n")
        .is_err()
    {
        return false;
    }
    let mut buffer = [0_u8; 64];
    match stream.read(&mut buffer) {
        Ok(size) if size > 0 => String::from_utf8_lossy(&buffer[..size]).contains(" 200 "),
        _ => false,
    }
}

#[cfg(windows)]
const AUTOSTART_NAME: &str = "CAATV Desktop";
static SIDECAR_CHILD: OnceLock<Mutex<Option<ManagedSidecar>>> = OnceLock::new();
static CAST_WINDOW_STATE: OnceLock<Mutex<Option<CastWindowState>>> = OnceLock::new();
static CAST_PRESENTATION_GATE: OnceLock<Mutex<CastPresentationGate>> = OnceLock::new();
#[cfg(windows)]
static WINDOWS_SINGLE_INSTANCE: OnceLock<WindowsSingleInstanceHandles> = OnceLock::new();
#[cfg(all(windows, target_arch = "x86_64"))]
const SIDECAR_BYTES: &[u8] = include_bytes!("../binaries/caatv-server-x86_64-pc-windows-msvc.exe");

#[cfg(windows)]
#[derive(Clone, Copy)]
struct WindowsSingleInstanceHandles {
    _mutex: usize,
    show_event: usize,
}

#[cfg(windows)]
const ERROR_ALREADY_EXISTS: u32 = 183;
#[cfg(windows)]
const WAIT_OBJECT_0: u32 = 0;
#[cfg(windows)]
const INFINITE: u32 = u32::MAX;

#[cfg(windows)]
#[link(name = "kernel32")]
extern "system" {
    #[link_name = "CreateEventW"]
    fn create_event_w(
        event_attributes: *const c_void,
        manual_reset: i32,
        initial_state: i32,
        name: *const u16,
    ) -> *mut c_void;
    #[link_name = "CreateMutexW"]
    fn create_mutex_w(
        mutex_attributes: *const c_void,
        initial_owner: i32,
        name: *const u16,
    ) -> *mut c_void;
    #[link_name = "SetEvent"]
    fn set_event(event: *mut c_void) -> i32;
    #[link_name = "WaitForSingleObject"]
    fn wait_for_single_object(handle: *mut c_void, milliseconds: u32) -> u32;
    #[link_name = "CloseHandle"]
    fn close_handle(handle: *mut c_void) -> i32;
    #[link_name = "GetLastError"]
    fn get_last_error() -> u32;
    #[link_name = "SetLastError"]
    fn set_last_error(error: u32);
}

#[cfg(windows)]
#[repr(C)]
#[derive(Clone, Copy, Default)]
struct WindowsRect {
    left: i32,
    top: i32,
    right: i32,
    bottom: i32,
}

#[cfg(windows)]
#[link(name = "user32")]
extern "system" {
    #[link_name = "GetForegroundWindow"]
    fn get_foreground_window() -> *mut c_void;
    #[link_name = "IsWindowVisible"]
    fn is_window_visible(window: *mut c_void) -> i32;
    #[link_name = "IsIconic"]
    fn is_iconic(window: *mut c_void) -> i32;
    #[link_name = "GetWindowRect"]
    fn get_window_rect(window: *mut c_void, rect: *mut WindowsRect) -> i32;
    #[link_name = "GetWindowLongW"]
    fn get_window_long_w(window: *mut c_void, index: i32) -> i32;
}

fn main() {
    #[cfg(windows)]
    match prepare_windows_single_instance() {
        Ok(true) => {}
        Ok(false) => return,
        Err(error) => {
            eprintln!("[caatv] 无法建立单实例保护: {error}");
            return;
        }
    }

    tauri::Builder::default()
        .invoke_handler(tauri::generate_handler![
            get_runtime_platform,
            get_autostart_enabled,
            set_autostart_enabled,
            ensure_sidecar,
            service_ready,
            restart_sidecar,
            stop_sidecar,
            open_external_url,
            show_main_window,
            hide_main_window,
            get_cast_window_status,
            report_cast_window_presence,
            report_cast_content_ready,
            present_cast_window,
            restore_cast_window
        ])
        .setup(|app| {
            setup_main_window(app.handle());
            #[cfg(windows)]
            setup_windows_single_instance_listener(app.handle());
            setup_tray(app)?;
            setup_sidecar_on_startup();
            setup_cast_monitor(app.handle());
            Ok(())
        })
        .build(tauri::generate_context!())
        .expect("构建 CAATV 桌面壳失败")
        .run(|_app_handle, event| match event {
            tauri::RunEvent::ExitRequested { .. } | tauri::RunEvent::Exit => {
                let _ = stop_sidecar_impl();
            }
            _ => {}
        });
}

#[cfg(windows)]
fn windows_wide_name(value: &str) -> Vec<u16> {
    OsStr::new(value)
        .encode_wide()
        .chain(std::iter::once(0))
        .collect()
}

#[cfg(windows)]
fn prepare_windows_single_instance() -> Result<bool, String> {
    let show_event_name = windows_wide_name(r"Local\CAATVDesktopShell.Show.v1");
    let mutex_name = windows_wide_name(r"Local\CAATVDesktopShell.Instance.v1");
    let show_event = unsafe { create_event_w(std::ptr::null(), 0, 0, show_event_name.as_ptr()) };
    if show_event.is_null() {
        return Err(format!("创建唤醒事件失败 (Win32 {})", unsafe {
            get_last_error()
        }));
    }
    unsafe { set_last_error(0) };
    let mutex = unsafe { create_mutex_w(std::ptr::null(), 0, mutex_name.as_ptr()) };
    if mutex.is_null() {
        let error = unsafe { get_last_error() };
        unsafe {
            close_handle(show_event);
        }
        return Err(format!("创建进程互斥体失败 (Win32 {error})"));
    }
    let already_running = unsafe { get_last_error() } == ERROR_ALREADY_EXISTS;
    if already_running {
        let signaled = unsafe { set_event(show_event) } != 0;
        let signal_error = if signaled {
            0
        } else {
            unsafe { get_last_error() }
        };
        unsafe {
            close_handle(mutex);
            close_handle(show_event);
        }
        if !signaled {
            return Err(format!("唤醒现有窗口失败 (Win32 {signal_error})"));
        }
        return Ok(false);
    }
    WINDOWS_SINGLE_INSTANCE
        .set(WindowsSingleInstanceHandles {
            _mutex: mutex as usize,
            show_event: show_event as usize,
        })
        .map_err(|_| "单实例状态已初始化".to_string())?;
    Ok(true)
}

#[cfg(windows)]
fn setup_windows_single_instance_listener(app: &tauri::AppHandle) {
    let Some(handles) = WINDOWS_SINGLE_INSTANCE.get().copied() else {
        return;
    };
    let app = app.clone();
    std::thread::spawn(move || loop {
        let wait_result =
            unsafe { wait_for_single_object(handles.show_event as *mut c_void, INFINITE) };
        if wait_result != WAIT_OBJECT_0 {
            eprintln!("[caatv] 单实例唤醒监听失败 (Win32 wait {wait_result})");
            return;
        }
        let app_for_show = app.clone();
        if let Err(error) = app.run_on_main_thread(move || {
            if let Err(error) = show_main_window_impl(&app_for_show) {
                eprintln!("[caatv] 唤醒现有窗口失败: {error}");
            }
        }) {
            eprintln!("[caatv] 投递现有窗口唤醒失败: {error}");
            return;
        }
    });
}

fn setup_main_window(app: &tauri::AppHandle) {
    if let Some(window) = app.get_webview_window(MAIN_WINDOW) {
        let window_for_close = window.clone();
        window.on_window_event(move |event| {
            if let WindowEvent::CloseRequested { api, .. } = event {
                api.prevent_close();
                let presenting = if let Ok(mut saved) = saved_cast_window_state().lock() {
                    if let Some(state) = saved.as_mut() {
                        state.visible = false;
                        state.minimized = false;
                        true
                    } else {
                        false
                    }
                } else {
                    false
                };
                if !presenting {
                    let _ = window_for_close.hide();
                }
            }
        });
    }
}

fn setup_sidecar_on_startup() {
    std::thread::spawn(|| {
        if let Err(error) = ensure_sidecar_impl() {
            eprintln!("[caatv] 启动内置服务失败: {error}");
        }
    });
}

fn restore_cast_window_from_monitor(app: &tauri::AppHandle) -> Result<(), String> {
    let app_for_restore = app.clone();
    let (result_tx, result_rx) = mpsc::sync_channel(1);
    app.run_on_main_thread(move || {
        let result = restore_cast_window_impl(&app_for_restore);
        let _ = result_tx.send(result);
    })
    .map_err(to_message)?;
    result_rx
        .recv_timeout(Duration::from_secs(2))
        .map_err(to_message)?
}

fn maintain_presented_cast_window_from_monitor(
    app: &tauri::AppHandle,
    bounds: Option<CastDisplayBounds>,
) -> Result<(), String> {
    let app_for_check = app.clone();
    let (result_tx, result_rx) = mpsc::sync_channel(1);
    app.run_on_main_thread(move || {
        let result = main_window(&app_for_check).and_then(|window| {
            verify_cast_window_presentation(&window, bounds)
                .or_else(|_| present_cast_window_impl(&app_for_check, bounds))
        });
        let _ = result_tx.send(result);
    })
    .map_err(to_message)?;
    result_rx
        .recv_timeout(Duration::from_secs(2))
        .map_err(to_message)?
}

fn mark_cast_window_presented(status: &LocalCastStatus) -> Result<(), String> {
    let target = status
        .presentation_target()
        .ok_or_else(|| "投屏状态缺少会话标识或呈现序号".to_string())?;
    cast_presentation_gate()
        .lock()
        .map_err(to_message)?
        .mark_window_presented(target, Instant::now());
    Ok(())
}

fn cast_content_readiness(
    status: &LocalCastStatus,
    now: Instant,
) -> Result<CastContentReadiness, String> {
    let target = status
        .presentation_target()
        .ok_or_else(|| "投屏状态缺少会话标识或呈现序号".to_string())?;
    Ok(cast_presentation_gate()
        .lock()
        .map_err(to_message)?
        .readiness(&target, now))
}

fn setup_cast_monitor(app: &tauri::AppHandle) {
    clear_cast_presentation_gate();
    let app = app.clone();
    std::thread::spawn(move || {
        let mut presented_id = String::new();
        let mut claimed_id = String::new();
        let mut restored_id = String::new();
        let mut presented_seq = 0_u64;
        let mut claimed_seq = 0_u64;
        let mut restored_seq = 0_u64;
        let mut status_failures = 0_u8;
        let mut restore_after_status_loss = false;
        let mut restore_expected_id = String::new();
        let mut restore_expected_seq = 0_u64;
        loop {
            match local_cast_status() {
                Ok(status)
                    if restore_after_status_loss
                        && status.active
                        && status.mode != "page"
                        && !status.receiver_kind.eq_ignore_ascii_case("browser")
                        && status.presentation_status == "presented"
                        && status.id == restore_expected_id
                        && status.presentation_seq == restore_expected_seq =>
                {
                    status_failures = 0;
                    let bounds = status.display_bounds();
                    let app_for_present = app.clone();
                    let (result_tx, result_rx) = mpsc::sync_channel(1);
                    match app.run_on_main_thread(move || {
                        let result = present_cast_window_impl(&app_for_present, bounds);
                        let _ = result_tx.send(result);
                    }) {
                        Ok(()) => match result_rx.recv_timeout(Duration::from_secs(2)) {
                            Ok(Ok(())) => {
                                presented_id = status.id;
                                presented_seq = status.presentation_seq;
                                claimed_id = presented_id.clone();
                                claimed_seq = presented_seq;
                                clear_cast_presentation_gate();
                                restore_after_status_loss = false;
                                restore_expected_id.clear();
                                restore_expected_seq = 0;
                            }
                            Ok(Err(error)) => {
                                eprintln!("[caatv] 服务恢复后重新呈现投屏窗口失败: {error}");
                                let _ = restore_cast_window_from_monitor(&app);
                            }
                            Err(error) => {
                                eprintln!("[caatv] 服务恢复后等待投屏窗口呈现超时: {error}");
                                let _ = restore_cast_window_from_monitor(&app);
                            }
                        },
                        Err(error) => {
                            eprintln!("[caatv] 服务恢复后投递投屏窗口呈现任务失败: {error}");
                            let _ = restore_cast_window_from_monitor(&app);
                        }
                    }
                }
                Ok(status)
                    if status.active
                        && status.mode != "page"
                        && !status.receiver_kind.eq_ignore_ascii_case("browser")
                        && status.presentation_status == "pending" =>
                {
                    status_failures = 0;
                    restore_after_status_loss = false;
                    restore_expected_id.clear();
                    restore_expected_seq = 0;
                    let bounds = status.display_bounds();
                    if status.id != presented_id || status.presentation_seq != presented_seq {
                        let app_for_present = app.clone();
                        let (result_tx, result_rx) = mpsc::sync_channel(1);
                        match app.run_on_main_thread(move || {
                            let result = present_cast_window_impl(&app_for_present, bounds);
                            let _ = result_tx.send(result);
                        }) {
                            Ok(()) => match result_rx.recv_timeout(Duration::from_secs(2)) {
                                Ok(Ok(())) => match mark_cast_window_presented(&status) {
                                    Ok(()) => {
                                        presented_id = status.id.clone();
                                        presented_seq = status.presentation_seq;
                                    }
                                    Err(error) => {
                                        eprintln!("[caatv] 记录投屏窗口呈现状态失败: {error}");
                                        let _ = local_cast_presentation_error(&status, &error);
                                        let _ = restore_cast_window_from_monitor(&app);
                                        clear_cast_presentation_gate();
                                    }
                                },
                                Ok(Err(error)) => {
                                    eprintln!("[caatv] 投屏窗口呈现失败: {error}");
                                    let _ = local_cast_presentation_error(&status, &error);
                                    let _ = restore_cast_window_from_monitor(&app);
                                    clear_cast_presentation_gate();
                                }
                                Err(error) => {
                                    eprintln!("[caatv] 等待投屏窗口呈现超时: {error}");
                                    let _ =
                                        local_cast_presentation_error(&status, &error.to_string());
                                    let _ = restore_cast_window_from_monitor(&app);
                                    clear_cast_presentation_gate();
                                }
                            },
                            Err(error) => {
                                eprintln!("[caatv] 投递投屏窗口呈现任务失败: {error}");
                                let _ = local_cast_presentation_error(&status, &error.to_string());
                                clear_cast_presentation_gate();
                            }
                        }
                    }
                    if presented_id == status.id
                        && presented_seq == status.presentation_seq
                        && (claimed_id != status.id || claimed_seq != status.presentation_seq)
                    {
                        match cast_content_readiness(&status, Instant::now()) {
                            Ok(CastContentReadiness::Ready) => match local_cast_claim(&status) {
                                Ok(()) => {
                                    claimed_id = status.id.clone();
                                    claimed_seq = status.presentation_seq;
                                    clear_cast_presentation_gate();
                                }
                                Err(error) => {
                                    eprintln!("[caatv] 投屏接收所有权登记失败: {error}");
                                    restore_expected_id = status.id.clone();
                                    restore_expected_seq = status.presentation_seq;
                                    restore_after_status_loss = true;
                                    let _ = restore_cast_window_from_monitor(&app);
                                    clear_cast_presentation_gate();
                                    presented_id.clear();
                                    claimed_id.clear();
                                    presented_seq = 0;
                                    claimed_seq = 0;
                                }
                            },
                            Ok(CastContentReadiness::TimedOut) => {
                                let error = format!(
                                    "投屏接收页在窗口呈现后 {} 秒内未完成会话握手",
                                    CAST_CONTENT_READY_TIMEOUT.as_secs()
                                );
                                eprintln!("[caatv] {error}");
                                let _ = local_cast_content_error(&status, &error);
                                let _ = restore_cast_window_from_monitor(&app);
                                clear_cast_presentation_gate();
                                presented_id.clear();
                                claimed_id.clear();
                                presented_seq = 0;
                                claimed_seq = 0;
                            }
                            Ok(
                                CastContentReadiness::WindowPending
                                | CastContentReadiness::ContentPending,
                            ) => {}
                            Err(error) => {
                                eprintln!("[caatv] 读取投屏内容就绪状态失败: {error}");
                                let _ = local_cast_content_error(&status, &error);
                                let _ = restore_cast_window_from_monitor(&app);
                                clear_cast_presentation_gate();
                                presented_id.clear();
                                claimed_id.clear();
                                presented_seq = 0;
                                claimed_seq = 0;
                            }
                        }
                    }
                }
                Ok(status)
                    if status.active
                        && status.mode != "page"
                        && !status.receiver_kind.eq_ignore_ascii_case("browser")
                        && status.presentation_status == "presented" =>
                {
                    status_failures = 0;
                    restore_after_status_loss = false;
                    restore_expected_id.clear();
                    restore_expected_seq = 0;
                    match maintain_presented_cast_window_from_monitor(&app, status.display_bounds())
                    {
                        Ok(()) => {
                            presented_id = status.id;
                            presented_seq = status.presentation_seq;
                        }
                        Err(error) => {
                            eprintln!("[caatv] 投屏窗口存活或目标屏复核失败: {error}");
                            let _ = local_cast_presentation_error(&status, &error);
                            let _ = restore_cast_window_from_monitor(&app);
                            clear_cast_presentation_gate();
                            presented_id.clear();
                            claimed_id.clear();
                            presented_seq = 0;
                            claimed_seq = 0;
                        }
                    }
                }
                Ok(status) if status.active && status.mode == "page" => {
                    status_failures = 0;
                    clear_cast_presentation_gate();
                    restore_after_status_loss = false;
                    restore_expected_id.clear();
                    restore_expected_seq = 0;
                    if !presented_id.is_empty() || cast_window_restore_pending() {
                        match restore_cast_window_from_monitor(&app) {
                            Ok(()) => {
                                presented_id.clear();
                                claimed_id.clear();
                                presented_seq = 0;
                                claimed_seq = 0;
                            }
                            Err(error) => {
                                eprintln!("[caatv] 投屏窗口恢复失败: {error}");
                                if status.presentation_status == "pending" {
                                    let _ = local_cast_restore_error(&status, &error);
                                }
                            }
                        }
                    }
                    if status.presentation_status == "pending"
                        && (restored_id != status.id || restored_seq != status.presentation_seq)
                        && !cast_window_restore_pending()
                    {
                        match local_cast_restore_success(&status) {
                            Ok(()) => {
                                restored_id = status.id;
                                restored_seq = status.presentation_seq;
                            }
                            Err(error) => {
                                eprintln!("[caatv] 投屏窗口恢复登记失败: {error}");
                            }
                        }
                    }
                }
                Ok(status) if status.active => {
                    status_failures = 0;
                    clear_cast_presentation_gate();
                    restore_after_status_loss = false;
                    restore_expected_id.clear();
                    restore_expected_seq = 0;
                    if should_restore_active_media_window(
                        &status,
                        !presented_id.is_empty(),
                        cast_window_restore_pending(),
                    ) {
                        match restore_cast_window_from_monitor(&app) {
                            Ok(()) => {
                                presented_id.clear();
                                claimed_id.clear();
                                presented_seq = 0;
                                claimed_seq = 0;
                            }
                            Err(error) => {
                                eprintln!("[caatv] 投屏窗口恢复失败: {error}");
                            }
                        }
                    }
                }
                Ok(_) => {
                    status_failures = 0;
                    clear_cast_presentation_gate();
                    restore_after_status_loss = false;
                    restore_expected_id.clear();
                    restore_expected_seq = 0;
                    let mut restore_succeeded = true;
                    if !presented_id.is_empty() || cast_window_restore_pending() {
                        match restore_cast_window_from_monitor(&app) {
                            Ok(()) => {
                                presented_id.clear();
                                claimed_id.clear();
                                restored_id.clear();
                                presented_seq = 0;
                                claimed_seq = 0;
                                restored_seq = 0;
                            }
                            Err(error) => {
                                restore_succeeded = false;
                                eprintln!("[caatv] 投屏窗口恢复失败: {error}");
                            }
                        }
                    }
                    if restore_succeeded {
                        let _ = local_cast_presence();
                    }
                }
                Err(error) => {
                    status_failures = status_failures.saturating_add(1);
                    if status_failures >= 3 && cast_window_restore_pending() {
                        eprintln!("[caatv] 内置服务连续失联，恢复投屏前窗口: {error}");
                        if restore_cast_window_from_monitor(&app).is_ok() {
                            clear_cast_presentation_gate();
                            presented_id.clear();
                            restored_id.clear();
                            presented_seq = 0;
                            restored_seq = 0;
                            restore_expected_id = claimed_id.clone();
                            restore_expected_seq = claimed_seq;
                            restore_after_status_loss = true;
                        }
                    }
                }
            }
            std::thread::sleep(Duration::from_secs(1));
        }
    });
}

fn setup_tray(app: &tauri::App) -> tauri::Result<()> {
    let menu = MenuBuilder::new(app)
        .text("show", "显示窗口")
        .text("hide", "隐藏到托盘")
        .separator()
        .text("quit", "退出 CAATV")
        .build()?;

    let mut tray = TrayIconBuilder::with_id("caatv-main")
        .tooltip("CAATV Desktop")
        .menu(&menu)
        .show_menu_on_left_click(false)
        .on_tray_icon_event(|tray, event| {
            if let TrayIconEvent::Click {
                button: MouseButton::Left,
                button_state: MouseButtonState::Up,
                ..
            }
            | TrayIconEvent::DoubleClick {
                button: MouseButton::Left,
                ..
            } = event
            {
                let _ = show_main_window_impl(tray.app_handle());
            }
        })
        .on_menu_event(|app, event| match event.id().as_ref() {
            "show" => {
                let _ = show_main_window_impl(app);
            }
            "hide" => {
                let _ = hide_main_window_impl(app);
            }
            "quit" => {
                let _ = stop_sidecar_impl();
                app.exit(0);
            }
            _ => {}
        });

    if let Some(icon) = app.default_window_icon().cloned() {
        tray = tray.icon(icon);
    }

    tray.build(app)?;
    Ok(())
}

#[tauri::command]
fn get_autostart_enabled() -> Result<bool, String> {
    autostart_enabled()
}

#[tauri::command]
fn get_runtime_platform() -> String {
    std::env::consts::OS.to_string()
}

#[tauri::command]
fn set_autostart_enabled(enabled: bool) -> Result<bool, String> {
    set_autostart(enabled)?;
    autostart_enabled()
}

#[tauri::command]
fn ensure_sidecar() -> Result<u32, String> {
    ensure_sidecar_impl()
}

#[tauri::command]
fn service_ready() -> bool {
    local_service_ready()
}

#[tauri::command]
fn restart_sidecar() -> Result<u32, String> {
    stop_sidecar_impl()?;
    ensure_sidecar_impl()
}

#[tauri::command]
fn stop_sidecar() -> Result<(), String> {
    stop_sidecar_impl()
}

#[tauri::command]
fn open_external_url(url: String) -> Result<(), String> {
    let url = allowed_local_url(&url)?;
    open_url_with_system_browser(&url)
}

#[tauri::command]
fn show_main_window(app: tauri::AppHandle) -> Result<(), String> {
    show_main_window_impl(&app)
}

#[tauri::command]
fn hide_main_window(app: tauri::AppHandle) -> Result<(), String> {
    hide_main_window_impl(&app)
}

#[tauri::command]
fn get_cast_window_status() -> Result<LocalCastStatus, String> {
    local_cast_status()
}

#[tauri::command]
fn report_cast_window_presence() -> Result<(), String> {
    local_cast_presence()
}

#[tauri::command]
fn report_cast_content_ready(report: CastContentReadyReport) -> Result<bool, String> {
    let target = CastPresentationTarget {
        id: report.cast_id.trim().to_string(),
        seq: report.presentation_seq,
    };
    if target.id.is_empty() || target.seq == 0 {
        return Err("投屏内容就绪消息缺少会话标识或呈现序号".to_string());
    }

    let status = local_cast_status()?;
    if !status.is_pending_tauri_media_target(&target) {
        return Err("投屏会话已停止、已切换或不再等待内容就绪".to_string());
    }

    cast_presentation_gate()
        .lock()
        .map_err(to_message)?
        .mark_content_ready(&target, Instant::now())?;
    Ok(true)
}

#[tauri::command]
fn present_cast_window(
    app: tauri::AppHandle,
    bounds: Option<CastDisplayBounds>,
) -> Result<(), String> {
    present_cast_window_impl(&app, bounds)
}

fn present_cast_window_impl(
    app: &tauri::AppHandle,
    bounds: Option<CastDisplayBounds>,
) -> Result<(), String> {
    let window = main_window(app)?;
    {
        let mut saved = saved_cast_window_state().lock().map_err(to_message)?;
        if saved.is_none() {
            *saved = Some(CastWindowState {
                visible: window.is_visible().map_err(to_message)?,
                minimized: window.is_minimized().map_err(to_message)?,
                maximized: window.is_maximized().map_err(to_message)?,
                fullscreen: window.is_fullscreen().map_err(to_message)?,
                always_on_top: window.is_always_on_top().map_err(to_message)?,
                position: window.outer_position().map_err(to_message)?,
                size: window.outer_size().map_err(to_message)?,
            });
        }
    }
    window.show().map_err(to_message)?;
    window.unminimize().map_err(to_message)?;
    window.set_fullscreen(false).map_err(to_message)?;
    window.unmaximize().map_err(to_message)?;
    let target_bounds = bounds.filter(|value| value.width > 0 && value.height > 0);
    if let Some(bounds) = target_bounds {
        window
            .set_position(tauri::PhysicalPosition::new(bounds.x, bounds.y))
            .map_err(to_message)?;
        window
            .set_size(tauri::PhysicalSize::new(bounds.width, bounds.height))
            .map_err(to_message)?;
    }
    window.set_always_on_top(true).map_err(to_message)?;
    window.set_fullscreen(true).map_err(to_message)?;
    window.set_focus().map_err(to_message)?;
    verify_cast_window_presentation(&window, target_bounds)?;
    Ok(())
}

#[cfg(windows)]
fn verify_cast_window_presentation(
    window: &WebviewWindow,
    bounds: Option<CastDisplayBounds>,
) -> Result<(), String> {
    let hwnd = window.hwnd().map_err(to_message)?.0;
    if hwnd.is_null() {
        return Err("投屏窗口缺少 Windows HWND".to_string());
    }
    let deadline = Instant::now() + Duration::from_millis(900);
    loop {
        let mut rect = WindowsRect::default();
        let rect_ok = unsafe { get_window_rect(hwnd, &mut rect) } != 0;
        let visible = unsafe { is_window_visible(hwnd) } != 0;
        let minimized = unsafe { is_iconic(hwnd) } != 0;
        let foreground = unsafe { get_foreground_window() } == hwnd;
        let topmost = unsafe { get_window_long_w(hwnd, -20) } & 0x00000008 != 0;
        let geometry = rect_ok && cast_window_rect_matches_bounds(rect, bounds);
        if visible && !minimized && geometry && (foreground || topmost) {
            return Ok(());
        }
        let detail = format!(
            "visible={visible}, minimized={minimized}, foreground={foreground}, topmost={topmost}, geometry={geometry}, rect=({},{} {}x{})",
            rect.left,
            rect.top,
            rect.right.saturating_sub(rect.left),
            rect.bottom.saturating_sub(rect.top)
        );
        if Instant::now() >= deadline {
            return Err(format!(
                "投屏窗口未真实占据目标屏且既非 Windows 前台也非置顶窗口：{detail}"
            ));
        }
        let _ = window.show();
        let _ = window.unminimize();
        let _ = window.set_always_on_top(true);
        let _ = window.set_focus();
        std::thread::sleep(Duration::from_millis(60));
    }
}

#[cfg(windows)]
fn cast_window_rect_matches_bounds(rect: WindowsRect, bounds: Option<CastDisplayBounds>) -> bool {
    let width = rect.right.saturating_sub(rect.left);
    let height = rect.bottom.saturating_sub(rect.top);
    if width <= 0 || height <= 0 {
        return false;
    }
    let Some(bounds) = bounds else {
        return true;
    };
    let target_right = bounds
        .x
        .saturating_add(i32::try_from(bounds.width).unwrap_or(i32::MAX));
    let target_bottom = bounds
        .y
        .saturating_add(i32::try_from(bounds.height).unwrap_or(i32::MAX));
    let center_x = rect.left.saturating_add(width / 2);
    let center_y = rect.top.saturating_add(height / 2);
    if center_x < bounds.x
        || center_x >= target_right
        || center_y < bounds.y
        || center_y >= target_bottom
    {
        return false;
    }
    let intersection_width = rect
        .right
        .min(target_right)
        .saturating_sub(rect.left.max(bounds.x))
        .max(0);
    let intersection_height = rect
        .bottom
        .min(target_bottom)
        .saturating_sub(rect.top.max(bounds.y))
        .max(0);
    let target_area = u64::from(bounds.width)
        .saturating_mul(u64::from(bounds.height))
        .max(1);
    let window_area = (width as u64).saturating_mul(height as u64).max(1);
    let intersection_area = (intersection_width as u64).saturating_mul(intersection_height as u64);
    intersection_area.saturating_mul(100) >= target_area.saturating_mul(90)
        && intersection_area.saturating_mul(100) >= window_area.saturating_mul(90)
}

#[cfg(not(windows))]
fn verify_cast_window_presentation(
    _window: &WebviewWindow,
    _bounds: Option<CastDisplayBounds>,
) -> Result<(), String> {
    Ok(())
}

#[tauri::command]
fn restore_cast_window(app: tauri::AppHandle) -> Result<(), String> {
    restore_cast_window_impl(&app)
}

fn restore_cast_window_impl(app: &tauri::AppHandle) -> Result<(), String> {
    let window = main_window(app)?;
    let state = *saved_cast_window_state().lock().map_err(to_message)?;
    let Some(state) = state else {
        return Ok(());
    };
    window.set_fullscreen(false).map_err(to_message)?;
    window.set_always_on_top(false).map_err(to_message)?;
    window.unmaximize().map_err(to_message)?;
    window.set_position(state.position).map_err(to_message)?;
    window.set_size(state.size).map_err(to_message)?;
    if state.fullscreen {
        window.set_fullscreen(true).map_err(to_message)?;
    } else if state.maximized {
        window.maximize().map_err(to_message)?;
    }
    window
        .set_always_on_top(state.always_on_top)
        .map_err(to_message)?;
    if !state.visible {
        window.hide().map_err(to_message)?;
    } else if state.minimized {
        window.show().map_err(to_message)?;
        window.minimize().map_err(to_message)?;
    } else {
        window.show().map_err(to_message)?;
        window.unminimize().map_err(to_message)?;
        window.set_focus().map_err(to_message)?;
    }
    saved_cast_window_state().lock().map_err(to_message)?.take();
    Ok(())
}

fn show_main_window_impl(app: &tauri::AppHandle) -> Result<(), String> {
    let window = main_window(app)?;
    window.show().map_err(to_message)?;
    window.unminimize().map_err(to_message)?;
    window.set_focus().map_err(to_message)?;
    Ok(())
}

fn hide_main_window_impl(app: &tauri::AppHandle) -> Result<(), String> {
    if let Ok(mut saved) = saved_cast_window_state().lock() {
        if let Some(state) = saved.as_mut() {
            state.visible = false;
            state.minimized = false;
            return Ok(());
        }
    }
    main_window(app)?.hide().map_err(to_message)
}

fn main_window(app: &tauri::AppHandle) -> Result<WebviewWindow, String> {
    app.get_webview_window(MAIN_WINDOW)
        .ok_or_else(|| "主窗口不存在".to_string())
}

fn local_cast_status() -> Result<LocalCastStatus, String> {
    let response = local_http_request("GET", "/api/cast/status", "")?;
    serde_json::from_slice(&response).map_err(to_message)
}

fn local_cast_presence() -> Result<(), String> {
    local_http_request(
        "POST",
        "/api/cast/receiver",
        r#"{"receiverKind":"tauri","status":"idle","nativeRestoreComplete":true}"#,
    )?;
    Ok(())
}

fn cast_presentation_target(status: &LocalCastStatus) -> serde_json::Value {
    serde_json::json!({
        "id": status.id,
        "receiverKind": "tauri",
        "presentationSeq": status.presentation_seq,
        "receiverDisplayId": status.receiver_display_id,
        "receiverDisplayX": status.receiver_display_x,
        "receiverDisplayY": status.receiver_display_y,
        "receiverDisplayWidth": status.receiver_display_width,
        "receiverDisplayHeight": status.receiver_display_height,
    })
}

fn local_cast_presentation_error(status: &LocalCastStatus, error: &str) -> Result<(), String> {
    let mut body = cast_presentation_target(status);
    let object = body
        .as_object_mut()
        .ok_or_else(|| "无法构建投屏呈现失败状态".to_string())?;
    object.insert("status".to_string(), serde_json::json!("error"));
    object.insert(
        "error".to_string(),
        serde_json::json!(format!("投屏窗口前台化失败：{error}")),
    );
    object.insert("presentationError".to_string(), serde_json::json!(true));
    let body = serde_json::to_string(&body).map_err(to_message)?;
    local_http_request("POST", "/api/cast/receiver", &body)?;
    Ok(())
}

fn local_cast_content_error(status: &LocalCastStatus, error: &str) -> Result<(), String> {
    let mut body = cast_presentation_target(status);
    let object = body
        .as_object_mut()
        .ok_or_else(|| "无法构建投屏内容加载失败状态".to_string())?;
    object.insert("status".to_string(), serde_json::json!("error"));
    object.insert(
        "error".to_string(),
        serde_json::json!(format!("投屏接收内容未就绪：{error}")),
    );
    object.insert("presentationError".to_string(), serde_json::json!(true));
    let body = serde_json::to_string(&body).map_err(to_message)?;
    local_http_request("POST", "/api/cast/receiver", &body)?;
    Ok(())
}

fn local_cast_restore_success(status: &LocalCastStatus) -> Result<(), String> {
    let mut body = cast_presentation_target(status);
    body.as_object_mut()
        .ok_or_else(|| "无法构建投屏窗口恢复状态".to_string())?
        .insert("presentationSuccess".to_string(), serde_json::json!(true));
    let body = serde_json::to_string(&body).map_err(to_message)?;
    // The Host opens and verifies the page only after this restore
    // acknowledgement. Chromium cold start can exceed the normal 900 ms status
    // heartbeat budget, so keep this one bounded request alive long enough for
    // the final exact-HWND presentation result.
    local_http_request_with_timeout(
        "POST",
        "/api/cast/receiver",
        &body,
        None,
        Duration::from_secs(9),
    )?;
    Ok(())
}

fn local_cast_restore_error(status: &LocalCastStatus, error: &str) -> Result<(), String> {
    let mut body = cast_presentation_target(status);
    let object = body
        .as_object_mut()
        .ok_or_else(|| "无法构建投屏窗口恢复错误状态".to_string())?;
    object.insert(
        "error".to_string(),
        serde_json::json!(format!("投屏窗口恢复失败：{error}")),
    );
    object.insert("presentationRetryable".to_string(), serde_json::json!(true));
    let body = serde_json::to_string(&body).map_err(to_message)?;
    local_http_request("POST", "/api/cast/receiver", &body)?;
    Ok(())
}

fn local_cast_claim(status: &LocalCastStatus) -> Result<(), String> {
    let mut body = cast_presentation_target(status);
    let object = body
        .as_object_mut()
        .ok_or_else(|| "无法构建投屏接收器登记状态".to_string())?;
    object.insert("receiverKind".to_string(), serde_json::json!("tauri"));
    object.insert("status".to_string(), serde_json::json!("loading"));
    object.insert("presentationSuccess".to_string(), serde_json::json!(true));
    let body = serde_json::to_string(&body).map_err(to_message)?;
    let response = local_http_request("POST", "/api/cast/receiver", &body)?;
    let claimed: LocalCastStatus = serde_json::from_slice(&response).map_err(to_message)?;
    if !cast_claim_response_matches(status, &claimed) {
        return Err("投屏会话在接收器登记期间已停止或切换".to_string());
    }
    Ok(())
}

fn cast_claim_response_matches(requested: &LocalCastStatus, claimed: &LocalCastStatus) -> bool {
    claimed.active
        && claimed.id == requested.id
        && claimed.presentation_seq == requested.presentation_seq
        && claimed
            .presentation_status
            .eq_ignore_ascii_case("presented")
        && claimed.receiver_kind.eq_ignore_ascii_case("tauri")
}

fn local_http_request(method: &str, path: &str, body: &str) -> Result<Vec<u8>, String> {
    local_http_request_with_header(method, path, body, None)
}

fn local_http_request_with_header(
    method: &str,
    path: &str,
    body: &str,
    header: Option<(&str, &str)>,
) -> Result<Vec<u8>, String> {
    local_http_request_with_timeout(method, path, body, header, Duration::from_millis(900))
}

fn local_http_request_with_timeout(
    method: &str,
    path: &str,
    body: &str,
    header: Option<(&str, &str)>,
    timeout: Duration,
) -> Result<Vec<u8>, String> {
    let addr: SocketAddr = "127.0.0.1:4545".parse().map_err(to_message)?;
    let mut stream = TcpStream::connect_timeout(&addr, timeout).map_err(to_message)?;
    stream.set_read_timeout(Some(timeout)).map_err(to_message)?;
    stream
        .set_write_timeout(Some(timeout))
        .map_err(to_message)?;
    let extra_header = header
        .map(|(name, value)| format!("{name}: {value}\r\n"))
        .unwrap_or_default();
    let request = format!(
		"{method} {path} HTTP/1.1\r\nHost: 127.0.0.1\r\nAccept: application/json\r\nContent-Type: application/json\r\n{extra_header}Content-Length: {}\r\nConnection: close\r\n\r\n{body}",
        body.len()
    );
    stream.write_all(request.as_bytes()).map_err(to_message)?;
    let mut response = Vec::new();
    stream.read_to_end(&mut response).map_err(to_message)?;
    let header_end = response
        .windows(4)
        .position(|window| window == b"\r\n\r\n")
        .ok_or_else(|| "本地投屏状态响应不完整".to_string())?;
    let headers = String::from_utf8_lossy(&response[..header_end]);
    if !headers.lines().next().unwrap_or_default().contains(" 200 ") {
        return Err("本地投屏状态请求失败".to_string());
    }
    Ok(response[header_end + 4..].to_vec())
}

fn allowed_local_url(url: &str) -> Result<String, String> {
    let value = url.trim();
    let allowed = [
        "http://127.0.0.1:4545",
        "http://127.0.0.1:4545/",
        "http://localhost:4545",
        "http://localhost:4545/",
    ];
    if allowed.contains(&value)
        || value.starts_with("http://127.0.0.1:4545/")
        || value.starts_with("http://localhost:4545/")
    {
        Ok(value.to_string())
    } else {
        Err("只能打开本地 CAATV 地址".to_string())
    }
}

#[cfg(windows)]
fn open_url_with_system_browser(url: &str) -> Result<(), String> {
    let mut command = Command::new("explorer");
    command
        .arg(url)
        .stdin(Stdio::null())
        .stdout(Stdio::null())
        .stderr(Stdio::null())
        .creation_flags(0x08000000);
    command.spawn().map(|_| ()).map_err(to_message)
}

#[cfg(target_os = "macos")]
fn open_url_with_system_browser(url: &str) -> Result<(), String> {
    Command::new("open")
        .arg(url)
        .stdin(Stdio::null())
        .stdout(Stdio::null())
        .stderr(Stdio::null())
        .spawn()
        .map(|_| ())
        .map_err(to_message)
}

#[cfg(all(unix, not(target_os = "macos")))]
fn open_url_with_system_browser(url: &str) -> Result<(), String> {
    Command::new("xdg-open")
        .arg(url)
        .stdin(Stdio::null())
        .stdout(Stdio::null())
        .stderr(Stdio::null())
        .spawn()
        .map(|_| ())
        .map_err(to_message)
}

#[cfg(windows)]
fn autostart_enabled() -> Result<bool, String> {
    use std::process::Command;

    let output = Command::new("reg")
        .args([
            "query",
            r"HKCU\Software\Microsoft\Windows\CurrentVersion\Run",
            "/v",
            AUTOSTART_NAME,
        ])
        .output()
        .map_err(to_message)?;
    Ok(output.status.success())
}

#[cfg(not(windows))]
fn autostart_enabled() -> Result<bool, String> {
    Ok(false)
}

#[cfg(windows)]
fn set_autostart(enabled: bool) -> Result<(), String> {
    if enabled {
        let exe = std::env::current_exe().map_err(to_message)?;
        let exe_arg = format!("\"{}\"", exe.display());
        run_reg([
            "add",
            r"HKCU\Software\Microsoft\Windows\CurrentVersion\Run",
            "/v",
            AUTOSTART_NAME,
            "/t",
            "REG_SZ",
            "/d",
            &exe_arg,
            "/f",
        ])
    } else {
        run_reg([
            "delete",
            r"HKCU\Software\Microsoft\Windows\CurrentVersion\Run",
            "/v",
            AUTOSTART_NAME,
            "/f",
        ])
    }
}

#[cfg(not(windows))]
fn set_autostart(_enabled: bool) -> Result<(), String> {
    Err("当前平台暂不支持开机自启开关".to_string())
}

#[cfg(windows)]
fn run_reg<const N: usize>(args: [&str; N]) -> Result<(), String> {
    use std::process::Command;

    let output = Command::new("reg")
        .args(args)
        .output()
        .map_err(to_message)?;
    if output.status.success() {
        return Ok(());
    }
    let stderr = String::from_utf8_lossy(&output.stderr).trim().to_string();
    let stdout = String::from_utf8_lossy(&output.stdout).trim().to_string();
    let message = if stderr.is_empty() { stdout } else { stderr };
    Err(if message.is_empty() {
        "写入开机自启设置失败".to_string()
    } else {
        message
    })
}

fn to_message(error: impl std::fmt::Display) -> String {
    error.to_string()
}

#[cfg(test)]
mod tests {
    use super::*;

    fn active_media_status(receiver_kind: &str, presentation_status: &str) -> LocalCastStatus {
        LocalCastStatus {
            active: true,
            id: "cast-a".to_string(),
            mode: "media".to_string(),
            receiver_kind: receiver_kind.to_string(),
            presentation_status: presentation_status.to_string(),
            presentation_seq: 7,
            ..LocalCastStatus::default()
        }
    }

    fn presentation_target(id: &str, seq: u64) -> CastPresentationTarget {
        CastPresentationTarget {
            id: id.to_string(),
            seq,
        }
    }

    #[test]
    fn browser_owned_media_restores_saved_tauri_window_after_watchdog_fallback() {
        let status = active_media_status("browser", "presented");
        assert!(should_restore_active_media_window(&status, false, true));
        assert!(should_restore_active_media_window(&status, true, false));
    }

    #[test]
    fn tauri_owned_presented_media_keeps_native_window_presented() {
        let status = active_media_status("tauri", "presented");
        assert!(!should_restore_active_media_window(&status, true, true));
    }

    #[test]
    fn preparing_or_failed_media_restores_before_receiver_transition() {
        for presentation_status in ["preparing", "error"] {
            let status = active_media_status("", presentation_status);
            assert!(should_restore_active_media_window(&status, true, false));
        }
    }

    #[test]
    fn window_presentation_does_not_imply_content_ready() {
        let now = Instant::now();
        let target = presentation_target("cast-a", 7);
        let mut gate = CastPresentationGate::default();

        gate.mark_window_presented(target.clone(), now);

        assert_eq!(
            gate.readiness(&target, now),
            CastContentReadiness::ContentPending
        );
    }

    #[test]
    fn content_ready_requires_the_exact_presented_cast_and_sequence() {
        let now = Instant::now();
        let target = presentation_target("cast-a", 7);
        let mut gate = CastPresentationGate::default();
        gate.mark_window_presented(target.clone(), now);

        for stale in [
            presentation_target("cast-b", 7),
            presentation_target("cast-a", 8),
        ] {
            assert!(gate.mark_content_ready(&stale, now).is_err());
            assert_eq!(
                gate.readiness(&target, now),
                CastContentReadiness::ContentPending
            );
        }

        gate.mark_content_ready(&target, now).unwrap();
        assert_eq!(gate.readiness(&target, now), CastContentReadiness::Ready);
    }

    #[test]
    fn a_new_presentation_sequence_invalidates_prior_content_readiness() {
        let now = Instant::now();
        let first = presentation_target("cast-a", 7);
        let next = presentation_target("cast-a", 8);
        let mut gate = CastPresentationGate::default();
        gate.mark_window_presented(first.clone(), now);
        gate.mark_content_ready(&first, now).unwrap();

        gate.mark_window_presented(next.clone(), now + Duration::from_secs(1));

        assert_eq!(
            gate.readiness(&next, now + Duration::from_secs(1)),
            CastContentReadiness::ContentPending
        );
        assert!(gate
            .mark_content_ready(&first, now + Duration::from_secs(1))
            .is_err());
    }

    #[test]
    fn missing_iframe_handshake_times_out_instead_of_claiming() {
        let now = Instant::now();
        let target = presentation_target("cast-a", 7);
        let mut gate = CastPresentationGate::default();
        gate.mark_window_presented(target.clone(), now);

        assert_eq!(
            gate.readiness(
                &target,
                now + CAST_CONTENT_READY_TIMEOUT - Duration::from_millis(1)
            ),
            CastContentReadiness::ContentPending
        );
        assert_eq!(
            gate.readiness(&target, now + CAST_CONTENT_READY_TIMEOUT),
            CastContentReadiness::TimedOut
        );
        assert!(gate
            .mark_content_ready(&target, now + CAST_CONTENT_READY_TIMEOUT)
            .is_err());
    }

    #[test]
    fn stopped_or_changed_cast_rejects_late_content_ready() {
        let target = presentation_target("cast-a", 7);
        let mut status = active_media_status("", "pending");
        assert!(status.is_pending_tauri_media_target(&target));

        status.active = false;
        assert!(!status.is_pending_tauri_media_target(&target));
        status.active = true;
        status.id = "cast-b".to_string();
        assert!(!status.is_pending_tauri_media_target(&target));
        status.id = "cast-a".to_string();
        status.presentation_seq = 8;
        assert!(!status.is_pending_tauri_media_target(&target));
        status.presentation_seq = 7;
        status.presentation_status = "presented".to_string();
        assert!(!status.is_pending_tauri_media_target(&target));
    }

    #[test]
    fn content_ready_command_payload_uses_the_parent_message_contract() {
        let report: CastContentReadyReport = serde_json::from_value(serde_json::json!({
            "castId": "cast-a",
            "presentationSeq": 7,
        }))
        .unwrap();
        assert_eq!(report.cast_id, "cast-a");
        assert_eq!(report.presentation_seq, 7);
    }

    #[test]
    fn claim_requires_an_exact_active_presented_tauri_response() {
        let requested = active_media_status("", "pending");
        let exact = active_media_status("tauri", "presented");
        assert!(cast_claim_response_matches(&requested, &exact));

        let mut stopped = active_media_status("tauri", "presented");
        stopped.active = false;
        assert!(!cast_claim_response_matches(&requested, &stopped));
        let wrong_id = LocalCastStatus {
            id: "cast-b".to_string(),
            ..active_media_status("tauri", "presented")
        };
        assert!(!cast_claim_response_matches(&requested, &wrong_id));
        let wrong_seq = LocalCastStatus {
            presentation_seq: 8,
            ..active_media_status("tauri", "presented")
        };
        assert!(!cast_claim_response_matches(&requested, &wrong_seq));
        assert!(!cast_claim_response_matches(
            &requested,
            &active_media_status("tauri", "pending")
        ));
        assert!(!cast_claim_response_matches(
            &requested,
            &active_media_status("browser", "presented")
        ));
    }

    #[test]
    fn stale_sidecar_cleanup_only_matches_hashed_executables_and_temps() {
        for name in [
            "caatv-server-0123456789abcdef.exe",
            "caatv-server-ABCDEF0123456789.exe",
            "caatv-server-0123456789abcdef.tmp",
        ] {
            assert!(is_hashed_sidecar_cache_file(name), "expected match: {name}");
        }
        for name in [
            "caatv-server.exe",
            "caatv-server-0123456789abcde.exe",
            "caatv-server-0123456789abcdef.dll",
            "caatv-server-not-a-hash.exe",
            "other-0123456789abcdef.exe",
        ] {
            assert!(
                !is_hashed_sidecar_cache_file(name),
                "unexpected match: {name}"
            );
        }
    }
}
