//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'issue_ios_device_challenge200_response.g.dart';

/// IssueIOSDeviceChallenge200Response
///
/// Properties:
/// * [challenge] 
@BuiltValue()
abstract class IssueIOSDeviceChallenge200Response implements Built<IssueIOSDeviceChallenge200Response, IssueIOSDeviceChallenge200ResponseBuilder> {
  @BuiltValueField(wireName: r'challenge')
  String get challenge;

  IssueIOSDeviceChallenge200Response._();

  factory IssueIOSDeviceChallenge200Response([void updates(IssueIOSDeviceChallenge200ResponseBuilder b)]) = _$IssueIOSDeviceChallenge200Response;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(IssueIOSDeviceChallenge200ResponseBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<IssueIOSDeviceChallenge200Response> get serializer => _$IssueIOSDeviceChallenge200ResponseSerializer();
}

class _$IssueIOSDeviceChallenge200ResponseSerializer implements PrimitiveSerializer<IssueIOSDeviceChallenge200Response> {
  @override
  final Iterable<Type> types = const [IssueIOSDeviceChallenge200Response, _$IssueIOSDeviceChallenge200Response];

  @override
  final String wireName = r'IssueIOSDeviceChallenge200Response';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    IssueIOSDeviceChallenge200Response object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'challenge';
    yield serializers.serialize(
      object.challenge,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    IssueIOSDeviceChallenge200Response object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required IssueIOSDeviceChallenge200ResponseBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'challenge':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.challenge = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  IssueIOSDeviceChallenge200Response deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = IssueIOSDeviceChallenge200ResponseBuilder();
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

