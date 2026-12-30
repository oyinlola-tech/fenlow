//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'post_v1_push_subscriptions_request_keys.g.dart';

/// PostV1PushSubscriptionsRequestKeys
///
/// Properties:
/// * [p256dh] 
/// * [auth] 
@BuiltValue()
abstract class PostV1PushSubscriptionsRequestKeys implements Built<PostV1PushSubscriptionsRequestKeys, PostV1PushSubscriptionsRequestKeysBuilder> {
  @BuiltValueField(wireName: r'p256dh')
  String get p256dh;

  @BuiltValueField(wireName: r'auth')
  String get auth;

  PostV1PushSubscriptionsRequestKeys._();

  factory PostV1PushSubscriptionsRequestKeys([void updates(PostV1PushSubscriptionsRequestKeysBuilder b)]) = _$PostV1PushSubscriptionsRequestKeys;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(PostV1PushSubscriptionsRequestKeysBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<PostV1PushSubscriptionsRequestKeys> get serializer => _$PostV1PushSubscriptionsRequestKeysSerializer();
}

class _$PostV1PushSubscriptionsRequestKeysSerializer implements PrimitiveSerializer<PostV1PushSubscriptionsRequestKeys> {
  @override
  final Iterable<Type> types = const [PostV1PushSubscriptionsRequestKeys, _$PostV1PushSubscriptionsRequestKeys];

  @override
  final String wireName = r'PostV1PushSubscriptionsRequestKeys';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    PostV1PushSubscriptionsRequestKeys object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'p256dh';
    yield serializers.serialize(
      object.p256dh,
      specifiedType: const FullType(String),
    );
    yield r'auth';
    yield serializers.serialize(
      object.auth,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    PostV1PushSubscriptionsRequestKeys object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required PostV1PushSubscriptionsRequestKeysBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'p256dh':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.p256dh = valueDes;
          break;
        case r'auth':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.auth = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  PostV1PushSubscriptionsRequestKeys deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = PostV1PushSubscriptionsRequestKeysBuilder();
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

