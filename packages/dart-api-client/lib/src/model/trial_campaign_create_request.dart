//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:fenlow_api_client/src/model/staff_proof.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'trial_campaign_create_request.g.dart';

/// TrialCampaignCreateRequest
///
/// Properties:
/// * [start] 
/// * [end] 
/// * [max] 
/// * [proof] 
@BuiltValue()
abstract class TrialCampaignCreateRequest implements Built<TrialCampaignCreateRequest, TrialCampaignCreateRequestBuilder> {
  @BuiltValueField(wireName: r'start')
  DateTime get start;

  @BuiltValueField(wireName: r'end')
  DateTime get end;

  @BuiltValueField(wireName: r'max')
  int get max;

  @BuiltValueField(wireName: r'proof')
  StaffProof get proof;

  TrialCampaignCreateRequest._();

  factory TrialCampaignCreateRequest([void updates(TrialCampaignCreateRequestBuilder b)]) = _$TrialCampaignCreateRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(TrialCampaignCreateRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<TrialCampaignCreateRequest> get serializer => _$TrialCampaignCreateRequestSerializer();
}

class _$TrialCampaignCreateRequestSerializer implements PrimitiveSerializer<TrialCampaignCreateRequest> {
  @override
  final Iterable<Type> types = const [TrialCampaignCreateRequest, _$TrialCampaignCreateRequest];

  @override
  final String wireName = r'TrialCampaignCreateRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    TrialCampaignCreateRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'start';
    yield serializers.serialize(
      object.start,
      specifiedType: const FullType(DateTime),
    );
    yield r'end';
    yield serializers.serialize(
      object.end,
      specifiedType: const FullType(DateTime),
    );
    yield r'max';
    yield serializers.serialize(
      object.max,
      specifiedType: const FullType(int),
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
    TrialCampaignCreateRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required TrialCampaignCreateRequestBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'start':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(DateTime),
          ) as DateTime;
          result.start = valueDes;
          break;
        case r'end':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(DateTime),
          ) as DateTime;
          result.end = valueDes;
          break;
        case r'max':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.max = valueDes;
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
  TrialCampaignCreateRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = TrialCampaignCreateRequestBuilder();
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

