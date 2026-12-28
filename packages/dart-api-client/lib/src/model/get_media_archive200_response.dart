//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'get_media_archive200_response.g.dart';

/// GetMediaArchive200Response
///
/// Properties:
/// * [status] 
/// * [url] 
@BuiltValue()
abstract class GetMediaArchive200Response implements Built<GetMediaArchive200Response, GetMediaArchive200ResponseBuilder> {
  @BuiltValueField(wireName: r'status')
  GetMediaArchive200ResponseStatusEnum? get status;
  // enum statusEnum {  queued,  ready,  failed,  expired,  };

  @BuiltValueField(wireName: r'url')
  String? get url;

  GetMediaArchive200Response._();

  factory GetMediaArchive200Response([void updates(GetMediaArchive200ResponseBuilder b)]) = _$GetMediaArchive200Response;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(GetMediaArchive200ResponseBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<GetMediaArchive200Response> get serializer => _$GetMediaArchive200ResponseSerializer();
}

class _$GetMediaArchive200ResponseSerializer implements PrimitiveSerializer<GetMediaArchive200Response> {
  @override
  final Iterable<Type> types = const [GetMediaArchive200Response, _$GetMediaArchive200Response];

  @override
  final String wireName = r'GetMediaArchive200Response';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    GetMediaArchive200Response object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    if (object.status != null) {
      yield r'status';
      yield serializers.serialize(
        object.status,
        specifiedType: const FullType(GetMediaArchive200ResponseStatusEnum),
      );
    }
    if (object.url != null) {
      yield r'url';
      yield serializers.serialize(
        object.url,
        specifiedType: const FullType(String),
      );
    }
  }

  @override
  Object serialize(
    Serializers serializers,
    GetMediaArchive200Response object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required GetMediaArchive200ResponseBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'status':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(GetMediaArchive200ResponseStatusEnum),
          ) as GetMediaArchive200ResponseStatusEnum;
          result.status = valueDes;
          break;
        case r'url':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.url = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  GetMediaArchive200Response deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = GetMediaArchive200ResponseBuilder();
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

class GetMediaArchive200ResponseStatusEnum extends EnumClass {

  @BuiltValueEnumConst(wireName: r'queued')
  static const GetMediaArchive200ResponseStatusEnum queued = _$getMediaArchive200ResponseStatusEnum_queued;
  @BuiltValueEnumConst(wireName: r'ready')
  static const GetMediaArchive200ResponseStatusEnum ready = _$getMediaArchive200ResponseStatusEnum_ready;
  @BuiltValueEnumConst(wireName: r'failed')
  static const GetMediaArchive200ResponseStatusEnum failed = _$getMediaArchive200ResponseStatusEnum_failed;
  @BuiltValueEnumConst(wireName: r'expired')
  static const GetMediaArchive200ResponseStatusEnum expired = _$getMediaArchive200ResponseStatusEnum_expired;

  static Serializer<GetMediaArchive200ResponseStatusEnum> get serializer => _$getMediaArchive200ResponseStatusEnumSerializer;

  const GetMediaArchive200ResponseStatusEnum._(String name): super(name);

  static BuiltSet<GetMediaArchive200ResponseStatusEnum> get values => _$getMediaArchive200ResponseStatusEnumValues;
  static GetMediaArchive200ResponseStatusEnum valueOf(String name) => _$getMediaArchive200ResponseStatusEnumValueOf(name);
}

