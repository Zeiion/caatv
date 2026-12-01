use super::*;
use std::{
    net::TcpListener,
    process::{Command, Stdio},
    thread,
};

struct Fixture(Supervisor);

impl Fixture {
    fn new() -> Self {
        let port = TcpListener::bind("127.0.0.1:0")
            .unwrap()
            .local_addr()
            .unwrap();
        let root = std::env::temp_dir().join(format!(
            "caatv-supervisor-{}-{}",
            std::process::id(),
            port.port()
        ));
        fs::create_dir(&root).unwrap();
        Self(Supervisor::new(root, port, spawn_isolated))
    }
}

impl Drop for Fixture {
    fn drop(&mut self) {
        self.0.stop(true).unwrap();
        self.0.owner.take();
        fs::remove_dir_all(&self.0.directory).unwrap();
    }
}

fn spawn_isolated(directory: &Path, address: SocketAddr) -> Result<Child, String> {
    Command::new(crate::sidecar::extract_embedded_sidecar(directory)?)
        .arg("--addr")
        .arg(address.to_string())
        .arg("--disable-network-services")
        .arg("--parent-pid")
        .arg(std::process::id().to_string())
        .current_dir(directory)
        .stdout(Stdio::null())
        .stderr(Stdio::null())
        .spawn()
        .map_err(|e| e.to_string())
}

fn wait_until(mut condition: impl FnMut() -> bool) {
    let deadline = Instant::now() + Duration::from_secs(15);
    while !condition() {
        assert!(
            Instant::now() < deadline,
            "sidecar did not reach the expected state"
        );
        thread::sleep(Duration::from_millis(30));
    }
}

#[test]
fn background_thread_recovers_without_a_webview() {
    let fixture = Fixture::new();
    let address = fixture.0.address;
    let service = crate::Service::new(std::sync::Mutex::new(Supervisor::new(
        fixture.0.directory.clone(),
        address,
        spawn_isolated,
    )));
    struct Shutdown<'a>(&'a crate::Service);
    impl Drop for Shutdown<'_> {
        fn drop(&mut self) {
            self.0.lock().unwrap().stop(true).unwrap();
        }
    }
    thread::scope(|scope| {
        let worker = service.clone();
        scope.spawn(move || crate::run_supervisor(worker));
        let _shutdown = Shutdown(&service);
        wait_until(|| healthy(address));
        let first = {
            let mut state = service.lock().unwrap();
            let child = state.child.as_mut().unwrap();
            let pid = child.id();
            child.kill().unwrap();
            pid
        };
        wait_until(|| {
            let status = service.lock().unwrap().status();
            status.restarts == 1 && status.pid != Some(first) && healthy(address)
        });
    });
    assert!(!healthy(address));
}

#[test]
fn killed_sidecar_recovers_with_backoff_and_user_stop_cancels_retry() {
    let mut fixture = Fixture::new();
    let s = &mut fixture.0;
    let mut now = Instant::now();
    s.tick(now);
    for delay in [2, 4, 8, 16, 32, 60, 60] {
        wait_until(|| healthy(s.address));
        let child = s.child.as_mut().unwrap();
        let pid = child.id();
        child.kill().unwrap();
        child.wait().unwrap();
        s.tick(now);
        assert_eq!(s.phase, Phase::Backoff);
        assert!(s.last_exit.contains(&pid.to_string()));
        assert_eq!(s.next_check, now + Duration::from_secs(delay));
        s.tick(s.next_check - Duration::from_millis(1));
        assert!(s.child.is_none());
        now = s.next_check;
        s.tick(now);
        assert_ne!(s.child.as_ref().unwrap().id(), pid);
    }
    wait_until(|| healthy(s.address));
    now += PROBE_INTERVAL;
    s.tick(now);
    now += STABLE_INTERVAL;
    s.tick(now);
    assert_eq!(s.failures, 0);
    assert_eq!(s.status().restarts, 7);
    assert!(fs::read_to_string(s.status().log_path)
        .unwrap()
        .contains("意外退出"));
    let child = s.child.as_mut().unwrap();
    child.kill().unwrap();
    child.wait().unwrap();
    s.tick(now);
    assert_eq!(s.phase, Phase::Backoff);
    s.stop(false).unwrap();
    assert!(s.retry_if_offline().is_err());
    s.tick(now + STABLE_INTERVAL);
    assert!(s.child.is_none());
    let restarted = s.restart().unwrap();
    assert_eq!(s.retry_if_offline().unwrap(), restarted);
    wait_until(|| healthy(s.address));
    s.stop(true).unwrap();
    assert!(s.restart().is_err());
    s.tick(now + STABLE_INTERVAL);
    assert!(s.child.is_none() && !healthy(s.address));
    assert!(fs::read_to_string(s.status().log_path)
        .unwrap()
        .contains("桌面退出"));
}

#[cfg(unix)]
#[test]
fn suspended_sidecar_survives_transient_stall_but_is_replaced_after_three_misses() {
    let mut fixture = Fixture::new();
    let s = &mut fixture.0;
    let start = Instant::now();
    s.tick(start);
    let pid = s.child.as_ref().unwrap().id();
    let signal = |name| {
        assert!(Command::new("kill")
            .arg(name)
            .arg(pid.to_string())
            .status()
            .unwrap()
            .success())
    };
    wait_until(|| healthy(s.address));
    signal("-STOP");
    s.tick(start + PROBE_INTERVAL);
    assert_eq!(s.misses, 0, "startup grace");
    let mut now = start + STARTUP_GRACE;
    s.tick(now);
    assert_eq!(s.misses, 1);
    signal("-CONT");
    wait_until(|| healthy(s.address));
    now += PROBE_INTERVAL;
    s.tick(now);
    assert_eq!(s.misses, 0);
    signal("-STOP");
    for expected in [1, 2] {
        now += PROBE_INTERVAL;
        s.tick(now);
        assert_eq!(s.misses, expected);
        assert_eq!(s.child.as_ref().unwrap().id(), pid);
    }
    now += PROBE_INTERVAL;
    s.tick(now);
    assert_eq!(s.phase, Phase::Backoff);
    assert!(s.last_exit.contains("连续三次本机健康检查无响应"));
    s.tick(s.next_check);
    wait_until(|| healthy(s.address));
    assert_ne!(s.child.as_ref().unwrap().id(), pid);
}

#[test]
fn external_listener_and_second_supervisor_are_never_terminated() {
    let mut fixture = Fixture::new();
    let primary = &mut fixture.0;
    let mut second = Supervisor::new(primary.directory.clone(), primary.address, spawn_isolated);
    let external = TcpListener::bind(primary.address).unwrap();
    let now = Instant::now();
    primary.tick(now);
    second.tick(now);
    assert_eq!(primary.phase, Phase::External);
    assert_eq!(second.phase, Phase::Secondary);
    assert!(primary.restart().is_err() && second.restart().is_err());
    primary.stop(false).unwrap();
    assert!(TcpStream::connect(primary.address).is_ok());
    drop(external);
    primary.tick(now + STABLE_INTERVAL);
    second.tick(now + STABLE_INTERVAL);
    assert!(primary.child.is_none() && second.child.is_none());
    primary.restart().unwrap();
    wait_until(|| healthy(primary.address));
    assert!(second.restart().is_err());
    second.stop(true).unwrap();
    assert!(healthy(primary.address));
}

#[test]
fn external_port_must_stay_free_before_takeover_and_user_stop_is_sticky() {
    let mut fixture = Fixture::new();
    let s = &mut fixture.0;
    let mut now = Instant::now();
    let external = TcpListener::bind(s.address).unwrap();
    s.tick(now);
    drop(external);
    for _ in 0..2 {
        now += PROBE_INTERVAL;
        s.tick(now);
        assert!(s.child.is_none());
    }
    let external = TcpListener::bind(s.address).unwrap();
    now += PROBE_INTERVAL;
    s.tick(now);
    drop(external);
    for _ in 0..3 {
        now += PROBE_INTERVAL;
        s.tick(now);
    }
    wait_until(|| healthy(s.address));
    s.stop(false).unwrap();
    assert!(s.last_exit.contains("用户停止"));
    s.tick(now + STABLE_INTERVAL);
    assert!(s.retry_if_offline().is_err());
    assert!(!healthy(s.address));
}

#[test]
fn supervisor_logs_keep_only_two_bounded_files() {
    let fixture = Fixture::new();
    let directory = &fixture.0.directory;
    for i in 0..256 {
        append_event(directory, &format!("{i} {}", "诊".repeat(512))).unwrap();
    }
    for name in ["supervisor.log", "supervisor.log.1"] {
        assert!(fs::metadata(directory.join(name)).unwrap().len() <= LOG_LIMIT);
    }
    assert_eq!(fs::read_dir(directory).unwrap().count(), 2);
    assert!(fs::read_to_string(directory.join("supervisor.log"))
        .unwrap()
        .contains("255 "));
}
