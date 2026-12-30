//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:built_value/json_object.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'passkey_options.g.dart';

/// PasskeyOptions
///
/// Properties:
/// * [options] 
/// * [challenge] 
@BuiltValue()
abstract class PasskeyOptions implements Built<PasskeyOptions, PasskeyOptionsBuilder> {
  @BuiltValueField(wireName: r'options')
  BuiltMap<String, JsonObject?> get options;

  @BuiltValueField(wireName: r'challenge')
  String get challenge;

  PasskeyOptions._();

  factory PasskeyOptions([void updates(PasskeyOptionsBuilder b)]) = _$PasskeyOptions;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(PasskeyOptionsBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<PasskeyOptions> get serializer => _$PasskeyOptionsSerializer();
}

class _$PasskeyOptionsSerializer implements PrimitiveSerializer<PasskeyOptions> {
  @override
  final Iterable<Type> types = const [PasskeyOptions, _$PasskeyOptions];

  @override
  final String wireName = r'PasskeyOptions';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    PasskeyOptions object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'options';
    yield serializers.serialize(
      object.options,
      specifiedType: const FullType(BuiltMap, [FullType(String), FullType.nullable(JsonObject)]),
    );
    yield r'challenge';
    yield serializers.serialize(
      object.challenge,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    PasskeyOptions object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required PasskeyOptionsBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'options':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(BuiltMap, [FullType(String), FullType.nullable(JsonObject)]),
          ) as BuiltMap<String, JsonObject?>;
          result.options.replace(valueDes);
          break;
        case r'challenge':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.challenge = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  PasskeyOptions deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = PasskeyOptionsBuilder();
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

