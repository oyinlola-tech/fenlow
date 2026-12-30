//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'post_v1_push_subscriptions_remove_request.g.dart';

/// PostV1PushSubscriptionsRemoveRequest
///
/// Properties:
/// * [endpoint] 
@BuiltValue()
abstract class PostV1PushSubscriptionsRemoveRequest implements Built<PostV1PushSubscriptionsRemoveRequest, PostV1PushSubscriptionsRemoveRequestBuilder> {
  @BuiltValueField(wireName: r'endpoint')
  String get endpoint;

  PostV1PushSubscriptionsRemoveRequest._();

  factory PostV1PushSubscriptionsRemoveRequest([void updates(PostV1PushSubscriptionsRemoveRequestBuilder b)]) = _$PostV1PushSubscriptionsRemoveRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(PostV1PushSubscriptionsRemoveRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<PostV1PushSubscriptionsRemoveRequest> get serializer => _$PostV1PushSubscriptionsRemoveRequestSerializer();
}

class _$PostV1PushSubscriptionsRemoveRequestSerializer implements PrimitiveSerializer<PostV1PushSubscriptionsRemoveRequest> {
  @override
  final Iterable<Type> types = const [PostV1PushSubscriptionsRemoveRequest, _$PostV1PushSubscriptionsRemoveRequest];

  @override
  final String wireName = r'PostV1PushSubscriptionsRemoveRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    PostV1PushSubscriptionsRemoveRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'endpoint';
    yield serializers.serialize(
      object.endpoint,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    PostV1PushSubscriptionsRemoveRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required PostV1PushSubscriptionsRemoveRequestBuilder result,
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
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  PostV1PushSubscriptionsRemoveRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = PostV1PushSubscriptionsRemoveRequestBuilder();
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

