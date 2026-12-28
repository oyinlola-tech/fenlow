//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:fenlow_api_client/src/model/activity_event.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'activity_page.g.dart';

/// ActivityPage
///
/// Properties:
/// * [events] 
/// * [next] 
@BuiltValue()
abstract class ActivityPage implements Built<ActivityPage, ActivityPageBuilder> {
  @BuiltValueField(wireName: r'events')
  BuiltList<ActivityEvent> get events;

  @BuiltValueField(wireName: r'next')
  String? get next;

  ActivityPage._();

  factory ActivityPage([void updates(ActivityPageBuilder b)]) = _$ActivityPage;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(ActivityPageBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<ActivityPage> get serializer => _$ActivityPageSerializer();
}

class _$ActivityPageSerializer implements PrimitiveSerializer<ActivityPage> {
  @override
  final Iterable<Type> types = const [ActivityPage, _$ActivityPage];

  @override
  final String wireName = r'ActivityPage';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    ActivityPage object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'events';
    yield serializers.serialize(
      object.events,
      specifiedType: const FullType(BuiltList, [FullType(ActivityEvent)]),
    );
    if (object.next != null) {
      yield r'next';
      yield serializers.serialize(
        object.next,
        specifiedType: const FullType(String),
      );
    }
  }

  @override
  Object serialize(
    Serializers serializers,
    ActivityPage object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required ActivityPageBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'events':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(BuiltList, [FullType(ActivityEvent)]),
          ) as BuiltList<ActivityEvent>;
          result.events.replace(valueDes);
          break;
        case r'next':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.next = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  ActivityPage deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = ActivityPageBuilder();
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

