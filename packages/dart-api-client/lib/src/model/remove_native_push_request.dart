//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'remove_native_push_request.g.dart';

/// RemoveNativePushRequest
///
/// Properties:
/// * [token] 
@BuiltValue()
abstract class RemoveNativePushRequest implements Built<RemoveNativePushRequest, RemoveNativePushRequestBuilder> {
  @BuiltValueField(wireName: r'token')
  String get token;

  RemoveNativePushRequest._();

  factory RemoveNativePushRequest([void updates(RemoveNativePushRequestBuilder b)]) = _$RemoveNativePushRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(RemoveNativePushRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<RemoveNativePushRequest> get serializer => _$RemoveNativePushRequestSerializer();
}

class _$RemoveNativePushRequestSerializer implements PrimitiveSerializer<RemoveNativePushRequest> {
  @override
  final Iterable<Type> types = const [RemoveNativePushRequest, _$RemoveNativePushRequest];

  @override
  final String wireName = r'RemoveNativePushRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    RemoveNativePushRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'token';
    yield serializers.serialize(
      object.token,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    RemoveNativePushRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required RemoveNativePushRequestBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'token':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.token = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  RemoveNativePushRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = RemoveNativePushRequestBuilder();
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

