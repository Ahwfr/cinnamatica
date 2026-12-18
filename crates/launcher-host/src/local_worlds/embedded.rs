//! Hosts one flat experimental world in the linked iOS Go archive.

use std::{
    ffi::{CString, c_char, c_int},
    os::unix::ffi::OsStrExt,
    sync::{Arc, Mutex, OnceLock},
    thread,
    time::Duration,
};

use crossbeam_channel::{Receiver, Sender};
use launcher::local_worlds::options::WorldOption;

use super::{
    Cancel, lock,
    process::{HostGrant, Instance, Runner, StartSpec},
    world::{WorldError, failed, wire_name},
};

unsafe extern "C" {
    fn CinnabarOfflineWorldStart(
        dir: *const c_char,
        name: *const c_char,
        mode: *const c_char,
        difficulty: *const c_char,
        multiplayer: c_int,
    ) -> c_int;
    fn CinnabarOfflineWorldStop(port: c_int) -> c_int;
}

pub(super) struct EmbeddedRunner;

impl Runner for EmbeddedRunner {
    fn start(&self, spec: &StartSpec, cancel: &Cancel) -> Result<Arc<dyn Instance>, WorldError> {
        if cancel.is_cancelled() {
            return Err(WorldError::Cancelled);
        }
        if spec.world.backend != bridge::Backend::EmbeddedOffline {
            return Err(WorldError::BackendUnavailable);
        }
        let dir = CString::new(spec.dir.join("embedded").as_os_str().as_bytes())
            .map_err(|_| failed("embedded world path contains NUL"))?;
        let name = CString::new(spec.world.name.as_str())
            .map_err(|_| failed("embedded world name contains NUL"))?;
        let mode = CString::new(wire_name(spec.world.game_mode))
            .map_err(|_| failed("embedded game mode contains NUL"))?;
        let difficulty = CString::new(wire_name(spec.world.difficulty))
            .map_err(|_| failed("embedded difficulty contains NUL"))?;
        let multiplayer = spec.world.options.enabled(WorldOption::Multiplayer);
        // SAFETY: Go copies the C strings while they are alive; it returns after bind.
        let raw = unsafe {
            CinnabarOfflineWorldStart(
                dir.as_ptr(),
                name.as_ptr(),
                mode.as_ptr(),
                difficulty.as_ptr(),
                c_int::from(multiplayer),
            )
        };
        let port = u16::try_from(raw)
            .ok()
            .filter(|port| *port != 0)
            .ok_or_else(|| failed("the private embedded world did not start"))?;
        let (request, stop) = crossbeam_channel::bounded::<()>(0);
        let (running, exited) = crossbeam_channel::bounded::<()>(0);
        let result = Arc::new(OnceLock::new());
        let finished = Arc::clone(&result);
        let spawned = thread::Builder::new()
            .name("ios-offline-world-save".into())
            .spawn(move || {
                let _ = stop.recv();
                // SAFETY: this prepared worker is the sole owner of this stop request.
                let success = unsafe { CinnabarOfflineWorldStop(raw) } == 1;
                let _ = finished.set(success);
                drop(running);
            });
        if let Err(error) = spawned {
            // SAFETY: no worker took ownership; release this opened backend here.
            unsafe { CinnabarOfflineWorldStop(raw) };
            return Err(failed(format!(
                "spawn embedded world's stop worker: {error}"
            )));
        }
        Ok(Arc::new(EmbeddedInstance {
            address: format!("127.0.0.1:{port}"),
            request: Mutex::new(Some(request)),
            exited,
            result,
            max_players: if multiplayer {
                bridge::contract::HOSTED_WORLD_MAX_PLAYERS
            } else {
                1
            },
        }))
    }

    fn host_grant(&self) -> HostGrant {
        HostGrant::None
    }
}

struct EmbeddedInstance {
    address: String,
    request: Mutex<Option<Sender<()>>>,
    exited: Receiver<()>,
    result: Arc<OnceLock<bool>>,
    max_players: u32,
}

impl Instance for EmbeddedInstance {
    fn address(&self) -> &str {
        &self.address
    }

    fn request_stop(&self) {
        drop(lock(&self.request).take());
    }

    fn stop(&self, timeout: Duration) -> Result<(), String> {
        self.request_stop();
        if self.exited.recv_timeout(timeout) == Err(crossbeam_channel::RecvTimeoutError::Timeout) {
            // Embedded processing cannot be killed without killing the app. Go rejects
            // new starts until this world finishes saving.
            return Err("offline world is still saving".into());
        }
        if self.exited_cleanly() {
            Ok(())
        } else {
            Err("offline world did not close cleanly".into())
        }
    }

    fn exited(&self) -> Receiver<()> {
        self.exited.clone()
    }
    fn exited_cleanly(&self) -> bool {
        self.result.get() == Some(&true)
    }
    fn max_players(&self) -> Option<u32> {
        Some(self.max_players)
    }
    fn grant_host(&self, _: Option<&str>, _: &Cancel) -> Result<(), WorldError> {
        Err(WorldError::BackendUnavailable)
    }
}
