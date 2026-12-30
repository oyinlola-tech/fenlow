import assert from "node:assert/strict";
import test from "node:test";
import { recoverUpload } from "../src/lib/upload-recovery.ts";

const signal = () => new AbortController().signal;
const expired = new Error("expired");
const transient = new Error("offline");
const isExpired = (error) => error === expired;

test("a saved completion is acknowledged without creating another upload", async () => {
  const result = await recoverUpload(
    { id: "upload", completing: true },
    {
      complete: async (id) => assert.equal(id, "upload"),
      resume: async () => assert.fail("unexpected resume"),
    },
    isExpired,
    signal(),
  );
  assert.deepEqual(result, { kind: "completed" });
});

test("an incomplete saved completion resumes before restarting", async () => {
  const result = await recoverUpload(
    { id: "upload", completing: true },
    {
      complete: async () => { throw expired; },
      resume: async () => ({ id: "upload" }),
    },
    isExpired,
    signal(),
  );
  assert.deepEqual(result, { kind: "resume", plan: { id: "upload" } });
});

test("an expired session can restart", async () => {
  const result = await recoverUpload(
    { id: "upload", completing: true },
    {
      complete: async () => { throw expired; },
      resume: async () => { throw expired; },
    },
    isExpired,
    signal(),
  );
  assert.deepEqual(result, { kind: "restart" });
});

test("network failures preserve the saved session", async () => {
  await assert.rejects(
    recoverUpload(
      { id: "upload", completing: true },
      {
        complete: async () => { throw transient; },
        resume: async () => assert.fail("unexpected resume"),
      },
      isExpired,
      signal(),
    ),
    (error) => error === transient,
  );
});

test("cancellation prevents recovery requests", async () => {
  const controller = new AbortController();
  controller.abort();
  await assert.rejects(
    recoverUpload(
      { id: "upload", completing: true },
      {
        complete: async () => assert.fail("unexpected completion"),
        resume: async () => assert.fail("unexpected resume"),
      },
      isExpired,
      controller.signal,
    ),
  );
});
