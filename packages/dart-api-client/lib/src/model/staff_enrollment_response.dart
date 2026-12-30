//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'staff_enrollment_response.g.dart';

/// StaffEnrollmentResponse
///
/// Properties:
/// * [secret] 
@BuiltValue()
abstract class StaffEnrollmentResponse implements Built<StaffEnrollmentResponse, StaffEnrollmentResponseBuilder> {
  @BuiltValueField(wireName: r'secret')
  String get secret;

  StaffEnrollmentResponse._();

  factory StaffEnrollmentResponse([void updates(StaffEnrollmentResponseBuilder b)]) = _$StaffEnrollmentResponse;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(StaffEnrollmentResponseBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<StaffEnrollmentResponse> get serializer => _$StaffEnrollmentResponseSerializer();
}

class _$StaffEnrollmentResponseSerializer implements PrimitiveSerializer<StaffEnrollmentResponse> {
  @override
  final Iterable<Type> types = const [StaffEnrollmentResponse, _$StaffEnrollmentResponse];

  @override
  final String wireName = r'StaffEnrollmentResponse';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    StaffEnrollmentResponse object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'secret';
    yield serializers.serialize(
      object.secret,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    StaffEnrollmentResponse object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required StaffEnrollmentResponseBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'secret':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.secret = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  StaffEnrollmentResponse deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = StaffEnrollmentResponseBuilder();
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

