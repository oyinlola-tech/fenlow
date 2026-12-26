#[cfg(target_arch = "wasm32")]
mod browser;
#[cfg(not(target_arch = "wasm32"))]
pub mod native;
pub mod wire;
use openmls::prelude::*;
use openmls_basic_credential::SignatureKeyPair;
use openmls_rust_crypto::OpenMlsRustCrypto;
use openmls_traits::OpenMlsProvider;

pub struct PrototypeDevice {
    provider: OpenMlsRustCrypto,
    signer: SignatureKeyPair,
    credential: CredentialWithKey,
}

impl PrototypeDevice {
    pub fn new(identity: &[u8]) -> Self {
        let provider = OpenMlsRustCrypto::default();
        let suite = Ciphersuite::MLS_128_DHKEMX25519_AES128GCM_SHA256_Ed25519;
        let signer = SignatureKeyPair::new(suite.signature_algorithm()).expect("generate signer");
        signer.store(provider.storage()).expect("store signer");
        let credential = CredentialWithKey {
            credential: BasicCredential::new(identity.to_vec()).into(),
            signature_key: signer.to_public_vec().into(),
        };
        Self {
            provider,
            signer,
            credential,
        }
    }

    pub fn key_package(&self) -> KeyPackageBundle {
        KeyPackage::builder()
            .build(
                Ciphersuite::MLS_128_DHKEMX25519_AES128GCM_SHA256_Ed25519,
                &self.provider,
                &self.signer,
                self.credential.clone(),
            )
            .expect("create key package")
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use openmls::prelude::tls_codec::Deserialize as TlsDeserialize;

    #[cfg(target_arch = "wasm32")]
    wasm_bindgen_test::wasm_bindgen_test_configure!(run_in_browser);

    #[cfg_attr(target_arch = "wasm32", wasm_bindgen_test::wasm_bindgen_test)]
    #[cfg_attr(not(target_arch = "wasm32"), test)]
    fn encrypted_group_round_trip() {
        let alice = PrototypeDevice::new(b"alice");
        let bob = PrototypeDevice::new(b"bob");
        let suite = Ciphersuite::MLS_128_DHKEMX25519_AES128GCM_SHA256_Ed25519;
        let config = MlsGroupCreateConfig::builder()
            .ciphersuite(suite)
            .use_ratchet_tree_extension(true)
            .build();
        let mut group = MlsGroup::new(
            &alice.provider,
            &alice.signer,
            &config,
            alice.credential.clone(),
        )
        .expect("create group");
        let package = bob.key_package();
        let (_, welcome, _) = group
            .add_members(
                &alice.provider,
                &alice.signer,
                &[package.key_package().clone()],
            )
            .expect("add device");
        group
            .merge_pending_commit(&alice.provider)
            .expect("merge commit");
        let welcome_bytes = welcome.to_bytes().expect("serialize welcome");
        let welcome = match MlsMessageIn::tls_deserialize_exact(welcome_bytes)
            .expect("deserialize welcome")
            .extract()
        {
            MlsMessageBodyIn::Welcome(value) => value,
            _ => panic!("expected welcome"),
        };
        let join = MlsGroupJoinConfig::builder()
            .use_ratchet_tree_extension(true)
            .build();
        let mut peer = StagedWelcome::new_from_welcome(&bob.provider, &join, welcome, None)
            .expect("stage welcome")
            .into_group(&bob.provider)
            .expect("join group");
        let message = group
            .create_message(&alice.provider, &alice.signer, b"private")
            .expect("encrypt");
        let bytes = message.to_bytes().expect("serialize");
        assert!(!bytes.windows(7).any(|window| window == b"private"));
        let incoming = MlsMessageIn::tls_deserialize_exact(bytes).expect("deserialize");
        let protocol = incoming
            .try_into_protocol_message()
            .expect("protocol message");
        let processed = peer
            .process_message(&bob.provider, protocol)
            .expect("decrypt");
        match processed.into_content() {
            ProcessedMessageContent::ApplicationMessage(message) => {
                assert_eq!(message.into_bytes(), b"private");
            }
            _ => panic!("expected application message"),
        }
    }
}

#[cfg(test)]
mod wire_tests {
    use crate::wire::WireDevice;

    #[cfg_attr(target_arch = "wasm32", wasm_bindgen_test::wasm_bindgen_test)]
    #[cfg_attr(not(target_arch = "wasm32"), test)]
    fn serialized_membership_and_messages() {
        let mut alice = WireDevice::new(b"alice");
        let mut bob = WireDevice::new(b"bob");
        let mut carol = WireDevice::new(b"carol");
        alice.create_group().expect("create");
        assert!(alice.add_member(b"invalid").is_err());
        let bob_package = bob.key_package().expect("bob package");
        let addition = alice.add_member(&bob_package).expect("add bob");
        bob.join(&addition.welcome).expect("join bob");
        let carol_package = carol.key_package().expect("carol package");
        let addition = alice.add_member(&carol_package).expect("add carol");
        assert_eq!(bob.receive(&addition.commit).expect("apply commit"), None);
        carol.join(&addition.welcome).expect("join carol");
        let ciphertext = bob.encrypt(b"hello").expect("encrypt");
        assert_eq!(
            alice.receive(&ciphertext).expect("alice"),
            Some(b"hello".to_vec())
        );
        assert_eq!(
            carol.receive(&ciphertext).expect("carol"),
            Some(b"hello".to_vec())
        );
        assert!(carol.receive(&ciphertext).is_err());
        let removal = alice.remove_member(1).expect("remove bob");
        assert_eq!(carol.receive(&removal).expect("apply removal"), None);
        assert_eq!(bob.receive(&removal).expect("apply own removal"), None);
        let after_removal = alice.encrypt(b"remaining members").expect("encrypt");
        assert_eq!(
            carol.receive(&after_removal).expect("carol"),
            Some(b"remaining members".to_vec())
        );
        assert!(bob.receive(&after_removal).is_err());
    }
}

#[cfg(test)]
mod persistence_tests {
    use crate::wire::WireDevice;

    #[cfg_attr(target_arch = "wasm32", wasm_bindgen_test::wasm_bindgen_test)]
    #[cfg_attr(not(target_arch = "wasm32"), test)]
    fn authenticated_snapshot_restores_group_state() {
        let mut alice = WireDevice::new(b"alice");
        let mut bob = WireDevice::new(b"bob");
        alice.create_group().expect("create");
        let addition = alice
            .add_member(&bob.key_package().expect("package"))
            .expect("add");
        bob.join(&addition.welcome).expect("join");
        let key = [42u8; 32];
        let snapshot = bob.snapshot(&key).expect("snapshot");
        assert!(WireDevice::restore(&[0u8; 32], &snapshot).is_err());
        let mut altered = snapshot.clone();
        altered[13] ^= 1;
        assert!(WireDevice::restore(&key, &altered).is_err());
        let mut restored = WireDevice::restore(&key, &snapshot).expect("restore");
        let message = alice.encrypt(b"after restart").expect("encrypt");
        assert_eq!(
            restored.receive(&message).expect("receive"),
            Some(b"after restart".to_vec())
        );
    }
}
