//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'storage_usage.g.dart';

/// StorageUsage
///
/// Properties:
/// * [limitBytes] 
/// * [reservedBytes] 
/// * [usedBytes] 
@BuiltValue()
abstract class StorageUsage implements Built<StorageUsage, StorageUsageBuilder> {
  @BuiltValueField(wireName: r'limitBytes')
  int get limitBytes;

  @BuiltValueField(wireName: r'reservedBytes')
  int get reservedBytes;

  @BuiltValueField(wireName: r'usedBytes')
  int get usedBytes;

  StorageUsage._();

  factory StorageUsage([void updates(StorageUsageBuilder b)]) = _$StorageUsage;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(StorageUsageBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<StorageUsage> get serializer => _$StorageUsageSerializer();
}

class _$StorageUsageSerializer implements PrimitiveSerializer<StorageUsage> {
  @override
  final Iterable<Type> types = const [StorageUsage, _$StorageUsage];

  @override
  final String wireName = r'StorageUsage';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    StorageUsage object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'limitBytes';
    yield serializers.serialize(
      object.limitBytes,
      specifiedType: const FullType(int),
    );
    yield r'reservedBytes';
    yield serializers.serialize(
      object.reservedBytes,
      specifiedType: const FullType(int),
    );
    yield r'usedBytes';
    yield serializers.serialize(
      object.usedBytes,
      specifiedType: const FullType(int),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    StorageUsage object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required StorageUsageBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'limitBytes':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.limitBytes = valueDes;
          break;
        case r'reservedBytes':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.reservedBytes = valueDes;
          break;
        case r'usedBytes':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.usedBytes = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  StorageUsage deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = StorageUsageBuilder();
    final serializedList = (serialized as Iterable<Object?>).toList();
    final unhandled = <Object?>[];
    _deserializeProperties(
      serializers,
      serialized,
      specifiedType: specifiedType,
      serializedList: serializedList,
      unhandled: unhandled,
      result: result,
    );
    return result.build();
  }
}

