//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'upload_request_settings.g.dart';

/// UploadRequestSettings
///
/// Properties:
/// * [expiresAt] 
/// * [maxFiles] 
/// * [maxBytes] 
@BuiltValue()
abstract class UploadRequestSettings implements Built<UploadRequestSettings, UploadRequestSettingsBuilder> {
  @BuiltValueField(wireName: r'expiresAt')
  DateTime get expiresAt;

  @BuiltValueField(wireName: r'maxFiles')
  int get maxFiles;

  @BuiltValueField(wireName: r'maxBytes')
  int get maxBytes;

  UploadRequestSettings._();

  factory UploadRequestSettings([void updates(UploadRequestSettingsBuilder b)]) = _$UploadRequestSettings;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(UploadRequestSettingsBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<UploadRequestSettings> get serializer => _$UploadRequestSettingsSerializer();
}

class _$UploadRequestSettingsSerializer implements PrimitiveSerializer<UploadRequestSettings> {
  @override
  final Iterable<Type> types = const [UploadRequestSettings, _$UploadRequestSettings];

  @override
  final String wireName = r'UploadRequestSettings';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    UploadRequestSettings object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'expiresAt';
    yield serializers.serialize(
      object.expiresAt,
      specifiedType: const FullType(DateTime),
    );
    yield r'maxFiles';
    yield serializers.serialize(
      object.maxFiles,
      specifiedType: const FullType(int),
    );
    yield r'maxBytes';
    yield serializers.serialize(
      object.maxBytes,
      specifiedType: const FullType(int),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    UploadRequestSettings object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required UploadRequestSettingsBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'expiresAt':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(DateTime),
          ) as DateTime;
          result.expiresAt = valueDes;
          break;
        case r'maxFiles':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.maxFiles = valueDes;
          break;
        case r'maxBytes':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.maxBytes = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  UploadRequestSettings deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = UploadRequestSettingsBuilder();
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

