//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:fenlow_api_client/src/model/staff_proof.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'staff_support_request.g.dart';

/// StaffSupportRequest
///
/// Properties:
/// * [workspaceId] 
/// * [proof] 
@BuiltValue()
abstract class StaffSupportRequest implements Built<StaffSupportRequest, StaffSupportRequestBuilder> {
  @BuiltValueField(wireName: r'workspaceId')
  String get workspaceId;

  @BuiltValueField(wireName: r'proof')
  StaffProof get proof;

  StaffSupportRequest._();

  factory StaffSupportRequest([void updates(StaffSupportRequestBuilder b)]) = _$StaffSupportRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(StaffSupportRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<StaffSupportRequest> get serializer => _$StaffSupportRequestSerializer();
}

class _$StaffSupportRequestSerializer implements PrimitiveSerializer<StaffSupportRequest> {
  @override
  final Iterable<Type> types = const [StaffSupportRequest, _$StaffSupportRequest];

  @override
  final String wireName = r'StaffSupportRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    StaffSupportRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'workspaceId';
    yield serializers.serialize(
      object.workspaceId,
      specifiedType: const FullType(String),
    );
    yield r'proof';
    yield serializers.serialize(
      object.proof,
      specifiedType: const FullType(StaffProof),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    StaffSupportRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required StaffSupportRequestBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'workspaceId':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.workspaceId = valueDes;
          break;
        case r'proof':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(StaffProof),
          ) as StaffProof;
          result.proof.replace(valueDes);
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  StaffSupportRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = StaffSupportRequestBuilder();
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

