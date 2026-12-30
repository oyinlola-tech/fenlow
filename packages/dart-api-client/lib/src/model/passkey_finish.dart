//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:built_value/json_object.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'passkey_finish.g.dart';

/// PasskeyFinish
///
/// Properties:
/// * [challenge] 
/// * [credential] 
@BuiltValue()
abstract class PasskeyFinish implements Built<PasskeyFinish, PasskeyFinishBuilder> {
  @BuiltValueField(wireName: r'challenge')
  String get challenge;

  @BuiltValueField(wireName: r'credential')
  BuiltMap<String, JsonObject?> get credential;

  PasskeyFinish._();

  factory PasskeyFinish([void updates(PasskeyFinishBuilder b)]) = _$PasskeyFinish;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(PasskeyFinishBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<PasskeyFinish> get serializer => _$PasskeyFinishSerializer();
}

class _$PasskeyFinishSerializer implements PrimitiveSerializer<PasskeyFinish> {
  @override
  final Iterable<Type> types = const [PasskeyFinish, _$PasskeyFinish];

  @override
  final String wireName = r'PasskeyFinish';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    PasskeyFinish object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'challenge';
    yield serializers.serialize(
      object.challenge,
      specifiedType: const FullType(String),
    );
    yield r'credential';
    yield serializers.serialize(
      object.credential,
      specifiedType: const FullType(BuiltMap, [FullType(String), FullType.nullable(JsonObject)]),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    PasskeyFinish object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required PasskeyFinishBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'challenge':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.challenge = valueDes;
          break;
        case r'credential':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(BuiltMap, [FullType(String), FullType.nullable(JsonObject)]),
          ) as BuiltMap<String, JsonObject?>;
          result.credential.replace(valueDes);
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  PasskeyFinish deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = PasskeyFinishBuilder();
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

