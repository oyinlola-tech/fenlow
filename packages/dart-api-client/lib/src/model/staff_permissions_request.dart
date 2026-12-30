//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:fenlow_api_client/src/model/staff_proof.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'staff_permissions_request.g.dart';

/// StaffPermissionsRequest
///
/// Properties:
/// * [permissions] 
/// * [proof] 
@BuiltValue()
abstract class StaffPermissionsRequest implements Built<StaffPermissionsRequest, StaffPermissionsRequestBuilder> {
  @BuiltValueField(wireName: r'permissions')
  BuiltList<String> get permissions;

  @BuiltValueField(wireName: r'proof')
  StaffProof get proof;

  StaffPermissionsRequest._();

  factory StaffPermissionsRequest([void updates(StaffPermissionsRequestBuilder b)]) = _$StaffPermissionsRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(StaffPermissionsRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<StaffPermissionsRequest> get serializer => _$StaffPermissionsRequestSerializer();
}

class _$StaffPermissionsRequestSerializer implements PrimitiveSerializer<StaffPermissionsRequest> {
  @override
  final Iterable<Type> types = const [StaffPermissionsRequest, _$StaffPermissionsRequest];

  @override
  final String wireName = r'StaffPermissionsRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    StaffPermissionsRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'permissions';
    yield serializers.serialize(
      object.permissions,
      specifiedType: const FullType(BuiltList, [FullType(String)]),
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
    StaffPermissionsRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required StaffPermissionsRequestBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'permissions':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(BuiltList, [FullType(String)]),
          ) as BuiltList<String>;
          result.permissions.replace(valueDes);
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
  StaffPermissionsRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = StaffPermissionsRequestBuilder();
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

