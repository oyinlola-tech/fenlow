//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'notification_settings_request.g.dart';

/// NotificationSettingsRequest
///
/// Properties:
/// * [email] 
/// * [push] 
@BuiltValue()
abstract class NotificationSettingsRequest implements Built<NotificationSettingsRequest, NotificationSettingsRequestBuilder> {
  @BuiltValueField(wireName: r'email')
  bool get email;

  @BuiltValueField(wireName: r'push')
  bool get push;

  NotificationSettingsRequest._();

  factory NotificationSettingsRequest([void updates(NotificationSettingsRequestBuilder b)]) = _$NotificationSettingsRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(NotificationSettingsRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<NotificationSettingsRequest> get serializer => _$NotificationSettingsRequestSerializer();
}

class _$NotificationSettingsRequestSerializer implements PrimitiveSerializer<NotificationSettingsRequest> {
  @override
  final Iterable<Type> types = const [NotificationSettingsRequest, _$NotificationSettingsRequest];

  @override
  final String wireName = r'NotificationSettingsRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    NotificationSettingsRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'email';
    yield serializers.serialize(
      object.email,
      specifiedType: const FullType(bool),
    );
    yield r'push';
    yield serializers.serialize(
      object.push,
      specifiedType: const FullType(bool),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    NotificationSettingsRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required NotificationSettingsRequestBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'email':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(bool),
          ) as bool;
          result.email = valueDes;
          break;
        case r'push':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(bool),
          ) as bool;
          result.push = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  NotificationSettingsRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = NotificationSettingsRequestBuilder();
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

