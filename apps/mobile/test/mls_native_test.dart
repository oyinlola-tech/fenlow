import 'dart:io';
import 'dart:typed_data';
import 'dart:convert';
import 'dart:ffi';

import 'package:flutter_test/flutter_test.dart';
import 'package:fenlow_mobile/core/crypto/mls_native.dart';

void main() {
  final libraryPath = Platform.environment['FENLOW_MLS_LIBRARY'];
  test('native MLS adapter exchanges and restores encrypted messages', () {
    final library = MlsNativeLibrary(DynamicLibrary.open(libraryPath!));
    final alice = library.create(Uint8List.fromList(utf8.encode('alice')));
    final bob = library.create(Uint8List.fromList(utf8.encode('bob')));
    final key = Uint8List.fromList(List.filled(32, 42));
    try {
      alice.createGroup();
      final addition = alice.addMember(bob.keyPackage());
      final commitLength = ByteData.sublistView(addition, 0, 4).getUint32(0);
      bob.join(Uint8List.sublistView(addition, 4 + commitLength));
      final snapshot = bob.snapshot(key);
      bob.close();
      final restored = library.restore(snapshot, key);
      try {
        final encrypted = alice.encrypt(
          Uint8List.fromList(utf8.encode('hello')),
        );
        final received = restored.receive(encrypted);
        expect(received.first, 1);
        expect(utf8.decode(received.sublist(1)), 'hello');
        expect(() => restored.receive(encrypted), throwsStateError);
      } finally {
        restored.close();
      }
    } finally {
      alice.close();
      bob.close();
    }
  }, skip: libraryPath == null ? 'Native MLS library not provided' : false);
}
