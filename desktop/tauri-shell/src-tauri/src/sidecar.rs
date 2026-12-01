use std::{
    fs::{self, OpenOptions},
    io::{self, Read, Write},
    path::{Path, PathBuf},
    time::{SystemTime, UNIX_EPOCH},
};

const SIDECAR_BYTES: &[u8] = include_bytes!(env!("CAATV_SIDECAR_PATH"));
const APP_ID: &str = "com.zeiion.caatv.desktop";

// A quiet restart must preserve the last failure. Drain the entire pipe even
// after the size limit so the child cannot block on a full stderr buffer.
pub fn capture_stderr(mut input: impl Read, path: &Path, pid: u32) {
    let mut prefix = Vec::new();
    let _ = (&mut input).take(64 * 1024).read_to_end(&mut prefix);
    if !prefix.is_empty() {
        if let Ok(mut file) = fs::File::create(path) {
            let _ = writeln!(file, "pid={pid}");
            let _ = file.write_all(&prefix);
        }
    }
    let _ = io::copy(&mut input, &mut io::sink());
}

pub fn data_dir() -> Result<PathBuf, String> {
    #[cfg(windows)]
    let base = std::env::var_os("LOCALAPPDATA").map(PathBuf::from);
    #[cfg(target_os = "macos")]
    let base = std::env::var_os("HOME")
        .map(|home| PathBuf::from(home).join("Library/Application Support"));
    #[cfg(all(unix, not(target_os = "macos")))]
    let base = std::env::var_os("XDG_DATA_HOME")
        .map(PathBuf::from)
        .filter(|path| path.is_absolute())
        .or_else(|| std::env::var_os("HOME").map(|home| PathBuf::from(home).join(".local/share")));
    base.map(|base| base.join(APP_ID).join("sidecar"))
        .ok_or_else(|| "无法确定当前用户的数据目录".to_string())
}

fn binary_name() -> &'static str {
    if cfg!(windows) {
        "caatv-server.exe"
    } else {
        "caatv-server"
    }
}

pub fn extract_embedded_sidecar(directory: &Path) -> Result<PathBuf, String> {
    install(directory, SIDECAR_BYTES).map_err(|error| sidecar_io_message("无法准备内置服务", error))
}

pub fn sidecar_io_message(action: &str, error: std::io::Error) -> String {
    #[cfg(windows)]
    if let Some(code @ (225 | 226)) = error.raw_os_error() {
        return format!("Windows 安全防护已阻止内置服务（系统错误 {code}）。请在 Windows 安全中心的「保护历史记录」查看详情。安装经核验的更新后可点刷新重试。");
    }
    format!("{action}：{error}")
}

// Keep a stable executable path for firewall rules. Failed replacement leaves
// the previous executable intact; Unix permissions are restored on every run.
fn install(directory: &Path, bytes: &[u8]) -> std::io::Result<PathBuf> {
    fs::create_dir_all(directory)?;
    let destination = directory.join(binary_name());
    match fs::read(&destination) {
        Ok(existing) if existing == bytes => {
            executable_permissions(&destination)?;
            return Ok(destination);
        }
        #[cfg(windows)]
        Err(error) if matches!(error.raw_os_error(), Some(225 | 226)) => return Err(error),
        _ => {}
    }
    let nonce = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .unwrap_or_default()
        .as_nanos();
    let temporary = directory.join(format!(".caatv-update-{}-{nonce}", std::process::id()));
    let result = (|| {
        let mut options = OpenOptions::new();
        options.write(true).create_new(true);
        #[cfg(unix)]
        {
            use std::os::unix::fs::OpenOptionsExt;
            options.mode(0o700);
        }
        let mut file = options.open(&temporary)?;
        file.write_all(bytes)?;
        file.sync_all()?;
        drop(file);
        executable_permissions(&temporary)?;
        fs::rename(&temporary, &destination)?;
        Ok(destination)
    })();
    if result.is_err() {
        let _ = fs::remove_file(&temporary);
    }
    result
}

fn executable_permissions(path: &Path) -> std::io::Result<()> {
    #[cfg(unix)]
    {
        use std::os::unix::fs::PermissionsExt;
        fs::set_permissions(path, fs::Permissions::from_mode(0o700))?;
    }
    #[cfg(not(unix))]
    let _ = path;
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    struct TestDir(PathBuf);
    impl TestDir {
        fn new() -> Self {
            let root = std::env::temp_dir();
            let pid = std::process::id();
            for suffix in 0u64.. {
                let path = root.join(format!("caatv-sidecar-test-{pid}-{suffix}"));
                match fs::create_dir(&path) {
                    Ok(()) => return Self(path),
                    Err(error) if error.kind() == std::io::ErrorKind::AlreadyExists => continue,
                    Err(error) => panic!(
                        "could not create test directory {}: {error}",
                        path.display()
                    ),
                }
            }
            unreachable!("exhausted test directory names")
        }
    }
    impl Drop for TestDir {
        fn drop(&mut self) {
            let _ = fs::remove_dir_all(&self.0);
        }
    }

    #[test]
    fn stderr_capture_keeps_the_cause_across_quiet_restarts_and_limits_size() {
        let dir = TestDir::new();
        let path = dir.0.join("stderr.log");
        let data = vec![b'A'; 128 * 1024];
        let mut input = io::Cursor::new(data);
        capture_stderr(&mut input, &path, 321);
        assert_eq!(input.position(), 128 * 1024);
        capture_stderr(io::empty(), &path, 654);
        let stored = fs::read(path).unwrap();
        assert!(stored.starts_with(b"pid=321\nAAAA"));
        assert_eq!(stored.len(), b"pid=321\n".len() + 64 * 1024);
    }

    #[test]
    fn install_updates_one_stable_executable_without_leaking_temporary_files() {
        let directory = TestDir::new();
        let first = install(&directory.0, b"old").unwrap();
        let second = install(&directory.0, b"new").unwrap();
        assert_eq!(first, second);
        assert_eq!(second.file_name().unwrap(), binary_name());
        assert_eq!(fs::read(&second).unwrap(), b"new");
        assert_eq!(fs::read_dir(&directory.0).unwrap().count(), 1);
        assert_eq!(install(&directory.0, b"new").unwrap(), second);
        #[cfg(unix)]
        {
            use std::os::unix::fs::PermissionsExt;
            fs::set_permissions(&second, fs::Permissions::from_mode(0o600)).unwrap();
            install(&directory.0, b"new").unwrap();
            assert_eq!(
                fs::metadata(&second).unwrap().permissions().mode() & 0o777,
                0o700
            );
        }
    }

    #[test]
    fn embedded_service_is_executable_on_the_build_platform() {
        let directory = TestDir::new();
        let executable = install(&directory.0, SIDECAR_BYTES).unwrap();
        let output = std::process::Command::new(executable)
            .arg("-h")
            .output()
            .unwrap();
        assert!(output.status.success());
        assert!(String::from_utf8_lossy(&output.stderr).contains("disable-network-services"));
    }

    #[test]
    fn failed_replacement_preserves_existing_destination_and_cleans_temporary_file() {
        let directory = TestDir::new();
        fs::create_dir_all(directory.0.join(binary_name())).unwrap();
        fs::write(directory.0.join(binary_name()).join("sentinel"), b"keep").unwrap();
        assert!(install(&directory.0, b"new").is_err());
        assert_eq!(
            fs::read(directory.0.join(binary_name()).join("sentinel")).unwrap(),
            b"keep"
        );
        assert_eq!(fs::read_dir(&directory.0).unwrap().count(), 1);
    }
}
