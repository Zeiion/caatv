use serde::Serialize;
use std::{
    fs::{self, File, OpenOptions},
    io::{self, Read, Write},
    net::{SocketAddr, TcpListener, TcpStream},
    path::{Path, PathBuf},
    process::{Child, ExitStatus},
    time::{Duration, Instant, SystemTime, UNIX_EPOCH},
};

const PROBE_INTERVAL: Duration = Duration::from_secs(5);
const STARTUP_GRACE: Duration = Duration::from_secs(20);
const STABLE_INTERVAL: Duration = Duration::from_secs(60);
const PROBE_TIMEOUT: Duration = Duration::from_millis(750);
const MISS_LIMIT: u8 = 3;
const LOG_LIMIT: u64 = 64 * 1024;

#[derive(Clone, Copy, PartialEq, Eq, Debug, Serialize)]
#[serde(rename_all = "camelCase")]
pub enum Phase {
    Starting,
    Running,
    Backoff,
    External,
    Secondary,
    Stopped,
}

#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Status {
    phase: Phase,
    pid: Option<u32>,
    restarts: u64,
    message: String,
    last_exit: String,
    log_path: PathBuf,
}

type Spawn = fn(&Path, SocketAddr) -> Result<Child, String>;

pub struct Supervisor {
    directory: PathBuf,
    address: SocketAddr,
    spawn: Spawn,
    owner: Option<File>,
    child: Option<Child>,
    phase: Phase,
    quitting: bool,
    next_check: Instant,
    grace_until: Instant,
    healthy_since: Option<Instant>,
    misses: u8,
    failures: u32,
    starts: u64,
    message: String,
    last_exit: String,
}

impl Supervisor {
    pub fn new(directory: PathBuf, address: SocketAddr, spawn: Spawn) -> Self {
        let now = Instant::now();
        Self {
            directory,
            address,
            spawn,
            owner: None,
            child: None,
            phase: Phase::Starting,
            quitting: false,
            next_check: now,
            grace_until: now,
            healthy_since: None,
            misses: 0,
            failures: 0,
            starts: 0,
            message: String::new(),
            last_exit: String::new(),
        }
    }

    pub fn is_quitting(&self) -> bool {
        self.quitting
    }

    pub fn status(&self) -> Status {
        Status {
            phase: self.phase,
            pid: self.child.as_ref().map(Child::id),
            restarts: self.starts.saturating_sub(1),
            message: self.message.clone(),
            last_exit: self.last_exit.clone(),
            log_path: self.directory.join("supervisor.log"),
        }
    }

    pub fn tick(&mut self, now: Instant) {
        if self.quitting || matches!(self.phase, Phase::Stopped | Phase::Secondary) {
            return;
        }
        if let Some(child) = self.child.as_mut() {
            let pid = child.id();
            match child.try_wait() {
                Ok(Some(status)) => {
                    self.child = None;
                    self.record_exit(pid, status, "意外退出");
                    self.retry(now, self.last_exit.clone());
                    return;
                }
                Err(err) => {
                    if now >= self.next_check {
                        self.retry(now, format!("读取受管进程状态失败：{err}"));
                    }
                    return;
                }
                Ok(None) => {}
            }
        }
        if now < self.next_check {
            return;
        }
        if self.child.is_none() {
            let _ = self.start(now);
            return;
        }

        self.next_check = now + PROBE_INTERVAL;
        if healthy(self.address) {
            self.misses = 0;
            self.phase = Phase::Running;
            self.message.clear();
            if now.duration_since(*self.healthy_since.get_or_insert(now)) >= STABLE_INTERVAL {
                self.failures = 0;
            }
        } else {
            self.healthy_since = None;
            if now < self.grace_until {
                return;
            }
            self.misses = self.misses.saturating_add(1);
            if self.misses >= MISS_LIMIT {
                let reason = "连续三次本机健康检查无响应";
                let message = match self.terminate(reason) {
                    Ok(()) => self.last_exit.clone(),
                    Err(err) => format!("{reason}，{err}"),
                };
                self.retry(now, message);
            }
        }
    }

    fn start(&mut self, now: Instant) -> Result<u32, String> {
        if self.owner.is_none() {
            match acquire_owner(&self.directory) {
                Ok(Some(lock)) => self.owner = Some(lock),
                Ok(None) => {
                    self.phase = Phase::Secondary;
                    self.message = "本机服务由另一桌面实例管理".into();
                    return Err(self.message.clone());
                }
                Err(err) => {
                    self.retry(now, format!("无法取得服务管理锁：{err}"));
                    return Err(self.message.clone());
                }
            }
        }
        // A full accept queue can time out while an external listener is still
        // alive. Windows may also time out connecting to an unused loopback port.
        let port_available = match TcpStream::connect_timeout(&self.address, PROBE_TIMEOUT) {
            Ok(_) => false,
            Err(err) if err.kind() == io::ErrorKind::ConnectionRefused => true,
            Err(_) => TcpListener::bind(self.address).is_ok(),
        };
        if !port_available {
            let reason = format!("{} 端口被占用或未能确认可用", self.address);
            if self.phase != Phase::External {
                self.log(&reason);
            }
            self.phase = Phase::External;
            self.message = reason;
            self.misses = 0;
            self.next_check = now + PROBE_INTERVAL;
            return Err(self.message.clone());
        }
        if self.phase == Phase::External {
            self.misses = self.misses.saturating_add(1);
            if self.misses < MISS_LIMIT {
                self.next_check = now + PROBE_INTERVAL;
                return Err(self.message.clone());
            }
        }
        match (self.spawn)(&self.directory, self.address) {
            Ok(child) => {
                let pid = child.id();
                self.child = Some(child);
                self.starts += 1;
                self.misses = 0;
                self.healthy_since = None;
                self.grace_until = now + STARTUP_GRACE;
                self.next_check = now + Duration::from_secs(1);
                self.phase = Phase::Starting;
                self.message.clear();
                self.log(&format!("启动受管服务 pid={pid}"));
                Ok(pid)
            }
            Err(reason) => {
                self.retry(now, reason);
                Err(self.message.clone())
            }
        }
    }

    fn retry(&mut self, now: Instant, reason: String) {
        let seconds = (2u64 << self.failures.min(5)).min(60);
        self.failures = self.failures.saturating_add(1);
        self.next_check = now + Duration::from_secs(seconds);
        self.phase = Phase::Backoff;
        self.message = format!("{reason}，{seconds} 秒后重试");
        self.log(&self.message);
    }

    pub fn retry_if_offline(&mut self) -> Result<u32, String> {
        if self.quitting || self.phase == Phase::Stopped {
            return Err(self.message.clone());
        }
        if let Some(child) = self.child.as_ref() {
            return Ok(child.id());
        }
        self.phase = Phase::Starting;
        self.start(Instant::now())
    }

    pub fn restart(&mut self) -> Result<u32, String> {
        if self.quitting {
            return Err("桌面端正在退出".into());
        }
        self.terminate("用户重启")?;
        self.phase = Phase::Starting;
        self.failures = 0;
        self.start(Instant::now())
    }

    pub fn stop(&mut self, quitting: bool) -> Result<(), String> {
        self.quitting |= quitting;
        self.phase = Phase::Stopped;
        self.message = "本机服务已停止".into();
        self.terminate(if self.quitting {
            "桌面退出"
        } else {
            "用户停止"
        })
    }

    fn terminate(&mut self, reason: &str) -> Result<(), String> {
        let Some(child) = self.child.as_mut() else {
            return Ok(());
        };
        let pid = child.id();
        let (status, reason) = match child.try_wait() {
            Ok(Some(status)) => (status, "意外退出"),
            Ok(None) => {
                if let Err(err) = child.kill() {
                    if child.try_wait().map_err(|e| e.to_string())?.is_none() {
                        return Err(format!("停止受管进程失败：{err}"));
                    }
                }
                (child.wait().map_err(|e| e.to_string())?, reason)
            }
            Err(err) => return Err(err.to_string()),
        };
        self.child = None;
        self.record_exit(pid, status, reason);
        Ok(())
    }

    fn record_exit(&mut self, pid: u32, status: ExitStatus, reason: &str) {
        self.last_exit = format!("受管服务 pid={pid} {reason}（{status}）");
        self.log(&self.last_exit);
    }

    fn log(&self, message: &str) {
        if self.owner.is_some() {
            if let Err(err) = append_event(&self.directory, message) {
                eprintln!("写入服务监督日志失败：{err}");
            }
        }
    }
}

fn acquire_owner(directory: &Path) -> io::Result<Option<File>> {
    fs::create_dir_all(directory)?;
    let lock = OpenOptions::new()
        .create(true)
        .truncate(false)
        .read(true)
        .write(true)
        .open(directory.join("supervisor.lock"))?;
    match lock.try_lock() {
        Ok(()) => Ok(Some(lock)),
        Err(fs::TryLockError::WouldBlock) => Ok(None),
        Err(fs::TryLockError::Error(err)) => Err(err),
    }
}

fn append_event(directory: &Path, message: &str) -> io::Result<()> {
    let timestamp = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .unwrap_or_default()
        .as_secs();
    let line = format!(
        "{timestamp} {}\n",
        message
            .chars()
            .take(512)
            .collect::<String>()
            .replace(['\r', '\n'], " ")
    );
    let path = directory.join("supervisor.log");
    if fs::metadata(&path).is_ok_and(|m| m.len() + line.len() as u64 > LOG_LIMIT) {
        fs::rename(&path, directory.join("supervisor.log.1"))?;
    }
    OpenOptions::new()
        .create(true)
        .append(true)
        .open(path)?
        .write_all(line.as_bytes())
}

fn healthy(address: SocketAddr) -> bool {
    fn probe(address: SocketAddr) -> io::Result<bool> {
        let mut stream = TcpStream::connect_timeout(&address, PROBE_TIMEOUT)?;
        stream.set_write_timeout(Some(PROBE_TIMEOUT))?;
        stream.write_all(
            b"GET /api/healthz HTTP/1.1\r\nHost: 127.0.0.1\r\nConnection: close\r\n\r\n",
        )?;
        // Enforce one overall read deadline even for a slow partial response.
        let deadline = Instant::now() + PROBE_TIMEOUT;
        let mut prefix = [0; 13];
        let mut filled = 0;
        while filled < prefix.len() {
            let remaining = deadline.saturating_duration_since(Instant::now());
            if remaining.is_zero() {
                return Ok(false);
            }
            stream.set_read_timeout(Some(remaining))?;
            let n = stream.read(&mut prefix[filled..])?;
            if n == 0 {
                return Ok(false);
            }
            filled += n;
        }
        Ok(&prefix == b"HTTP/1.1 204 ")
    }
    probe(address).unwrap_or(false)
}

#[cfg(test)]
mod tests;
