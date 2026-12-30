//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'billing_checkout_request.g.dart';

/// BillingCheckoutRequest
///
/// Properties:
/// * [purpose] 
/// * [country] 
@BuiltValue()
abstract class BillingCheckoutRequest implements Built<BillingCheckoutRequest, BillingCheckoutRequestBuilder> {
  @BuiltValueField(wireName: r'purpose')
  BillingCheckoutRequestPurposeEnum get purpose;
  // enum purposeEnum {  fixed,  payg,  subscription,  subscription_portal,  };

  @BuiltValueField(wireName: r'country')
  String get country;

  BillingCheckoutRequest._();

  factory BillingCheckoutRequest([void updates(BillingCheckoutRequestBuilder b)]) = _$BillingCheckoutRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(BillingCheckoutRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<BillingCheckoutRequest> get serializer => _$BillingCheckoutRequestSerializer();
}

class _$BillingCheckoutRequestSerializer implements PrimitiveSerializer<BillingCheckoutRequest> {
  @override
  final Iterable<Type> types = const [BillingCheckoutRequest, _$BillingCheckoutRequest];

  @override
  final String wireName = r'BillingCheckoutRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    BillingCheckoutRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'purpose';
    yield serializers.serialize(
      object.purpose,
      specifiedType: const FullType(BillingCheckoutRequestPurposeEnum),
    );
    yield r'country';
    yield serializers.serialize(
      object.country,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    BillingCheckoutRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required BillingCheckoutRequestBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'purpose':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(BillingCheckoutRequestPurposeEnum),
          ) as BillingCheckoutRequestPurposeEnum;
          result.purpose = valueDes;
          break;
        case r'country':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.country = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  BillingCheckoutRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = BillingCheckoutRequestBuilder();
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

class BillingCheckoutRequestPurposeEnum extends EnumClass {

  @BuiltValueEnumConst(wireName: r'fixed')
  static const BillingCheckoutRequestPurposeEnum fixed = _$billingCheckoutRequestPurposeEnum_fixed;
  @BuiltValueEnumConst(wireName: r'payg')
  static const BillingCheckoutRequestPurposeEnum payg = _$billingCheckoutRequestPurposeEnum_payg;
  @BuiltValueEnumConst(wireName: r'subscription')
  static const BillingCheckoutRequestPurposeEnum subscription = _$billingCheckoutRequestPurposeEnum_subscription;
  @BuiltValueEnumConst(wireName: r'subscription_portal')
  static const BillingCheckoutRequestPurposeEnum subscriptionPortal = _$billingCheckoutRequestPurposeEnum_subscriptionPortal;

  static Serializer<BillingCheckoutRequestPurposeEnum> get serializer => _$billingCheckoutRequestPurposeEnumSerializer;

  const BillingCheckoutRequestPurposeEnum._(String name): super(name);

  static BuiltSet<BillingCheckoutRequestPurposeEnum> get values => _$billingCheckoutRequestPurposeEnumValues;
  static BillingCheckoutRequestPurposeEnum valueOf(String name) => _$billingCheckoutRequestPurposeEnumValueOf(name);
}

