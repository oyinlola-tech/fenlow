//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:fenlow_api_client/src/model/staff_action_proof.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'post_v1_admin_billing_prices_request.g.dart';

/// PostV1AdminBillingPricesRequest
///
/// Properties:
/// * [currency] 
/// * [rateMinorPerGb] 
/// * [proof] 
@BuiltValue()
abstract class PostV1AdminBillingPricesRequest implements Built<PostV1AdminBillingPricesRequest, PostV1AdminBillingPricesRequestBuilder> {
  @BuiltValueField(wireName: r'currency')
  String get currency;

  @BuiltValueField(wireName: r'rateMinorPerGb')
  int get rateMinorPerGb;

  @BuiltValueField(wireName: r'proof')
  StaffActionProof get proof;

  PostV1AdminBillingPricesRequest._();

  factory PostV1AdminBillingPricesRequest([void updates(PostV1AdminBillingPricesRequestBuilder b)]) = _$PostV1AdminBillingPricesRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(PostV1AdminBillingPricesRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<PostV1AdminBillingPricesRequest> get serializer => _$PostV1AdminBillingPricesRequestSerializer();
}

class _$PostV1AdminBillingPricesRequestSerializer implements PrimitiveSerializer<PostV1AdminBillingPricesRequest> {
  @override
  final Iterable<Type> types = const [PostV1AdminBillingPricesRequest, _$PostV1AdminBillingPricesRequest];

  @override
  final String wireName = r'PostV1AdminBillingPricesRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    PostV1AdminBillingPricesRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'currency';
    yield serializers.serialize(
      object.currency,
      specifiedType: const FullType(String),
    );
    yield r'rateMinorPerGb';
    yield serializers.serialize(
      object.rateMinorPerGb,
      specifiedType: const FullType(int),
    );
    yield r'proof';
    yield serializers.serialize(
      object.proof,
      specifiedType: const FullType(StaffActionProof),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    PostV1AdminBillingPricesRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required PostV1AdminBillingPricesRequestBuilder result,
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
            specifiedType: const FullType(int),
          ) as int;
          result.rateMinorPerGb = valueDes;
          break;
        case r'proof':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(StaffActionProof),
          ) as StaffActionProof;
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
  PostV1AdminBillingPricesRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = PostV1AdminBillingPricesRequestBuilder();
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

