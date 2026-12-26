use super::PrototypeDevice;
use openmls::prelude::tls_codec::{Deserialize, Serialize};
use openmls::prelude::*;
use openmls_traits::OpenMlsProvider;

mod persistence;

pub type WireResult<T> = Result<T, &'static str>;

pub struct WireDevice {
    device: PrototypeDevice,
    identity: Vec<u8>,
    group: Option<MlsGroup>,
}

pub struct Addition {
    pub commit: Vec<u8>,
    pub welcome: Vec<u8>,
}

impl WireDevice {
    pub fn new(identity: &[u8]) -> Self {
        Self {
            device: PrototypeDevice::new(identity),
            identity: identity.to_vec(),
            group: None,
        }
    }

    pub fn key_package(&self) -> WireResult<Vec<u8>> {
        self.device
            .key_package()
            .key_package()
            .tls_serialize_detached()
            .map_err(|_| "key package serialization failed")
    }

    pub fn create_group(&mut self) -> WireResult<()> {
        if self.group.is_some() {
            return Err("group already open");
        }
        let config = MlsGroupCreateConfig::builder()
            .ciphersuite(Ciphersuite::MLS_128_DHKEMX25519_AES128GCM_SHA256_Ed25519)
            .use_ratchet_tree_extension(true)
            .build();
        self.group = Some(
            MlsGroup::new(
                &self.device.provider,
                &self.device.signer,
                &config,
                self.device.credential.clone(),
            )
            .map_err(|_| "group creation failed")?,
        );
        Ok(())
    }

    pub fn add_member(&mut self, bytes: &[u8]) -> WireResult<Addition> {
        let package = KeyPackageIn::tls_deserialize_exact(bytes)
            .map_err(|_| "invalid key package")?
            .validate(self.device.provider.crypto(), ProtocolVersion::Mls10)
            .map_err(|_| "key package validation failed")?;
        let group = self.group.as_mut().ok_or("no open group")?;
        let (commit, welcome, _) = group
            .add_members(&self.device.provider, &self.device.signer, &[package])
            .map_err(|_| "member addition failed")?;
        let addition = Addition {
            commit: commit
                .to_bytes()
                .map_err(|_| "commit serialization failed")?,
            welcome: welcome
                .to_bytes()
                .map_err(|_| "welcome serialization failed")?,
        };
        group
            .merge_pending_commit(&self.device.provider)
            .map_err(|_| "commit merge failed")?;
        Ok(addition)
    }

    pub fn remove_member(&mut self, index: u32) -> WireResult<Vec<u8>> {
        let group = self.group.as_mut().ok_or("no open group")?;
        let index = LeafNodeIndex::new(index);
        if index == group.own_leaf_index() || !group.members().any(|member| member.index == index) {
            return Err("invalid member index");
        }
        let (commit, welcome, _) = group
            .remove_members(&self.device.provider, &self.device.signer, &[index])
            .map_err(|_| "member removal failed")?;
        if welcome.is_some() {
            return Err("unexpected pending addition");
        }
        let bytes = commit
            .to_bytes()
            .map_err(|_| "commit serialization failed")?;
        group
            .merge_pending_commit(&self.device.provider)
            .map_err(|_| "commit merge failed")?;
        Ok(bytes)
    }

    pub fn join(&mut self, bytes: &[u8]) -> WireResult<()> {
        if self.group.is_some() {
            return Err("group already open");
        }
        let message = MlsMessageIn::tls_deserialize_exact(bytes).map_err(|_| "invalid welcome")?;
        let welcome = match message.extract() {
            MlsMessageBodyIn::Welcome(welcome) => welcome,
            _ => return Err("expected welcome"),
        };
        let config = MlsGroupJoinConfig::builder()
            .use_ratchet_tree_extension(true)
            .build();
        self.group = Some(
            StagedWelcome::new_from_welcome(&self.device.provider, &config, welcome, None)
                .map_err(|_| "welcome validation failed")?
                .into_group(&self.device.provider)
                .map_err(|_| "group join failed")?,
        );
        Ok(())
    }

    pub fn encrypt(&mut self, plaintext: &[u8]) -> WireResult<Vec<u8>> {
        self.group
            .as_mut()
            .ok_or("no open group")?
            .create_message(&self.device.provider, &self.device.signer, plaintext)
            .map_err(|_| "encryption failed")?
            .to_bytes()
            .map_err(|_| "message serialization failed")
    }

    pub fn receive(&mut self, bytes: &[u8]) -> WireResult<Option<Vec<u8>>> {
        let protocol = MlsMessageIn::tls_deserialize_exact(bytes)
            .map_err(|_| "invalid message")?
            .try_into_protocol_message()
            .map_err(|_| "expected protocol message")?;
        let group = self.group.as_mut().ok_or("no open group")?;
        let processed = group
            .process_message(&self.device.provider, protocol)
            .map_err(|_| "message validation failed")?;
        match processed.into_content() {
            ProcessedMessageContent::ApplicationMessage(message) => Ok(Some(message.into_bytes())),
            ProcessedMessageContent::StagedCommitMessage(commit) => {
                group
                    .merge_staged_commit(&self.device.provider, *commit)
                    .map_err(|_| "commit merge failed")?;
                Ok(None)
            }
            _ => Err("unsupported message type"),
        }
    }
}
