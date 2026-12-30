//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'library_container.g.dart';

/// LibraryContainer
///
/// Properties:
/// * [id] 
/// * [kind] 
/// * [name] 
/// * [createdAt] 
/// * [updatedAt] 
@BuiltValue()
abstract class LibraryContainer implements Built<LibraryContainer, LibraryContainerBuilder> {
  @BuiltValueField(wireName: r'id')
  String get id;

  @BuiltValueField(wireName: r'kind')
  LibraryContainerKindEnum get kind;
  // enum kindEnum {  folder,  collection,  };

  @BuiltValueField(wireName: r'name')
  String get name;

  @BuiltValueField(wireName: r'createdAt')
  DateTime get createdAt;

  @BuiltValueField(wireName: r'updatedAt')
  DateTime get updatedAt;

  LibraryContainer._();

  factory LibraryContainer([void updates(LibraryContainerBuilder b)]) = _$LibraryContainer;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(LibraryContainerBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<LibraryContainer> get serializer => _$LibraryContainerSerializer();
}

class _$LibraryContainerSerializer implements PrimitiveSerializer<LibraryContainer> {
  @override
  final Iterable<Type> types = const [LibraryContainer, _$LibraryContainer];

  @override
  final String wireName = r'LibraryContainer';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    LibraryContainer object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'id';
    yield serializers.serialize(
      object.id,
      specifiedType: const FullType(String),
    );
    yield r'kind';
    yield serializers.serialize(
      object.kind,
      specifiedType: const FullType(LibraryContainerKindEnum),
    );
    yield r'name';
    yield serializers.serialize(
      object.name,
      specifiedType: const FullType(String),
    );
    yield r'createdAt';
    yield serializers.serialize(
      object.createdAt,
      specifiedType: const FullType(DateTime),
    );
    yield r'updatedAt';
    yield serializers.serialize(
      object.updatedAt,
      specifiedType: const FullType(DateTime),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    LibraryContainer object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required LibraryContainerBuilder result,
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
        case r'kind':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(LibraryContainerKindEnum),
          ) as LibraryContainerKindEnum;
          result.kind = valueDes;
          break;
        case r'name':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.name = valueDes;
          break;
        case r'createdAt':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(DateTime),
          ) as DateTime;
          result.createdAt = valueDes;
          break;
        case r'updatedAt':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(DateTime),
          ) as DateTime;
          result.updatedAt = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  LibraryContainer deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = LibraryContainerBuilder();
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

class LibraryContainerKindEnum extends EnumClass {

  @BuiltValueEnumConst(wireName: r'folder')
  static const LibraryContainerKindEnum folder = _$libraryContainerKindEnum_folder;
  @BuiltValueEnumConst(wireName: r'collection')
  static const LibraryContainerKindEnum collection = _$libraryContainerKindEnum_collection;

  static Serializer<LibraryContainerKindEnum> get serializer => _$libraryContainerKindEnumSerializer;

  const LibraryContainerKindEnum._(String name): super(name);

  static BuiltSet<LibraryContainerKindEnum> get values => _$libraryContainerKindEnumValues;
  static LibraryContainerKindEnum valueOf(String name) => _$libraryContainerKindEnumValueOf(name);
}

