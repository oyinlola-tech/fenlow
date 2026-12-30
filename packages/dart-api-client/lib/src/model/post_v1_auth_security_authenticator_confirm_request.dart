//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'post_v1_auth_security_authenticator_confirm_request.g.dart';

/// PostV1AuthSecurityAuthenticatorConfirmRequest
///
/// Properties:
/// * [code] 
@BuiltValue()
abstract class PostV1AuthSecurityAuthenticatorConfirmRequest implements Built<PostV1AuthSecurityAuthenticatorConfirmRequest, PostV1AuthSecurityAuthenticatorConfirmRequestBuilder> {
  @BuiltValueField(wireName: r'code')
  String get code;

  PostV1AuthSecurityAuthenticatorConfirmRequest._();

  factory PostV1AuthSecurityAuthenticatorConfirmRequest([void updates(PostV1AuthSecurityAuthenticatorConfirmRequestBuilder b)]) = _$PostV1AuthSecurityAuthenticatorConfirmRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(PostV1AuthSecurityAuthenticatorConfirmRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<PostV1AuthSecurityAuthenticatorConfirmRequest> get serializer => _$PostV1AuthSecurityAuthenticatorConfirmRequestSerializer();
}

class _$PostV1AuthSecurityAuthenticatorConfirmRequestSerializer implements PrimitiveSerializer<PostV1AuthSecurityAuthenticatorConfirmRequest> {
  @override
  final Iterable<Type> types = const [PostV1AuthSecurityAuthenticatorConfirmRequest, _$PostV1AuthSecurityAuthenticatorConfirmRequest];

  @override
  final String wireName = r'PostV1AuthSecurityAuthenticatorConfirmRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    PostV1AuthSecurityAuthenticatorConfirmRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'code';
    yield serializers.serialize(
      object.code,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    PostV1AuthSecurityAuthenticatorConfirmRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required PostV1AuthSecurityAuthenticatorConfirmRequestBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'code':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.code = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  PostV1AuthSecurityAuthenticatorConfirmRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = PostV1AuthSecurityAuthenticatorConfirmRequestBuilder();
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

