//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:fenlow_api_client/src/model/staff_member.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'staff_list.g.dart';

/// StaffList
///
/// Properties:
/// * [members] 
/// * [permissions] 
@BuiltValue()
abstract class StaffList implements Built<StaffList, StaffListBuilder> {
  @BuiltValueField(wireName: r'members')
  BuiltList<StaffMember> get members;

  @BuiltValueField(wireName: r'permissions')
  BuiltList<String> get permissions;

  StaffList._();

  factory StaffList([void updates(StaffListBuilder b)]) = _$StaffList;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(StaffListBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<StaffList> get serializer => _$StaffListSerializer();
}

class _$StaffListSerializer implements PrimitiveSerializer<StaffList> {
  @override
  final Iterable<Type> types = const [StaffList, _$StaffList];

  @override
  final String wireName = r'StaffList';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    StaffList object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'members';
    yield serializers.serialize(
      object.members,
      specifiedType: const FullType(BuiltList, [FullType(StaffMember)]),
    );
    yield r'permissions';
    yield serializers.serialize(
      object.permissions,
      specifiedType: const FullType(BuiltList, [FullType(String)]),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    StaffList object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required StaffListBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'members':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(BuiltList, [FullType(StaffMember)]),
          ) as BuiltList<StaffMember>;
          result.members.replace(valueDes);
          break;
        case r'permissions':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(BuiltList, [FullType(String)]),
          ) as BuiltList<String>;
          result.permissions.replace(valueDes);
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  StaffList deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = StaffListBuilder();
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

