//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'post_v1_auth_security_passkey_stepup_finish200_response.g.dart';

/// PostV1AuthSecurityPasskeyStepupFinish200Response
///
/// Properties:
/// * [proof] 
@BuiltValue()
abstract class PostV1AuthSecurityPasskeyStepupFinish200Response implements Built<PostV1AuthSecurityPasskeyStepupFinish200Response, PostV1AuthSecurityPasskeyStepupFinish200ResponseBuilder> {
  @BuiltValueField(wireName: r'proof')
  String get proof;

  PostV1AuthSecurityPasskeyStepupFinish200Response._();

  factory PostV1AuthSecurityPasskeyStepupFinish200Response([void updates(PostV1AuthSecurityPasskeyStepupFinish200ResponseBuilder b)]) = _$PostV1AuthSecurityPasskeyStepupFinish200Response;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(PostV1AuthSecurityPasskeyStepupFinish200ResponseBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<PostV1AuthSecurityPasskeyStepupFinish200Response> get serializer => _$PostV1AuthSecurityPasskeyStepupFinish200ResponseSerializer();
}

class _$PostV1AuthSecurityPasskeyStepupFinish200ResponseSerializer implements PrimitiveSerializer<PostV1AuthSecurityPasskeyStepupFinish200Response> {
  @override
  final Iterable<Type> types = const [PostV1AuthSecurityPasskeyStepupFinish200Response, _$PostV1AuthSecurityPasskeyStepupFinish200Response];

  @override
  final String wireName = r'PostV1AuthSecurityPasskeyStepupFinish200Response';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    PostV1AuthSecurityPasskeyStepupFinish200Response object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'proof';
    yield serializers.serialize(
      object.proof,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    PostV1AuthSecurityPasskeyStepupFinish200Response object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required PostV1AuthSecurityPasskeyStepupFinish200ResponseBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'proof':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.proof = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  PostV1AuthSecurityPasskeyStepupFinish200Response deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = PostV1AuthSecurityPasskeyStepupFinish200ResponseBuilder();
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

