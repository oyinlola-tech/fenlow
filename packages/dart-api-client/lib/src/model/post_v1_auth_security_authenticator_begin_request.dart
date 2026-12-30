//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'post_v1_auth_security_authenticator_begin_request.g.dart';

/// PostV1AuthSecurityAuthenticatorBeginRequest
///
/// Properties:
/// * [password] 
/// * [proof] 
@BuiltValue()
abstract class PostV1AuthSecurityAuthenticatorBeginRequest implements Built<PostV1AuthSecurityAuthenticatorBeginRequest, PostV1AuthSecurityAuthenticatorBeginRequestBuilder> {
  @BuiltValueField(wireName: r'password')
  String get password;

  @BuiltValueField(wireName: r'proof')
  String get proof;

  PostV1AuthSecurityAuthenticatorBeginRequest._();

  factory PostV1AuthSecurityAuthenticatorBeginRequest([void updates(PostV1AuthSecurityAuthenticatorBeginRequestBuilder b)]) = _$PostV1AuthSecurityAuthenticatorBeginRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(PostV1AuthSecurityAuthenticatorBeginRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<PostV1AuthSecurityAuthenticatorBeginRequest> get serializer => _$PostV1AuthSecurityAuthenticatorBeginRequestSerializer();
}

class _$PostV1AuthSecurityAuthenticatorBeginRequestSerializer implements PrimitiveSerializer<PostV1AuthSecurityAuthenticatorBeginRequest> {
  @override
  final Iterable<Type> types = const [PostV1AuthSecurityAuthenticatorBeginRequest, _$PostV1AuthSecurityAuthenticatorBeginRequest];

  @override
  final String wireName = r'PostV1AuthSecurityAuthenticatorBeginRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    PostV1AuthSecurityAuthenticatorBeginRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'password';
    yield serializers.serialize(
      object.password,
      specifiedType: const FullType(String),
    );
    yield r'proof';
    yield serializers.serialize(
      object.proof,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    PostV1AuthSecurityAuthenticatorBeginRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required PostV1AuthSecurityAuthenticatorBeginRequestBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'password':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.password = valueDes;
          break;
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
  PostV1AuthSecurityAuthenticatorBeginRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = PostV1AuthSecurityAuthenticatorBeginRequestBuilder();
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

