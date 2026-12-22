use super::{PrototypeDevice, WireDevice, WireResult};
use aes_gcm::aead::{Aead, Payload};
use aes_gcm::{Aes256Gcm, KeyInit, Nonce};
use openmls::prelude::*;
use openmls_basic_credential::SignatureKeyPair;
use openmls_rust_crypto::OpenMlsRustCrypto;
use openmls_traits::OpenMlsProvider;
use zeroize::Zeroizing;

const FORMAT: &[u8] = b"fenlow-mls-snapshot-v1";
const NONCE_LENGTH: usize = 12;
const MAX_SNAPSHOT_BYTES: usize = 16 * 1024 * 1024;

type StoredState = (Vec<u8>, Vec<u8>, Option<Vec<u8>>, Vec<(Vec<u8>, Vec<u8>)>);

impl WireDevice {
    pub fn snapshot(&self, key: &[u8]) -> WireResult<Vec<u8>> {
        let cipher = Aes256Gcm::new_from_slice(key).map_err(|_| "invalid storage key")?;
        let values = self
            .device
            .provider
            .storage()
            .values
            .read()
            .map_err(|_| "storage unavailable")?;
        let entries: Vec<_> = values.iter().collect();
        let group_id = self.group.as_ref().map(|group| group.group_id().as_slice());
        let state = Zeroizing::new(
            serde_json::to_vec(&(
                self.identity.as_slice(),
                self.device.signer.public(),
                group_id,
                entries,
            ))
            .map_err(|_| "state serialization failed")?,
        );
        if state.len() > MAX_SNAPSHOT_BYTES {
            return Err("state too large");
        }
        let mut nonce = [0u8; NONCE_LENGTH];
        getrandom::getrandom(&mut nonce).map_err(|_| "random source unavailable")?;
        let encrypted = cipher
            .encrypt(
                Nonce::from_slice(&nonce),
                Payload {
                    msg: &state,
                    aad: FORMAT,
                },
            )
            .map_err(|_| "state encryption failed")?;
        let mut output = nonce.to_vec();
        output.extend(encrypted);
        Ok(output)
    }

    pub fn restore(key: &[u8], snapshot: &[u8]) -> WireResult<Self> {
        if snapshot.len() <= NONCE_LENGTH || snapshot.len() > MAX_SNAPSHOT_BYTES + NONCE_LENGTH + 16
        {
            return Err("invalid snapshot size");
        }
        let cipher = Aes256Gcm::new_from_slice(key).map_err(|_| "invalid storage key")?;
        let (nonce, ciphertext) = snapshot.split_at(NONCE_LENGTH);
        let state = Zeroizing::new(
            cipher
                .decrypt(
                    Nonce::from_slice(nonce),
                    Payload {
                        msg: ciphertext,
                        aad: FORMAT,
                    },
                )
                .map_err(|_| "state authentication failed")?,
        );
        let (identity, public, group_id, entries): StoredState =
            serde_json::from_slice(&state).map_err(|_| "invalid state")?;
        let provider = OpenMlsRustCrypto::default();
        *provider
            .storage()
            .values
            .write()
            .map_err(|_| "storage unavailable")? = entries.into_iter().collect();
        let scheme =
            Ciphersuite::MLS_128_DHKEMX25519_AES128GCM_SHA256_Ed25519.signature_algorithm();
        let signer = SignatureKeyPair::read(provider.storage(), &public, scheme)
            .ok_or("missing signing key")?;
        let credential = CredentialWithKey {
            credential: BasicCredential::new(identity.clone()).into(),
            signature_key: public.into(),
        };
        let group = match group_id {
            Some(id) => Some(
                MlsGroup::load(provider.storage(), &GroupId::from_slice(&id))
                    .map_err(|_| "group restoration failed")?
                    .ok_or("missing group")?,
            ),
            None => None,
        };
        Ok(Self {
            device: PrototypeDevice {
                provider,
                signer,
                credential,
            },
            identity,
            group,
        })
    }
}
