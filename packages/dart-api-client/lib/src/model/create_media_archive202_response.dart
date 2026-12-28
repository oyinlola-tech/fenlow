//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'create_media_archive202_response.g.dart';

/// CreateMediaArchive202Response
///
/// Properties:
/// * [id] 
@BuiltValue()
abstract class CreateMediaArchive202Response implements Built<CreateMediaArchive202Response, CreateMediaArchive202ResponseBuilder> {
  @BuiltValueField(wireName: r'id')
  String? get id;

  CreateMediaArchive202Response._();

  factory CreateMediaArchive202Response([void updates(CreateMediaArchive202ResponseBuilder b)]) = _$CreateMediaArchive202Response;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(CreateMediaArchive202ResponseBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<CreateMediaArchive202Response> get serializer => _$CreateMediaArchive202ResponseSerializer();
}

class _$CreateMediaArchive202ResponseSerializer implements PrimitiveSerializer<CreateMediaArchive202Response> {
  @override
  final Iterable<Type> types = const [CreateMediaArchive202Response, _$CreateMediaArchive202Response];

  @override
  final String wireName = r'CreateMediaArchive202Response';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    CreateMediaArchive202Response object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    if (object.id != null) {
      yield r'id';
      yield serializers.serialize(
        object.id,
        specifiedType: const FullType(String),
      );
    }
  }

  @override
  Object serialize(
    Serializers serializers,
    CreateMediaArchive202Response object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required CreateMediaArchive202ResponseBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'id':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.id = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  CreateMediaArchive202Response deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = CreateMediaArchive202ResponseBuilder();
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

