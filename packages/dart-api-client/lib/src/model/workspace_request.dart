//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'workspace_request.g.dart';

/// WorkspaceRequest
///
/// Properties:
/// * [name] 
@BuiltValue()
abstract class WorkspaceRequest implements Built<WorkspaceRequest, WorkspaceRequestBuilder> {
  @BuiltValueField(wireName: r'name')
  String get name;

  WorkspaceRequest._();

  factory WorkspaceRequest([void updates(WorkspaceRequestBuilder b)]) = _$WorkspaceRequest;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(WorkspaceRequestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<WorkspaceRequest> get serializer => _$WorkspaceRequestSerializer();
}

class _$WorkspaceRequestSerializer implements PrimitiveSerializer<WorkspaceRequest> {
  @override
  final Iterable<Type> types = const [WorkspaceRequest, _$WorkspaceRequest];

  @override
  final String wireName = r'WorkspaceRequest';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    WorkspaceRequest object, {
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
    WorkspaceRequest object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required WorkspaceRequestBuilder result,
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
  WorkspaceRequest deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = WorkspaceRequestBuilder();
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

