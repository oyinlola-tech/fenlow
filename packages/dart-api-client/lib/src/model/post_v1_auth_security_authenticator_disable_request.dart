//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'post_v1_auth_security_authenticator_disable_request.g.dart';

/// PostV1AuthSecurityAuthenticatorDisableRequest
///
/// Properties:
/// * [password] 
/// * [code] 
/// * [proof] 
@BuiltValue()
abstract class PostV1AuthSecurityAuthenticatorDisableRequest implements Built<PostV1AuthSecurityAuthenticatorDisableRequest, PostV1AuthSecurityAuthenticatorDisableRequestBuilder> {
  @BuiltValueField(wireName: r'password')
  String get password;

  @BuiltValueField(wireName: r'code')
  String get code;

  @BuiltValueField(wireName: r'proof')
  String get proof;

  PostV1AuthSecurityAuthenticatorDisableRequest._();

  factory PostV1AuthSecurityAuthenticatorDisableRequest([void updates(PostV1AuthSecurityAuthenticatorDisableRequestBuilder b)]) = _$PostV1AuthSecurityAuthenticatorDisableRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(PostV1AuthSecurityAuthenticatorDisableRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<PostV1AuthSecurityAuthenticatorDisableRequest> get serializer => _$PostV1AuthSecurityAuthenticatorDisableRequestSerializer();
}

class _$PostV1AuthSecurityAuthenticatorDisableRequestSerializer implements PrimitiveSerializer<PostV1AuthSecurityAuthenticatorDisableRequest> {
  @override
  final Iterable<Type> types = const [PostV1AuthSecurityAuthenticatorDisableRequest, _$PostV1AuthSecurityAuthenticatorDisableRequest];

  @override
  final String wireName = r'PostV1AuthSecurityAuthenticatorDisableRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    PostV1AuthSecurityAuthenticatorDisableRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'password';
    yield serializers.serialize(
      object.password,
      specifiedType: const FullType(String),
    );
    yield r'code';
    yield serializers.serialize(
      object.code,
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
    PostV1AuthSecurityAuthenticatorDisableRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required PostV1AuthSecurityAuthenticatorDisableRequestBuilder result,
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
        case r'code':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.code = valueDes;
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
  PostV1AuthSecurityAuthenticatorDisableRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = PostV1AuthSecurityAuthenticatorDisableRequestBuilder();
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

