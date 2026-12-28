//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'customer_security.g.dart';

/// CustomerSecurity
///
/// Properties:
/// * [authenticatorEnabled] 
/// * [passkeyEnabled] 
@BuiltValue()
abstract class CustomerSecurity implements Built<CustomerSecurity, CustomerSecurityBuilder> {
  @BuiltValueField(wireName: r'authenticatorEnabled')
  bool get authenticatorEnabled;

  @BuiltValueField(wireName: r'passkeyEnabled')
  bool get passkeyEnabled;

  CustomerSecurity._();

  factory CustomerSecurity([void updates(CustomerSecurityBuilder b)]) = _$CustomerSecurity;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(CustomerSecurityBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<CustomerSecurity> get serializer => _$CustomerSecuritySerializer();
}

class _$CustomerSecuritySerializer implements PrimitiveSerializer<CustomerSecurity> {
  @override
  final Iterable<Type> types = const [CustomerSecurity, _$CustomerSecurity];

  @override
  final String wireName = r'CustomerSecurity';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    CustomerSecurity object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'authenticatorEnabled';
    yield serializers.serialize(
      object.authenticatorEnabled,
      specifiedType: const FullType(bool),
    );
    yield r'passkeyEnabled';
    yield serializers.serialize(
      object.passkeyEnabled,
      specifiedType: const FullType(bool),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    CustomerSecurity object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required CustomerSecurityBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'authenticatorEnabled':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(bool),
          ) as bool;
          result.authenticatorEnabled = valueDes;
          break;
        case r'passkeyEnabled':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(bool),
          ) as bool;
          result.passkeyEnabled = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  CustomerSecurity deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = CustomerSecurityBuilder();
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

