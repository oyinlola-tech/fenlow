//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'post_v1_auth_security_password_request.g.dart';

/// PostV1AuthSecurityPasswordRequest
///
/// Properties:
/// * [password] 
/// * [nextPassword] 
/// * [code] 
/// * [proof] 
@BuiltValue()
abstract class PostV1AuthSecurityPasswordRequest implements Built<PostV1AuthSecurityPasswordRequest, PostV1AuthSecurityPasswordRequestBuilder> {
  @BuiltValueField(wireName: r'password')
  String get password;

  @BuiltValueField(wireName: r'nextPassword')
  String get nextPassword;

  @BuiltValueField(wireName: r'code')
  String get code;

  @BuiltValueField(wireName: r'proof')
  String get proof;

  PostV1AuthSecurityPasswordRequest._();

  factory PostV1AuthSecurityPasswordRequest([void updates(PostV1AuthSecurityPasswordRequestBuilder b)]) = _$PostV1AuthSecurityPasswordRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(PostV1AuthSecurityPasswordRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<PostV1AuthSecurityPasswordRequest> get serializer => _$PostV1AuthSecurityPasswordRequestSerializer();
}

class _$PostV1AuthSecurityPasswordRequestSerializer implements PrimitiveSerializer<PostV1AuthSecurityPasswordRequest> {
  @override
  final Iterable<Type> types = const [PostV1AuthSecurityPasswordRequest, _$PostV1AuthSecurityPasswordRequest];

  @override
  final String wireName = r'PostV1AuthSecurityPasswordRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    PostV1AuthSecurityPasswordRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'password';
    yield serializers.serialize(
      object.password,
      specifiedType: const FullType(String),
    );
    yield r'nextPassword';
    yield serializers.serialize(
      object.nextPassword,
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
    PostV1AuthSecurityPasswordRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required PostV1AuthSecurityPasswordRequestBuilder result,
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
        case r'nextPassword':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.nextPassword = valueDes;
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
  PostV1AuthSecurityPasswordRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = PostV1AuthSecurityPasswordRequestBuilder();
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

