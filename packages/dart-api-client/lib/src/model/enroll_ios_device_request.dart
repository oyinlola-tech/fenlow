//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'enroll_ios_device_request.g.dart';

/// EnrollIOSDeviceRequest
///
/// Properties:
/// * [challenge] 
/// * [keyId] 
/// * [attestation] 
@BuiltValue()
abstract class EnrollIOSDeviceRequest implements Built<EnrollIOSDeviceRequest, EnrollIOSDeviceRequestBuilder> {
  @BuiltValueField(wireName: r'challenge')
  String get challenge;

  @BuiltValueField(wireName: r'keyId')
  String get keyId;

  @BuiltValueField(wireName: r'attestation')
  String get attestation;

  EnrollIOSDeviceRequest._();

  factory EnrollIOSDeviceRequest([void updates(EnrollIOSDeviceRequestBuilder b)]) = _$EnrollIOSDeviceRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(EnrollIOSDeviceRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<EnrollIOSDeviceRequest> get serializer => _$EnrollIOSDeviceRequestSerializer();
}

class _$EnrollIOSDeviceRequestSerializer implements PrimitiveSerializer<EnrollIOSDeviceRequest> {
  @override
  final Iterable<Type> types = const [EnrollIOSDeviceRequest, _$EnrollIOSDeviceRequest];

  @override
  final String wireName = r'EnrollIOSDeviceRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    EnrollIOSDeviceRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'challenge';
    yield serializers.serialize(
      object.challenge,
      specifiedType: const FullType(String),
    );
    yield r'keyId';
    yield serializers.serialize(
      object.keyId,
      specifiedType: const FullType(String),
    );
    yield r'attestation';
    yield serializers.serialize(
      object.attestation,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    EnrollIOSDeviceRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required EnrollIOSDeviceRequestBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'challenge':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.challenge = valueDes;
          break;
        case r'keyId':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.keyId = valueDes;
          break;
        case r'attestation':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.attestation = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  EnrollIOSDeviceRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = EnrollIOSDeviceRequestBuilder();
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

