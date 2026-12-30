//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'notification_settings.g.dart';

/// NotificationSettings
///
/// Properties:
/// * [email] 
/// * [push] 
/// * [publicKey] 
@BuiltValue()
abstract class NotificationSettings implements Built<NotificationSettings, NotificationSettingsBuilder> {
  @BuiltValueField(wireName: r'email')
  bool get email;

  @BuiltValueField(wireName: r'push')
  bool get push;

  @BuiltValueField(wireName: r'publicKey')
  String get publicKey;

  NotificationSettings._();

  factory NotificationSettings([void updates(NotificationSettingsBuilder b)]) = _$NotificationSettings;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(NotificationSettingsBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<NotificationSettings> get serializer => _$NotificationSettingsSerializer();
}

class _$NotificationSettingsSerializer implements PrimitiveSerializer<NotificationSettings> {
  @override
  final Iterable<Type> types = const [NotificationSettings, _$NotificationSettings];

  @override
  final String wireName = r'NotificationSettings';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    NotificationSettings object, {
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
    yield r'publicKey';
    yield serializers.serialize(
      object.publicKey,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    NotificationSettings object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required NotificationSettingsBuilder result,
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
        case r'publicKey':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.publicKey = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  NotificationSettings deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = NotificationSettingsBuilder();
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

