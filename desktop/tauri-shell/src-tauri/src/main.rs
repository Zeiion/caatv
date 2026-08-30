#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

#[cfg(windows)]
use std::os::windows::process::CommandExt;
use std::{
    fs,
    io::{Read, Write},
    net::{SocketAddr, TcpStream},
    process::{Child, Command, Stdio},
    sync::{Mutex, OnceLock},
    time::Duration,
};
use tauri::{
    menu::MenuBuilder,
    tray::{MouseButton, MouseButtonState, TrayIconBuilder, TrayIconEvent},
    Manager, WebviewWindow, WindowEvent,
};

const MAIN_WINDOW: &str = "main";
fn managed_sidecar() -> &'static Mutex<Option<Child>> {
    SIDECAR_CHILD.get_or_init(|| Mutex::new(None))
}

fn stop_sidecar_impl() -> Result<(), String> {
    let mut guard = managed_sidecar().lock().map_err(to_message)?;
    if let Some(mut child) = guard.take() {
        let _ = child.kill();
        let _ = child.wait();
    }
    Ok(())
}

fn ensure_sidecar_impl() -> Result<u32, String> {
    let mut guard = managed_sidecar().lock().map_err(to_message)?;
    if let Some(child) = guard.as_mut() {
        match child.try_wait().map_err(to_message)? {
            None => return Ok(child.id()),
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

    let child = spawn_sidecar_impl()?;
    let pid = child.id();
    *guard = Some(child);
    Ok(pid)
}

fn spawn_sidecar_impl() -> Result<Child, String> {
    let sidecar_path = resolve_sidecar_path()?;
    let work_dir = sidecar_path
        .parent()
        .ok_or_else(|| "找不到内置服务目录".to_string())?;
    let parent_pid = std::process::id().to_string();
    let mut command = Command::new(&sidecar_path);
    command
        .arg("--addr")
        .arg(":4545")
        .arg("--name")
        .arg("CAATV Desktop")
        .arg("--parent-pid")
        .arg(parent_pid)
        .current_dir(work_dir)
        .stdin(Stdio::null())
        .stdout(Stdio::null())
        .stderr(Stdio::null());
    #[cfg(windows)]
    command.creation_flags(0x08000000);
    command.spawn().map_err(to_message)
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
    // Keep the executable path stable across upgrades. Windows Defender
    // Firewall keys application rules by path, so the previous content-hash
    // filename made every CAATV build look like a brand-new network program.
    let sidecar_path = sidecar_dir.join("caatv-server.exe");
    let needs_write = match fs::read(&sidecar_path) {
        Ok(existing) => existing != SIDECAR_BYTES,
        Err(_) => true,
    };

    if needs_write {
        let temp_path = sidecar_dir.join(format!("caatv-server-update-{hash:016x}.tmp"));
        fs::write(&temp_path, SIDECAR_BYTES).map_err(to_message)?;
        if sidecar_path.exists() {
            fs::remove_file(&sidecar_path).map_err(|error| {
                format!("无法更新内置服务，请先退出仍在运行的 CAATV：{}", error)
            })?;
        }
        fs::rename(&temp_path, &sidecar_path).map_err(to_message)?;
    }

    Ok(sidecar_path)
}

#[cfg(not(all(windows, target_arch = "x86_64")))]
fn extract_embedded_sidecar() -> Result<std::path::PathBuf, String> {
    Err("当前仅配置 Windows x64 内置 CAATV 服务".to_string())
}

fn local_app_data_dir() -> std::path::PathBuf {
    std::env::var_os("LOCALAPPDATA")
        .map(std::path::PathBuf::from)
        .unwrap_or_else(std::env::temp_dir)
}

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
        .write_all(
            b"GET /api/desktop-shell HTTP/1.1\r\nHost: 127.0.0.1\r\nConnection: close\r\n\r\n",
        )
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
static SIDECAR_CHILD: OnceLock<Mutex<Option<Child>>> = OnceLock::new();
#[cfg(all(windows, target_arch = "x86_64"))]
const SIDECAR_BYTES: &[u8] = include_bytes!("../binaries/caatv-server-x86_64-pc-windows-msvc.exe");

fn main() {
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
            hide_main_window
        ])
        .setup(|app| {
            setup_main_window(app.handle());
            setup_tray(app)?;
            setup_sidecar_on_startup();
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

fn setup_main_window(app: &tauri::AppHandle) {
    if let Some(window) = app.get_webview_window(MAIN_WINDOW) {
        let app_for_close = app.clone();
        window.on_window_event(move |event| {
            if let WindowEvent::CloseRequested { .. } = event {
                let _ = stop_sidecar_impl();
                app_for_close.exit(0);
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

fn show_main_window_impl(app: &tauri::AppHandle) -> Result<(), String> {
    let window = main_window(app)?;
    window.show().map_err(to_message)?;
    window.unminimize().map_err(to_message)?;
    window.set_focus().map_err(to_message)?;
    Ok(())
}

fn hide_main_window_impl(app: &tauri::AppHandle) -> Result<(), String> {
    main_window(app)?.hide().map_err(to_message)
}

fn main_window(app: &tauri::AppHandle) -> Result<WebviewWindow, String> {
    app.get_webview_window(MAIN_WINDOW)
        .ok_or_else(|| "主窗口不存在".to_string())
}

fn allowed_local_url(url: &str) -> Result<String, String> {
    let value = url.trim();
    let allowed = [
        "http://127.0.0.1:4545",
        "http://127.0.0.1:4545/",
        "http://localhost:4545",
        "http://localhost:4545/",
    ];
    if allowed.iter().any(|prefix| value == *prefix)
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

    #[test]
    fn embedded_sidecar_uses_stable_firewall_path() {
        let path = local_app_data_dir()
            .join("com.zeiion.caatv.desktop")
            .join("sidecar")
            .join("caatv-server.exe");
        assert_eq!(
            path.file_name().and_then(|value| value.to_str()),
            Some("caatv-server.exe")
        );
        assert!(!path.to_string_lossy().contains("caatv-server-update-"));
    }
}
