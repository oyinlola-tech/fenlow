//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'staff_enrollment_request.g.dart';

/// StaffEnrollmentRequest
///
/// Properties:
/// * [token] 
/// * [password] 
/// * [code] 
@BuiltValue()
abstract class StaffEnrollmentRequest implements Built<StaffEnrollmentRequest, StaffEnrollmentRequestBuilder> {
  @BuiltValueField(wireName: r'token')
  String get token;

  @BuiltValueField(wireName: r'password')
  String get password;

  @BuiltValueField(wireName: r'code')
  String? get code;

  StaffEnrollmentRequest._();

  factory StaffEnrollmentRequest([void updates(StaffEnrollmentRequestBuilder b)]) = _$StaffEnrollmentRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(StaffEnrollmentRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<StaffEnrollmentRequest> get serializer => _$StaffEnrollmentRequestSerializer();
}

class _$StaffEnrollmentRequestSerializer implements PrimitiveSerializer<StaffEnrollmentRequest> {
  @override
  final Iterable<Type> types = const [StaffEnrollmentRequest, _$StaffEnrollmentRequest];

  @override
  final String wireName = r'StaffEnrollmentRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    StaffEnrollmentRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'token';
    yield serializers.serialize(
      object.token,
      specifiedType: const FullType(String),
    );
    yield r'password';
    yield serializers.serialize(
      object.password,
      specifiedType: const FullType(String),
    );
    if (object.code != null) {
      yield r'code';
      yield serializers.serialize(
        object.code,
        specifiedType: const FullType(String),
      );
    }
  }

  @override
  Object serialize(
    Serializers serializers,
    StaffEnrollmentRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required StaffEnrollmentRequestBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'token':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.token = valueDes;
          break;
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
  StaffEnrollmentRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = StaffEnrollmentRequestBuilder();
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

