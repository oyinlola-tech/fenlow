//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'storage_usage_warning.g.dart';

/// StorageUsageWarning
///
/// Properties:
/// * [thresholdPercent] 
/// * [usedBytes] 
/// * [limitBytes] 
/// * [periodStart] 
@BuiltValue()
abstract class StorageUsageWarning implements Built<StorageUsageWarning, StorageUsageWarningBuilder> {
  @BuiltValueField(wireName: r'thresholdPercent')
  int get thresholdPercent;

  @BuiltValueField(wireName: r'usedBytes')
  int get usedBytes;

  @BuiltValueField(wireName: r'limitBytes')
  int get limitBytes;

  @BuiltValueField(wireName: r'periodStart')
  DateTime get periodStart;

  StorageUsageWarning._();

  factory StorageUsageWarning([void updates(StorageUsageWarningBuilder b)]) = _$StorageUsageWarning;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(StorageUsageWarningBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<StorageUsageWarning> get serializer => _$StorageUsageWarningSerializer();
}

class _$StorageUsageWarningSerializer implements PrimitiveSerializer<StorageUsageWarning> {
  @override
  final Iterable<Type> types = const [StorageUsageWarning, _$StorageUsageWarning];

  @override
  final String wireName = r'StorageUsageWarning';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    StorageUsageWarning object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'thresholdPercent';
    yield serializers.serialize(
      object.thresholdPercent,
      specifiedType: const FullType(int),
    );
    yield r'usedBytes';
    yield serializers.serialize(
      object.usedBytes,
      specifiedType: const FullType(int),
    );
    yield r'limitBytes';
    yield serializers.serialize(
      object.limitBytes,
      specifiedType: const FullType(int),
    );
    yield r'periodStart';
    yield serializers.serialize(
      object.periodStart,
      specifiedType: const FullType(DateTime),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    StorageUsageWarning object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required StorageUsageWarningBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'thresholdPercent':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.thresholdPercent = valueDes;
          break;
        case r'usedBytes':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.usedBytes = valueDes;
          break;
        case r'limitBytes':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.limitBytes = valueDes;
          break;
        case r'periodStart':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(DateTime),
          ) as DateTime;
          result.periodStart = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  StorageUsageWarning deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = StorageUsageWarningBuilder();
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

