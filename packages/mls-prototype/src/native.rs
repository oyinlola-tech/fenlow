use crate::wire::WireDevice;
use std::collections::HashMap;
use std::panic::{catch_unwind, AssertUnwindSafe};
use std::slice;
use std::sync::{Mutex, OnceLock};
use zeroize::Zeroize;

const MAX_INPUT: usize = 16 * 1024 * 1024;

#[repr(C)]
pub struct NativeBuffer {
    pub data: *mut u8,
    pub len: usize,
}

#[derive(Default)]
struct Devices {
    next: u64,
    active: HashMap<u64, WireDevice>,
}

fn devices() -> &'static Mutex<Devices> {
    static DEVICES: OnceLock<Mutex<Devices>> = OnceLock::new();
    DEVICES.get_or_init(|| Mutex::new(Devices::default()))
}

unsafe fn input<'a>(data: *const u8, len: usize) -> Result<&'a [u8], ()> {
    if len > MAX_INPUT || (len > 0 && data.is_null()) {
        return Err(());
    }
    if len == 0 {
        return Ok(&[]);
    }
    Ok(slice::from_raw_parts(data, len))
}

fn guarded<T>(action: impl FnOnce() -> Option<T>) -> Option<T> {
    catch_unwind(AssertUnwindSafe(action)).ok().flatten()
}

#[no_mangle]
pub unsafe extern "C" fn fenlow_mls_open(
    identity: *const u8,
    identity_len: usize,
    snapshot: *const u8,
    snapshot_len: usize,
    key: *const u8,
    key_len: usize,
) -> u64 {
    guarded(|| {
        let identity = input(identity, identity_len).ok()?;
        let snapshot = input(snapshot, snapshot_len).ok()?;
        let key = input(key, key_len).ok()?;
        let device = if snapshot.is_empty() {
            if identity.is_empty() {
                return None;
            }
            WireDevice::new(identity)
        } else {
            WireDevice::restore(key, snapshot).ok()?
        };
        let mut devices = devices().lock().ok()?;
        let id = devices.next.checked_add(1)?;
        devices.next = id;
        devices.active.insert(id, device);
        Some(id)
    })
    .unwrap_or(0)
}

#[no_mangle]
pub unsafe extern "C" fn fenlow_mls_call(
    handle: u64,
    operation: u32,
    data: *const u8,
    len: usize,
    key: *const u8,
    key_len: usize,
    output: *mut NativeBuffer,
) -> i32 {
    if output.is_null() {
        return -1;
    }
    *output = NativeBuffer {
        data: std::ptr::null_mut(),
        len: 0,
    };
    guarded(|| {
        let data = input(data, len).ok()?;
        let key = input(key, key_len).ok()?;
        let mut devices = devices().lock().ok()?;
        let device = devices.active.get_mut(&handle)?;
        let result = match operation {
            1 => device.create_group().map(|_| Vec::new()),
            2 => device.add_member(data).and_then(|addition| {
                let size = u32::try_from(addition.commit.len()).map_err(|_| "commit too large")?;
                let mut bytes = size.to_be_bytes().to_vec();
                bytes.extend(addition.commit);
                bytes.extend(addition.welcome);
                Ok(bytes)
            }),
            3 => device.join(data).map(|_| Vec::new()),
            4 => device.encrypt(data),
            5 => device.receive(data).map(|value| match value {
                Some(message) => {
                    let mut bytes = vec![1];
                    bytes.extend(message);
                    bytes
                }
                None => vec![0],
            }),
            6 => device.snapshot(key),
            7 => device.key_package(),
            8 => data
                .try_into()
                .map(u32::from_be_bytes)
                .map_err(|_| "invalid member index")
                .and_then(|index| device.remove_member(index)),
            _ => return None,
        }
        .ok()?;
        if !result.is_empty() {
            let len = result.len();
            let data = Box::into_raw(result.into_boxed_slice()) as *mut u8;
            *output = NativeBuffer { data, len };
        }
        Some(())
    })
    .map(|_| 0)
    .unwrap_or(-1)
}

#[no_mangle]
pub extern "C" fn fenlow_mls_close(handle: u64) {
    let _ = guarded(|| {
        devices().lock().ok()?.active.remove(&handle);
        Some(())
    });
}

#[no_mangle]
pub unsafe extern "C" fn fenlow_mls_free(buffer: NativeBuffer) {
    if !buffer.data.is_null() && buffer.len > 0 {
        let mut bytes = Box::from_raw(std::ptr::slice_from_raw_parts_mut(buffer.data, buffer.len));
        bytes.zeroize();
    }
}
