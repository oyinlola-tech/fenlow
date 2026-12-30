//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'billing_checkout.g.dart';

/// BillingCheckout
///
/// Properties:
/// * [url] 
/// * [sandbox] 
@BuiltValue()
abstract class BillingCheckout implements Built<BillingCheckout, BillingCheckoutBuilder> {
  @BuiltValueField(wireName: r'url')
  String get url;

  @BuiltValueField(wireName: r'sandbox')
  bool get sandbox;

  BillingCheckout._();

  factory BillingCheckout([void updates(BillingCheckoutBuilder b)]) = _$BillingCheckout;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(BillingCheckoutBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<BillingCheckout> get serializer => _$BillingCheckoutSerializer();
}

class _$BillingCheckoutSerializer implements PrimitiveSerializer<BillingCheckout> {
  @override
  final Iterable<Type> types = const [BillingCheckout, _$BillingCheckout];

  @override
  final String wireName = r'BillingCheckout';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    BillingCheckout object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'url';
    yield serializers.serialize(
      object.url,
      specifiedType: const FullType(String),
    );
    yield r'sandbox';
    yield serializers.serialize(
      object.sandbox,
      specifiedType: const FullType(bool),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    BillingCheckout object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required BillingCheckoutBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'url':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.url = valueDes;
          break;
        case r'sandbox':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(bool),
          ) as bool;
          result.sandbox = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  BillingCheckout deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = BillingCheckoutBuilder();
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

