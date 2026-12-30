//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'get_upload_limits200_response.g.dart';

/// GetUploadLimits200Response
///
/// Properties:
/// * [monthlyMaxFiles] 
/// * [monthlyMaxBytes] 
@BuiltValue()
abstract class GetUploadLimits200Response implements Built<GetUploadLimits200Response, GetUploadLimits200ResponseBuilder> {
  @BuiltValueField(wireName: r'monthlyMaxFiles')
  int? get monthlyMaxFiles;

  @BuiltValueField(wireName: r'monthlyMaxBytes')
  int? get monthlyMaxBytes;

  GetUploadLimits200Response._();

  factory GetUploadLimits200Response([void updates(GetUploadLimits200ResponseBuilder b)]) = _$GetUploadLimits200Response;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(GetUploadLimits200ResponseBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<GetUploadLimits200Response> get serializer => _$GetUploadLimits200ResponseSerializer();
}

class _$GetUploadLimits200ResponseSerializer implements PrimitiveSerializer<GetUploadLimits200Response> {
  @override
  final Iterable<Type> types = const [GetUploadLimits200Response, _$GetUploadLimits200Response];

  @override
  final String wireName = r'GetUploadLimits200Response';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    GetUploadLimits200Response object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'monthlyMaxFiles';
    yield object.monthlyMaxFiles == null ? null : serializers.serialize(
      object.monthlyMaxFiles,
      specifiedType: const FullType.nullable(int),
    );
    yield r'monthlyMaxBytes';
    yield object.monthlyMaxBytes == null ? null : serializers.serialize(
      object.monthlyMaxBytes,
      specifiedType: const FullType.nullable(int),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    GetUploadLimits200Response object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required GetUploadLimits200ResponseBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'monthlyMaxFiles':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(int),
          ) as int?;
          if (valueDes == null) continue;
          result.monthlyMaxFiles = valueDes;
          break;
        case r'monthlyMaxBytes':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(int),
          ) as int?;
          if (valueDes == null) continue;
          result.monthlyMaxBytes = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  GetUploadLimits200Response deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = GetUploadLimits200ResponseBuilder();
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

