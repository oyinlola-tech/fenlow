//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'staff_support_note_request.g.dart';

/// StaffSupportNoteRequest
///
/// Properties:
/// * [body] 
@BuiltValue()
abstract class StaffSupportNoteRequest implements Built<StaffSupportNoteRequest, StaffSupportNoteRequestBuilder> {
  @BuiltValueField(wireName: r'body')
  String get body;

  StaffSupportNoteRequest._();

  factory StaffSupportNoteRequest([void updates(StaffSupportNoteRequestBuilder b)]) = _$StaffSupportNoteRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(StaffSupportNoteRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<StaffSupportNoteRequest> get serializer => _$StaffSupportNoteRequestSerializer();
}

class _$StaffSupportNoteRequestSerializer implements PrimitiveSerializer<StaffSupportNoteRequest> {
  @override
  final Iterable<Type> types = const [StaffSupportNoteRequest, _$StaffSupportNoteRequest];

  @override
  final String wireName = r'StaffSupportNoteRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    StaffSupportNoteRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'body';
    yield serializers.serialize(
      object.body,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    StaffSupportNoteRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required StaffSupportNoteRequestBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'body':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.body = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  StaffSupportNoteRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = StaffSupportNoteRequestBuilder();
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

