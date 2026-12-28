//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'usage_warning.g.dart';

/// UsageWarning
///
/// Properties:
/// * [thresholdPercent] 
/// * [usedBytes] 
/// * [limitBytes] 
/// * [periodStart] 
@BuiltValue()
abstract class UsageWarning implements Built<UsageWarning, UsageWarningBuilder> {
  @BuiltValueField(wireName: r'thresholdPercent')
  int get thresholdPercent;

  @BuiltValueField(wireName: r'usedBytes')
  int get usedBytes;

  @BuiltValueField(wireName: r'limitBytes')
  int get limitBytes;

  @BuiltValueField(wireName: r'periodStart')
  DateTime get periodStart;

  UsageWarning._();

  factory UsageWarning([void updates(UsageWarningBuilder b)]) = _$UsageWarning;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(UsageWarningBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<UsageWarning> get serializer => _$UsageWarningSerializer();
}

class _$UsageWarningSerializer implements PrimitiveSerializer<UsageWarning> {
  @override
  final Iterable<Type> types = const [UsageWarning, _$UsageWarning];

  @override
  final String wireName = r'UsageWarning';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    UsageWarning object, {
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
    UsageWarning object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required UsageWarningBuilder result,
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
  UsageWarning deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = UsageWarningBuilder();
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

