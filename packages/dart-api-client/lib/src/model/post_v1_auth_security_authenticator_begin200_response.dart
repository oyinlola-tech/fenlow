//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'post_v1_auth_security_authenticator_begin200_response.g.dart';

/// PostV1AuthSecurityAuthenticatorBegin200Response
///
/// Properties:
/// * [uri] 
@BuiltValue()
abstract class PostV1AuthSecurityAuthenticatorBegin200Response implements Built<PostV1AuthSecurityAuthenticatorBegin200Response, PostV1AuthSecurityAuthenticatorBegin200ResponseBuilder> {
  @BuiltValueField(wireName: r'uri')
  String get uri;

  PostV1AuthSecurityAuthenticatorBegin200Response._();

  factory PostV1AuthSecurityAuthenticatorBegin200Response([void updates(PostV1AuthSecurityAuthenticatorBegin200ResponseBuilder b)]) = _$PostV1AuthSecurityAuthenticatorBegin200Response;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(PostV1AuthSecurityAuthenticatorBegin200ResponseBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<PostV1AuthSecurityAuthenticatorBegin200Response> get serializer => _$PostV1AuthSecurityAuthenticatorBegin200ResponseSerializer();
}

class _$PostV1AuthSecurityAuthenticatorBegin200ResponseSerializer implements PrimitiveSerializer<PostV1AuthSecurityAuthenticatorBegin200Response> {
  @override
  final Iterable<Type> types = const [PostV1AuthSecurityAuthenticatorBegin200Response, _$PostV1AuthSecurityAuthenticatorBegin200Response];

  @override
  final String wireName = r'PostV1AuthSecurityAuthenticatorBegin200Response';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    PostV1AuthSecurityAuthenticatorBegin200Response object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'uri';
    yield serializers.serialize(
      object.uri,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    PostV1AuthSecurityAuthenticatorBegin200Response object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required PostV1AuthSecurityAuthenticatorBegin200ResponseBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'uri':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.uri = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  PostV1AuthSecurityAuthenticatorBegin200Response deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = PostV1AuthSecurityAuthenticatorBegin200ResponseBuilder();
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

