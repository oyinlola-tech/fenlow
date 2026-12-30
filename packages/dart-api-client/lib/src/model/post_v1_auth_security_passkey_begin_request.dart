//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'post_v1_auth_security_passkey_begin_request.g.dart';

/// PostV1AuthSecurityPasskeyBeginRequest
///
/// Properties:
/// * [password] 
/// * [code] 
@BuiltValue()
abstract class PostV1AuthSecurityPasskeyBeginRequest implements Built<PostV1AuthSecurityPasskeyBeginRequest, PostV1AuthSecurityPasskeyBeginRequestBuilder> {
  @BuiltValueField(wireName: r'password')
  String get password;

  @BuiltValueField(wireName: r'code')
  String get code;

  PostV1AuthSecurityPasskeyBeginRequest._();

  factory PostV1AuthSecurityPasskeyBeginRequest([void updates(PostV1AuthSecurityPasskeyBeginRequestBuilder b)]) = _$PostV1AuthSecurityPasskeyBeginRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(PostV1AuthSecurityPasskeyBeginRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<PostV1AuthSecurityPasskeyBeginRequest> get serializer => _$PostV1AuthSecurityPasskeyBeginRequestSerializer();
}

class _$PostV1AuthSecurityPasskeyBeginRequestSerializer implements PrimitiveSerializer<PostV1AuthSecurityPasskeyBeginRequest> {
  @override
  final Iterable<Type> types = const [PostV1AuthSecurityPasskeyBeginRequest, _$PostV1AuthSecurityPasskeyBeginRequest];

  @override
  final String wireName = r'PostV1AuthSecurityPasskeyBeginRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    PostV1AuthSecurityPasskeyBeginRequest object, {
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
  }

  @override
  Object serialize(
    Serializers serializers,
    PostV1AuthSecurityPasskeyBeginRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required PostV1AuthSecurityPasskeyBeginRequestBuilder result,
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
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  PostV1AuthSecurityPasskeyBeginRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = PostV1AuthSecurityPasskeyBeginRequestBuilder();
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

