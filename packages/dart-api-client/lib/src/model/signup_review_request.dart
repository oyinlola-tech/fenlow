//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:fenlow_api_client/src/model/staff_proof.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'signup_review_request.g.dart';

/// SignupReviewRequest
///
/// Properties:
/// * [excluded] 
/// * [proof] 
@BuiltValue()
abstract class SignupReviewRequest implements Built<SignupReviewRequest, SignupReviewRequestBuilder> {
  @BuiltValueField(wireName: r'excluded')
  bool get excluded;

  @BuiltValueField(wireName: r'proof')
  StaffProof get proof;

  SignupReviewRequest._();

  factory SignupReviewRequest([void updates(SignupReviewRequestBuilder b)]) = _$SignupReviewRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(SignupReviewRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<SignupReviewRequest> get serializer => _$SignupReviewRequestSerializer();
}

class _$SignupReviewRequestSerializer implements PrimitiveSerializer<SignupReviewRequest> {
  @override
  final Iterable<Type> types = const [SignupReviewRequest, _$SignupReviewRequest];

  @override
  final String wireName = r'SignupReviewRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    SignupReviewRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'excluded';
    yield serializers.serialize(
      object.excluded,
      specifiedType: const FullType(bool),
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
    SignupReviewRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required SignupReviewRequestBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'excluded':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(bool),
          ) as bool;
          result.excluded = valueDes;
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
  SignupReviewRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = SignupReviewRequestBuilder();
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

