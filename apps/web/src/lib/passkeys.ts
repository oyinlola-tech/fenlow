import { fenlowFetch } from "./fenlow-fetch";
type Descriptor = Omit<PublicKeyCredentialDescriptor, "id"> & { id: string };
type CreationJSON = Omit<
  PublicKeyCredentialCreationOptions,
  "challenge" | "user" | "excludeCredentials"
> & {
  challenge: string;
  user: Omit<PublicKeyCredentialUserEntity, "id"> & { id: string };
  excludeCredentials?: Descriptor[];
};
type RequestJSON = Omit<PublicKeyCredentialRequestOptions, "challenge" | "allowCredentials"> & {
  challenge: string;
  allowCredentials?: Descriptor[];
};
export type PasskeyLoginChallenge = { options: { publicKey: RequestJSON }; challenge: string };

function decode(value: string): ArrayBuffer {
  const base64 = value.replace(/-/g, "+").replace(/_/g, "/");
  return Uint8Array.from(atob(base64), (character) => character.charCodeAt(0)).buffer;
}

function encode(value: ArrayBuffer): string {
  return btoa(Array.from(new Uint8Array(value), (byte) => String.fromCharCode(byte)).join(""))
    .replace(/\+/g, "-")
    .replace(/\//g, "_")
    .replace(/=+$/, "");
}

function descriptors(values?: Descriptor[]): PublicKeyCredentialDescriptor[] | undefined {
  return values?.map((value) => ({ ...value, id: decode(value.id) }));
}

function serialize(credential: PublicKeyCredential) {
  const response = credential.response;
  const common = {
    id: credential.id,
    rawId: encode(credential.rawId),
    type: credential.type,
    authenticatorAttachment: credential.authenticatorAttachment,
    clientExtensionResults: credential.getClientExtensionResults(),
  };
  if (response instanceof AuthenticatorAttestationResponse) {
    return {
      ...common,
      response: {
        clientDataJSON: encode(response.clientDataJSON),
        attestationObject: encode(response.attestationObject),
        transports: response.getTransports(),
      },
    };
  }
  const assertion = response as AuthenticatorAssertionResponse;
  return {
    ...common,
    response: {
      clientDataJSON: encode(assertion.clientDataJSON),
      authenticatorData: encode(assertion.authenticatorData),
      signature: encode(assertion.signature),
      userHandle: assertion.userHandle ? encode(assertion.userHandle) : null,
    },
  };
}

async function post(path: string, body: unknown) {
  const response = await fenlowFetch(
    `${process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080"}/v1${path}`,
    {
      method: "POST",
      credentials: "include",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    },
  );
  if (!response.ok) throw new Error("Passkey request failed");
  return response.status === 204 ? {} : response.json();
}

export async function completePasskeyLogin({ options, challenge }: PasskeyLoginChallenge) {
  if (!window.PublicKeyCredential) throw new Error("Passkeys are unavailable in this browser.");
  const json = options.publicKey;
  const credential = await navigator.credentials.get({
    publicKey: {
      ...json,
      challenge: decode(json.challenge),
      allowCredentials: descriptors(json.allowCredentials),
    },
  });
  if (!(credential instanceof PublicKeyCredential)) throw new Error("Passkey request cancelled.");
  return post("/auth/passkey/login/finish", { challenge, credential: serialize(credential) });
}

export async function performPasskey(
  mode: "register" | "remove" | "stepup",
  input: Record<string, string>,
) {
  if (!window.PublicKeyCredential) throw new Error("Passkeys are unavailable in this browser.");
  const base = mode === "register" ? "/auth/security/passkey" : `/auth/security/passkey/${mode}`;
  const { options, challenge } = await post(base + "/begin", input);
  let credential: Credential | null;
  if (mode === "register") {
    const json = options.publicKey as CreationJSON;
    credential = await navigator.credentials.create({
      publicKey: {
        ...json,
        challenge: decode(json.challenge),
        user: { ...json.user, id: decode(json.user.id) },
        excludeCredentials: descriptors(json.excludeCredentials),
      },
    });
  } else {
    const json = options.publicKey as RequestJSON;
    credential = await navigator.credentials.get({
      publicKey: {
        ...json,
        challenge: decode(json.challenge),
        allowCredentials: descriptors(json.allowCredentials),
      },
    });
  }
  if (!(credential instanceof PublicKeyCredential)) throw new Error("Passkey request cancelled.");
  return post(base + "/finish", { challenge, credential: serialize(credential) });
}
