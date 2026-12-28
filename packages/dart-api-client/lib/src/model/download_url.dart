//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'download_url.g.dart';

/// DownloadURL
///
/// Properties:
/// * [url] 
@BuiltValue()
abstract class DownloadURL implements Built<DownloadURL, DownloadURLBuilder> {
  @BuiltValueField(wireName: r'url')
  String get url;

  DownloadURL._();

  factory DownloadURL([void updates(DownloadURLBuilder b)]) = _$DownloadURL;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(DownloadURLBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<DownloadURL> get serializer => _$DownloadURLSerializer();
}

class _$DownloadURLSerializer implements PrimitiveSerializer<DownloadURL> {
  @override
  final Iterable<Type> types = const [DownloadURL, _$DownloadURL];

  @override
  final String wireName = r'DownloadURL';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    DownloadURL object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'url';
    yield serializers.serialize(
      object.url,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    DownloadURL object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required DownloadURLBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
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
  DownloadURL deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = DownloadURLBuilder();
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

