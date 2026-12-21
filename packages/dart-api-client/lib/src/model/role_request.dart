//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'role_request.g.dart';

/// RoleRequest
///
/// Properties:
/// * [role] 
@BuiltValue()
abstract class RoleRequest implements Built<RoleRequest, RoleRequestBuilder> {
  @BuiltValueField(wireName: r'role')
  String get role;

  RoleRequest._();

  factory RoleRequest([void updates(RoleRequestBuilder b)]) = _$RoleRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(RoleRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<RoleRequest> get serializer => _$RoleRequestSerializer();
}

class _$RoleRequestSerializer implements PrimitiveSerializer<RoleRequest> {
  @override
  final Iterable<Type> types = const [RoleRequest, _$RoleRequest];

  @override
  final String wireName = r'RoleRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    RoleRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'role';
    yield serializers.serialize(
      object.role,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    RoleRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required RoleRequestBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'role':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.role = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  RoleRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = RoleRequestBuilder();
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

