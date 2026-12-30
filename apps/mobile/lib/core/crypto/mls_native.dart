import 'dart:ffi';
import 'dart:typed_data';

import 'package:ffi/ffi.dart';

final class _Buffer extends Struct {
  external Pointer<Uint8> data;

  @UintPtr()
  external int length;
}

typedef _OpenNative = Uint64 Function(
  Pointer<Uint8>,
  UintPtr,
  Pointer<Uint8>,
  UintPtr,
  Pointer<Uint8>,
  UintPtr,
);
typedef _Open = int Function(
  Pointer<Uint8>,
  int,
  Pointer<Uint8>,
  int,
  Pointer<Uint8>,
  int,
);
typedef _CallNative = Int32 Function(
  Uint64,
  Uint32,
  Pointer<Uint8>,
  UintPtr,
  Pointer<Uint8>,
  UintPtr,
  Pointer<_Buffer>,
);
typedef _Call = int Function(
  int,
  int,
  Pointer<Uint8>,
  int,
  Pointer<Uint8>,
  int,
  Pointer<_Buffer>,
);
typedef _CloseNative = Void Function(Uint64);
typedef _Close = void Function(int);
typedef _FreeNative = Void Function(_Buffer);
typedef _Free = void Function(_Buffer);

class MlsNativeLibrary {
  final _Open _open;
  final _Call _call;
  final _Close _close;
  final _Free _free;

  MlsNativeLibrary(DynamicLibrary library)
    : _open = library.lookupFunction<_OpenNative, _Open>('fenlow_mls_open'),
      _call = library.lookupFunction<_CallNative, _Call>('fenlow_mls_call'),
      _close = library.lookupFunction<_CloseNative, _Close>('fenlow_mls_close'),
      _free = library.lookupFunction<_FreeNative, _Free>('fenlow_mls_free');

  T _bytes<T>(Uint8List bytes, T Function(Pointer<Uint8>) action) {
    if (bytes.isEmpty) return action(nullptr);
    final pointer = calloc<Uint8>(bytes.length);
    try {
      pointer.asTypedList(bytes.length).setAll(0, bytes);
      return action(pointer);
    } finally {
      pointer.asTypedList(bytes.length).fillRange(0, bytes.length, 0);
      calloc.free(pointer);
    }
  }

  MlsNativeDevice create(Uint8List identity) =>
      _device(identity, Uint8List(0), Uint8List(0));

  MlsNativeDevice restore(Uint8List snapshot, Uint8List storageKey) {
    if (snapshot.isEmpty) throw ArgumentError('Snapshot is required');
    return _device(Uint8List(0), snapshot, storageKey);
  }

  MlsNativeDevice _device(
    Uint8List identity,
    Uint8List snapshot,
    Uint8List key,
  ) {
    final handle = _bytes(
      identity,
      (i) => _bytes(
        snapshot,
        (s) => _bytes(
          key,
          (k) => _open(i, identity.length, s, snapshot.length, k, key.length),
        ),
      ),
    );
    if (handle == 0) throw StateError('MLS device could not be opened');
    return MlsNativeDevice._(this, handle);
  }
}

class MlsNativeDevice {
  final MlsNativeLibrary _library;
  int _handle;

  MlsNativeDevice._(this._library, this._handle);

  Uint8List _invoke(int operation, Uint8List data, [Uint8List? storageKey]) {
    if (_handle == 0) throw StateError('MLS device is closed');
    final key = storageKey ?? Uint8List(0);
    final output = calloc<_Buffer>();
    try {
      final status = _library._bytes(
        data,
        (d) => _library._bytes(
          key,
          (k) => _library._call(
            _handle,
            operation,
            d,
            data.length,
            k,
            key.length,
            output,
          ),
        ),
      );
      if (status != 0) throw StateError('MLS operation failed');
      final buffer = output.ref;
      try {
        return buffer.length == 0
            ? Uint8List(0)
            : Uint8List.fromList(buffer.data.asTypedList(buffer.length));
      } finally {
        _library._free(buffer);
      }
    } finally {
      calloc.free(output);
    }
  }

  void createGroup() => _invoke(1, Uint8List(0));

  Uint8List addMember(Uint8List package) => _invoke(2, package);

  void join(Uint8List welcome) => _invoke(3, welcome);

  Uint8List encrypt(Uint8List plaintext) => _invoke(4, plaintext);

  Uint8List receive(Uint8List message) => _invoke(5, message);

  Uint8List snapshot(Uint8List storageKey) =>
      _invoke(6, Uint8List(0), storageKey);

  Uint8List removeMember(int index) {
    final bytes = ByteData(4)..setUint32(0, index);
    return _invoke(8, bytes.buffer.asUint8List());
  }

  Uint8List keyPackage() => _invoke(7, Uint8List(0));

  void close() {
    if (_handle == 0) return;
    _library._close(_handle);
    _handle = 0;
  }
}
