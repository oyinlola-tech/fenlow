//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:fenlow_api_client/src/model/staff_proof.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'trial_campaign_action_request.g.dart';

/// TrialCampaignActionRequest
///
/// Properties:
/// * [proof] 
@BuiltValue()
abstract class TrialCampaignActionRequest implements Built<TrialCampaignActionRequest, TrialCampaignActionRequestBuilder> {
  @BuiltValueField(wireName: r'proof')
  StaffProof get proof;

  TrialCampaignActionRequest._();

  factory TrialCampaignActionRequest([void updates(TrialCampaignActionRequestBuilder b)]) = _$TrialCampaignActionRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(TrialCampaignActionRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<TrialCampaignActionRequest> get serializer => _$TrialCampaignActionRequestSerializer();
}

class _$TrialCampaignActionRequestSerializer implements PrimitiveSerializer<TrialCampaignActionRequest> {
  @override
  final Iterable<Type> types = const [TrialCampaignActionRequest, _$TrialCampaignActionRequest];

  @override
  final String wireName = r'TrialCampaignActionRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    TrialCampaignActionRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'proof';
    yield serializers.serialize(
      object.proof,
      specifiedType: const FullType(StaffProof),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    TrialCampaignActionRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required TrialCampaignActionRequestBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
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
  TrialCampaignActionRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = TrialCampaignActionRequestBuilder();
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

