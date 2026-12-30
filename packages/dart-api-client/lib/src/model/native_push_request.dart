//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'native_push_request.g.dart';

/// NativePushRequest
///
/// Properties:
/// * [token] 
/// * [platform] 
@BuiltValue()
abstract class NativePushRequest implements Built<NativePushRequest, NativePushRequestBuilder> {
  @BuiltValueField(wireName: r'token')
  String get token;

  @BuiltValueField(wireName: r'platform')
  NativePushRequestPlatformEnum get platform;
  // enum platformEnum {  android,  ios,  };

  NativePushRequest._();

  factory NativePushRequest([void updates(NativePushRequestBuilder b)]) = _$NativePushRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(NativePushRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<NativePushRequest> get serializer => _$NativePushRequestSerializer();
}

class _$NativePushRequestSerializer implements PrimitiveSerializer<NativePushRequest> {
  @override
  final Iterable<Type> types = const [NativePushRequest, _$NativePushRequest];

  @override
  final String wireName = r'NativePushRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    NativePushRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'token';
    yield serializers.serialize(
      object.token,
      specifiedType: const FullType(String),
    );
    yield r'platform';
    yield serializers.serialize(
      object.platform,
      specifiedType: const FullType(NativePushRequestPlatformEnum),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    NativePushRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required NativePushRequestBuilder result,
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
        case r'platform':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(NativePushRequestPlatformEnum),
          ) as NativePushRequestPlatformEnum;
          result.platform = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  NativePushRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = NativePushRequestBuilder();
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

class NativePushRequestPlatformEnum extends EnumClass {

  @BuiltValueEnumConst(wireName: r'android')
  static const NativePushRequestPlatformEnum android = _$nativePushRequestPlatformEnum_android;
  @BuiltValueEnumConst(wireName: r'ios')
  static const NativePushRequestPlatformEnum ios = _$nativePushRequestPlatformEnum_ios;

  static Serializer<NativePushRequestPlatformEnum> get serializer => _$nativePushRequestPlatformEnumSerializer;

  const NativePushRequestPlatformEnum._(String name): super(name);

  static BuiltSet<NativePushRequestPlatformEnum> get values => _$nativePushRequestPlatformEnumValues;
  static NativePushRequestPlatformEnum valueOf(String name) => _$nativePushRequestPlatformEnumValueOf(name);
}

