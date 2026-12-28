//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'billing_checkout_response.g.dart';

/// BillingCheckoutResponse
///
/// Properties:
/// * [url] 
/// * [sandbox] 
@BuiltValue()
abstract class BillingCheckoutResponse implements Built<BillingCheckoutResponse, BillingCheckoutResponseBuilder> {
  @BuiltValueField(wireName: r'url')
  String get url;

  @BuiltValueField(wireName: r'sandbox')
  bool get sandbox;

  BillingCheckoutResponse._();

  factory BillingCheckoutResponse([void updates(BillingCheckoutResponseBuilder b)]) = _$BillingCheckoutResponse;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(BillingCheckoutResponseBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<BillingCheckoutResponse> get serializer => _$BillingCheckoutResponseSerializer();
}

class _$BillingCheckoutResponseSerializer implements PrimitiveSerializer<BillingCheckoutResponse> {
  @override
  final Iterable<Type> types = const [BillingCheckoutResponse, _$BillingCheckoutResponse];

  @override
  final String wireName = r'BillingCheckoutResponse';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    BillingCheckoutResponse object, {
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
    BillingCheckoutResponse object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required BillingCheckoutResponseBuilder result,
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
  BillingCheckoutResponse deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = BillingCheckoutResponseBuilder();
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

