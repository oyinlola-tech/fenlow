//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'system_health.g.dart';

/// SystemHealth
///
/// Properties:
/// * [redisConnected] 
/// * [available] 
/// * [running] 
/// * [retryable] 
/// * [discarded] 
@BuiltValue()
abstract class SystemHealth implements Built<SystemHealth, SystemHealthBuilder> {
  @BuiltValueField(wireName: r'redisConnected')
  bool get redisConnected;

  @BuiltValueField(wireName: r'available')
  int get available;

  @BuiltValueField(wireName: r'running')
  int get running;

  @BuiltValueField(wireName: r'retryable')
  int get retryable;

  @BuiltValueField(wireName: r'discarded')
  int get discarded;

  SystemHealth._();

  factory SystemHealth([void updates(SystemHealthBuilder b)]) = _$SystemHealth;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(SystemHealthBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<SystemHealth> get serializer => _$SystemHealthSerializer();
}

class _$SystemHealthSerializer implements PrimitiveSerializer<SystemHealth> {
  @override
  final Iterable<Type> types = const [SystemHealth, _$SystemHealth];

  @override
  final String wireName = r'SystemHealth';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    SystemHealth object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'redisConnected';
    yield serializers.serialize(
      object.redisConnected,
      specifiedType: const FullType(bool),
    );
    yield r'available';
    yield serializers.serialize(
      object.available,
      specifiedType: const FullType(int),
    );
    yield r'running';
    yield serializers.serialize(
      object.running,
      specifiedType: const FullType(int),
    );
    yield r'retryable';
    yield serializers.serialize(
      object.retryable,
      specifiedType: const FullType(int),
    );
    yield r'discarded';
    yield serializers.serialize(
      object.discarded,
      specifiedType: const FullType(int),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    SystemHealth object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required SystemHealthBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'redisConnected':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(bool),
          ) as bool;
          result.redisConnected = valueDes;
          break;
        case r'available':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.available = valueDes;
          break;
        case r'running':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.running = valueDes;
          break;
        case r'retryable':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.retryable = valueDes;
          break;
        case r'discarded':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.discarded = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  SystemHealth deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = SystemHealthBuilder();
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

