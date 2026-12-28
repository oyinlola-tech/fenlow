//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:fenlow_api_client/src/model/customer_result.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'customer_search.g.dart';

/// CustomerSearch
///
/// Properties:
/// * [users] 
/// * [workspaces] 
@BuiltValue()
abstract class CustomerSearch implements Built<CustomerSearch, CustomerSearchBuilder> {
  @BuiltValueField(wireName: r'users')
  BuiltList<CustomerResult> get users;

  @BuiltValueField(wireName: r'workspaces')
  BuiltList<CustomerResult> get workspaces;

  CustomerSearch._();

  factory CustomerSearch([void updates(CustomerSearchBuilder b)]) = _$CustomerSearch;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(CustomerSearchBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<CustomerSearch> get serializer => _$CustomerSearchSerializer();
}

class _$CustomerSearchSerializer implements PrimitiveSerializer<CustomerSearch> {
  @override
  final Iterable<Type> types = const [CustomerSearch, _$CustomerSearch];

  @override
  final String wireName = r'CustomerSearch';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    CustomerSearch object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'users';
    yield serializers.serialize(
      object.users,
      specifiedType: const FullType(BuiltList, [FullType(CustomerResult)]),
    );
    yield r'workspaces';
    yield serializers.serialize(
      object.workspaces,
      specifiedType: const FullType(BuiltList, [FullType(CustomerResult)]),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    CustomerSearch object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required CustomerSearchBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'users':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(BuiltList, [FullType(CustomerResult)]),
          ) as BuiltList<CustomerResult>;
          result.users.replace(valueDes);
          break;
        case r'workspaces':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(BuiltList, [FullType(CustomerResult)]),
          ) as BuiltList<CustomerResult>;
          result.workspaces.replace(valueDes);
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  CustomerSearch deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = CustomerSearchBuilder();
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

