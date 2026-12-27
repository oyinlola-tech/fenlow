type SavedUpload = { id: string; completing: boolean };

type RecoveryTarget<T> = {
  complete: (id: string) => Promise<void>;
  resume: (id: string) => Promise<T>;
};

type Recovery<T> =
  | { kind: "completed" }
  | { kind: "resume"; plan: T }
  | { kind: "restart" };

export async function recoverUpload<T>(
  pending: SavedUpload | null,
  target: RecoveryTarget<T>,
  expired: (error: unknown) => boolean,
  signal: AbortSignal,
): Promise<Recovery<T>> {
  signal.throwIfAborted();
  if (!pending) return { kind: "restart" };
  if (pending.completing) {
    try {
      await target.complete(pending.id);
      return { kind: "completed" };
    } catch (error) {
      if (!expired(error)) throw error;
    }
  }
  signal.throwIfAborted();
  try {
    return { kind: "resume", plan: await target.resume(pending.id) };
  } catch (error) {
    if (!expired(error)) throw error;
    return { kind: "restart" };
  }
}
