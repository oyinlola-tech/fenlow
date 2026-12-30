//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:fenlow_api_client/src/model/post_v1_push_subscriptions_request_keys.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'post_v1_push_subscriptions_request.g.dart';

/// PostV1PushSubscriptionsRequest
///
/// Properties:
/// * [endpoint] 
/// * [keys] 
@BuiltValue()
abstract class PostV1PushSubscriptionsRequest implements Built<PostV1PushSubscriptionsRequest, PostV1PushSubscriptionsRequestBuilder> {
  @BuiltValueField(wireName: r'endpoint')
  String get endpoint;

  @BuiltValueField(wireName: r'keys')
  PostV1PushSubscriptionsRequestKeys get keys;

  PostV1PushSubscriptionsRequest._();

  factory PostV1PushSubscriptionsRequest([void updates(PostV1PushSubscriptionsRequestBuilder b)]) = _$PostV1PushSubscriptionsRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(PostV1PushSubscriptionsRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<PostV1PushSubscriptionsRequest> get serializer => _$PostV1PushSubscriptionsRequestSerializer();
}

class _$PostV1PushSubscriptionsRequestSerializer implements PrimitiveSerializer<PostV1PushSubscriptionsRequest> {
  @override
  final Iterable<Type> types = const [PostV1PushSubscriptionsRequest, _$PostV1PushSubscriptionsRequest];

  @override
  final String wireName = r'PostV1PushSubscriptionsRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    PostV1PushSubscriptionsRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'endpoint';
    yield serializers.serialize(
      object.endpoint,
      specifiedType: const FullType(String),
    );
    yield r'keys';
    yield serializers.serialize(
      object.keys,
      specifiedType: const FullType(PostV1PushSubscriptionsRequestKeys),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    PostV1PushSubscriptionsRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required PostV1PushSubscriptionsRequestBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'endpoint':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.endpoint = valueDes;
          break;
        case r'keys':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(PostV1PushSubscriptionsRequestKeys),
          ) as PostV1PushSubscriptionsRequestKeys;
          result.keys.replace(valueDes);
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  PostV1PushSubscriptionsRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = PostV1PushSubscriptionsRequestBuilder();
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

