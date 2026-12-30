use crate::wire::WireDevice;
use wasm_bindgen::prelude::*;

#[wasm_bindgen]
pub struct BrowserDevice {
    inner: WireDevice,
}

#[wasm_bindgen]
pub struct BrowserAddition {
    commit: Vec<u8>,
    welcome: Vec<u8>,
}

#[wasm_bindgen]
impl BrowserAddition {
    #[wasm_bindgen(getter)]
    pub fn commit(&self) -> Vec<u8> {
        self.commit.clone()
    }

    #[wasm_bindgen(getter)]
    pub fn welcome(&self) -> Vec<u8> {
        self.welcome.clone()
    }
}

fn js_error(message: &'static str) -> JsValue {
    JsValue::from_str(message)
}

#[wasm_bindgen]
impl BrowserDevice {
    #[wasm_bindgen(constructor)]
    pub fn new(identity: &[u8]) -> Self {
        Self {
            inner: WireDevice::new(identity),
        }
    }

    pub fn snapshot(&self, storage_key: &[u8]) -> Result<Vec<u8>, JsValue> {
        self.inner.snapshot(storage_key).map_err(js_error)
    }

    pub fn restore(storage_key: &[u8], snapshot: &[u8]) -> Result<BrowserDevice, JsValue> {
        WireDevice::restore(storage_key, snapshot)
            .map(|inner| BrowserDevice { inner })
            .map_err(js_error)
    }

    pub fn key_package(&self) -> Result<Vec<u8>, JsValue> {
        self.inner.key_package().map_err(js_error)
    }

    pub fn create_group(&mut self) -> Result<(), JsValue> {
        self.inner.create_group().map_err(js_error)
    }

    pub fn add_member(&mut self, package: &[u8]) -> Result<BrowserAddition, JsValue> {
        let addition = self.inner.add_member(package).map_err(js_error)?;
        Ok(BrowserAddition {
            commit: addition.commit,
            welcome: addition.welcome,
        })
    }

    pub fn remove_member(&mut self, index: u32) -> Result<Vec<u8>, JsValue> {
        self.inner.remove_member(index).map_err(js_error)
    }

    pub fn join(&mut self, welcome: &[u8]) -> Result<(), JsValue> {
        self.inner.join(welcome).map_err(js_error)
    }

    pub fn encrypt(&mut self, plaintext: &[u8]) -> Result<Vec<u8>, JsValue> {
        self.inner.encrypt(plaintext).map_err(js_error)
    }

    pub fn receive(&mut self, message: &[u8]) -> Result<Option<Vec<u8>>, JsValue> {
        self.inner.receive(message).map_err(js_error)
    }
}
