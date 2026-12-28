//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'billing_price.g.dart';

/// BillingPrice
///
/// Properties:
/// * [currency] 
/// * [rateMinorPerGb] 
@BuiltValue()
abstract class BillingPrice implements Built<BillingPrice, BillingPriceBuilder> {
  @BuiltValueField(wireName: r'currency')
  String get currency;

  @BuiltValueField(wireName: r'rateMinorPerGb')
  int? get rateMinorPerGb;

  BillingPrice._();

  factory BillingPrice([void updates(BillingPriceBuilder b)]) = _$BillingPrice;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(BillingPriceBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<BillingPrice> get serializer => _$BillingPriceSerializer();
}

class _$BillingPriceSerializer implements PrimitiveSerializer<BillingPrice> {
  @override
  final Iterable<Type> types = const [BillingPrice, _$BillingPrice];

  @override
  final String wireName = r'BillingPrice';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    BillingPrice object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'currency';
    yield serializers.serialize(
      object.currency,
      specifiedType: const FullType(String),
    );
    yield r'rateMinorPerGb';
    yield object.rateMinorPerGb == null ? null : serializers.serialize(
      object.rateMinorPerGb,
      specifiedType: const FullType.nullable(int),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    BillingPrice object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required BillingPriceBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'currency':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.currency = valueDes;
          break;
        case r'rateMinorPerGb':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(int),
          ) as int?;
          if (valueDes == null) continue;
          result.rateMinorPerGb = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  BillingPrice deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = BillingPriceBuilder();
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

