const assert = require('node:assert/strict');
const { BrowserDevice } = require(process.argv[2]);

const alice = new BrowserDevice(Buffer.from('alice'));
const bob = new BrowserDevice(Buffer.from('bob'));
const key = new Uint8Array(32).fill(42);
let restored;
let addition;

try {
  alice.create_group();
  addition = alice.add_member(bob.key_package());
  bob.join(addition.welcome);
  const snapshot = bob.snapshot(key);
  restored = BrowserDevice.restore(key, snapshot);
  const ciphertext = alice.encrypt(Buffer.from('browser binding'));
  assert.equal(Buffer.from(restored.receive(ciphertext)).toString(), 'browser binding');
  assert.throws(() => restored.receive(ciphertext));
  assert.throws(() => BrowserDevice.restore(new Uint8Array(32), snapshot));
} finally {
  addition?.free();
  restored?.free();
  bob.free();
  alice.free();
}
