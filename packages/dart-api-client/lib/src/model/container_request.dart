//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'container_request.g.dart';

/// ContainerRequest
///
/// Properties:
/// * [name] 
@BuiltValue()
abstract class ContainerRequest implements Built<ContainerRequest, ContainerRequestBuilder> {
  @BuiltValueField(wireName: r'name')
  String get name;

  ContainerRequest._();

  factory ContainerRequest([void updates(ContainerRequestBuilder b)]) = _$ContainerRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(ContainerRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<ContainerRequest> get serializer => _$ContainerRequestSerializer();
}

class _$ContainerRequestSerializer implements PrimitiveSerializer<ContainerRequest> {
  @override
  final Iterable<Type> types = const [ContainerRequest, _$ContainerRequest];

  @override
  final String wireName = r'ContainerRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    ContainerRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'name';
    yield serializers.serialize(
      object.name,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    ContainerRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required ContainerRequestBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'name':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.name = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  ContainerRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = ContainerRequestBuilder();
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

