//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'issue_ios_device_challenge_request.g.dart';

/// IssueIOSDeviceChallengeRequest
///
/// Properties:
/// * [purpose] 
@BuiltValue()
abstract class IssueIOSDeviceChallengeRequest implements Built<IssueIOSDeviceChallengeRequest, IssueIOSDeviceChallengeRequestBuilder> {
  @BuiltValueField(wireName: r'purpose')
  IssueIOSDeviceChallengeRequestPurposeEnum get purpose;
  // enum purposeEnum {  enroll,  assert,  };

  IssueIOSDeviceChallengeRequest._();

  factory IssueIOSDeviceChallengeRequest([void updates(IssueIOSDeviceChallengeRequestBuilder b)]) = _$IssueIOSDeviceChallengeRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(IssueIOSDeviceChallengeRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<IssueIOSDeviceChallengeRequest> get serializer => _$IssueIOSDeviceChallengeRequestSerializer();
}

class _$IssueIOSDeviceChallengeRequestSerializer implements PrimitiveSerializer<IssueIOSDeviceChallengeRequest> {
  @override
  final Iterable<Type> types = const [IssueIOSDeviceChallengeRequest, _$IssueIOSDeviceChallengeRequest];

  @override
  final String wireName = r'IssueIOSDeviceChallengeRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    IssueIOSDeviceChallengeRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'purpose';
    yield serializers.serialize(
      object.purpose,
      specifiedType: const FullType(IssueIOSDeviceChallengeRequestPurposeEnum),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    IssueIOSDeviceChallengeRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required IssueIOSDeviceChallengeRequestBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'purpose':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(IssueIOSDeviceChallengeRequestPurposeEnum),
          ) as IssueIOSDeviceChallengeRequestPurposeEnum;
          result.purpose = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  IssueIOSDeviceChallengeRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = IssueIOSDeviceChallengeRequestBuilder();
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

class IssueIOSDeviceChallengeRequestPurposeEnum extends EnumClass {

  @BuiltValueEnumConst(wireName: r'enroll')
  static const IssueIOSDeviceChallengeRequestPurposeEnum enroll = _$issueIOSDeviceChallengeRequestPurposeEnum_enroll;
  @BuiltValueEnumConst(wireName: r'assert')
  static const IssueIOSDeviceChallengeRequestPurposeEnum assert_ = _$issueIOSDeviceChallengeRequestPurposeEnum_assert_;

  static Serializer<IssueIOSDeviceChallengeRequestPurposeEnum> get serializer => _$issueIOSDeviceChallengeRequestPurposeEnumSerializer;

  const IssueIOSDeviceChallengeRequestPurposeEnum._(String name): super(name);

  static BuiltSet<IssueIOSDeviceChallengeRequestPurposeEnum> get values => _$issueIOSDeviceChallengeRequestPurposeEnumValues;
  static IssueIOSDeviceChallengeRequestPurposeEnum valueOf(String name) => _$issueIOSDeviceChallengeRequestPurposeEnumValueOf(name);
}

