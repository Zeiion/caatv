#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

use tauri::{
    menu::MenuBuilder,
    tray::{MouseButton, MouseButtonState, TrayIconBuilder, TrayIconEvent},
    Manager, WebviewWindow, WindowEvent,
};

const MAIN_WINDOW: &str = "main";
#[cfg(windows)]
const AUTOSTART_NAME: &str = "CAATV Desktop";

fn main() {
    tauri::Builder::default()
        .plugin(tauri_plugin_shell::init())
        .invoke_handler(tauri::generate_handler![
            get_runtime_platform,
            get_autostart_enabled,
            set_autostart_enabled,
            show_main_window,
            hide_main_window
        ])
        .setup(|app| {
            setup_main_window(app.handle());
            setup_tray(app)?;
            Ok(())
        })
        .run(tauri::generate_context!())
        .expect("error while running CAATV desktop shell");
}

fn setup_main_window(app: &tauri::AppHandle) {
    if let Some(window) = app.get_webview_window(MAIN_WINDOW) {
        let window_for_close = window.clone();
        window.on_window_event(move |event| {
            if let WindowEvent::CloseRequested { api, .. } = event {
                api.prevent_close();
                let _ = window_for_close.hide();
            }
        });
    }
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
            "quit" => app.exit(0),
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
    use std::process::Command;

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
