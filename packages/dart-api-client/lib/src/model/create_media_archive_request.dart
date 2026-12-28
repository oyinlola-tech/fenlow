//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'create_media_archive_request.g.dart';

/// CreateMediaArchiveRequest
///
/// Properties:
/// * [fileIds] 
@BuiltValue()
abstract class CreateMediaArchiveRequest implements Built<CreateMediaArchiveRequest, CreateMediaArchiveRequestBuilder> {
  @BuiltValueField(wireName: r'fileIds')
  BuiltList<String> get fileIds;

  CreateMediaArchiveRequest._();

  factory CreateMediaArchiveRequest([void updates(CreateMediaArchiveRequestBuilder b)]) = _$CreateMediaArchiveRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(CreateMediaArchiveRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<CreateMediaArchiveRequest> get serializer => _$CreateMediaArchiveRequestSerializer();
}

class _$CreateMediaArchiveRequestSerializer implements PrimitiveSerializer<CreateMediaArchiveRequest> {
  @override
  final Iterable<Type> types = const [CreateMediaArchiveRequest, _$CreateMediaArchiveRequest];

  @override
  final String wireName = r'CreateMediaArchiveRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    CreateMediaArchiveRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'fileIds';
    yield serializers.serialize(
      object.fileIds,
      specifiedType: const FullType(BuiltList, [FullType(String)]),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    CreateMediaArchiveRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required CreateMediaArchiveRequestBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'fileIds':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(BuiltList, [FullType(String)]),
          ) as BuiltList<String>;
          result.fileIds.replace(valueDes);
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  CreateMediaArchiveRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = CreateMediaArchiveRequestBuilder();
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

