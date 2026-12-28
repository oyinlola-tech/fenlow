//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:fenlow_api_client/src/model/upload_part.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'upload_plan.g.dart';

/// UploadPlan
///
/// Properties:
/// * [id] 
/// * [partBytes] 
/// * [parts] 
@BuiltValue()
abstract class UploadPlan implements Built<UploadPlan, UploadPlanBuilder> {
  @BuiltValueField(wireName: r'id')
  String get id;

  @BuiltValueField(wireName: r'partBytes')
  int get partBytes;

  @BuiltValueField(wireName: r'parts')
  BuiltList<UploadPart> get parts;

  UploadPlan._();

  factory UploadPlan([void updates(UploadPlanBuilder b)]) = _$UploadPlan;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(UploadPlanBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<UploadPlan> get serializer => _$UploadPlanSerializer();
}

class _$UploadPlanSerializer implements PrimitiveSerializer<UploadPlan> {
  @override
  final Iterable<Type> types = const [UploadPlan, _$UploadPlan];

  @override
  final String wireName = r'UploadPlan';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    UploadPlan object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'id';
    yield serializers.serialize(
      object.id,
      specifiedType: const FullType(String),
    );
    yield r'partBytes';
    yield serializers.serialize(
      object.partBytes,
      specifiedType: const FullType(int),
    );
    yield r'parts';
    yield serializers.serialize(
      object.parts,
      specifiedType: const FullType(BuiltList, [FullType(UploadPart)]),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    UploadPlan object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required UploadPlanBuilder result,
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
        case r'partBytes':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.partBytes = valueDes;
          break;
        case r'parts':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(BuiltList, [FullType(UploadPart)]),
          ) as BuiltList<UploadPart>;
          result.parts.replace(valueDes);
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  UploadPlan deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = UploadPlanBuilder();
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

