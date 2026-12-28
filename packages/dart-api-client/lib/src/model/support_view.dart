//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'support_view.g.dart';

/// SupportView
///
/// Properties:
/// * [id] 
/// * [workspaceId] 
/// * [workspaceName] 
/// * [members] 
/// * [trialEndsAt] 
/// * [expiresAt] 
@BuiltValue()
abstract class SupportView implements Built<SupportView, SupportViewBuilder> {
  @BuiltValueField(wireName: r'id')
  String get id;

  @BuiltValueField(wireName: r'workspaceId')
  String get workspaceId;

  @BuiltValueField(wireName: r'workspaceName')
  String get workspaceName;

  @BuiltValueField(wireName: r'members')
  int get members;

  @BuiltValueField(wireName: r'trialEndsAt')
  DateTime get trialEndsAt;

  @BuiltValueField(wireName: r'expiresAt')
  DateTime get expiresAt;

  SupportView._();

  factory SupportView([void updates(SupportViewBuilder b)]) = _$SupportView;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(SupportViewBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<SupportView> get serializer => _$SupportViewSerializer();
}

class _$SupportViewSerializer implements PrimitiveSerializer<SupportView> {
  @override
  final Iterable<Type> types = const [SupportView, _$SupportView];

  @override
  final String wireName = r'SupportView';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    SupportView object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'id';
    yield serializers.serialize(
      object.id,
      specifiedType: const FullType(String),
    );
    yield r'workspaceId';
    yield serializers.serialize(
      object.workspaceId,
      specifiedType: const FullType(String),
    );
    yield r'workspaceName';
    yield serializers.serialize(
      object.workspaceName,
      specifiedType: const FullType(String),
    );
    yield r'members';
    yield serializers.serialize(
      object.members,
      specifiedType: const FullType(int),
    );
    yield r'trialEndsAt';
    yield serializers.serialize(
      object.trialEndsAt,
      specifiedType: const FullType(DateTime),
    );
    yield r'expiresAt';
    yield serializers.serialize(
      object.expiresAt,
      specifiedType: const FullType(DateTime),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    SupportView object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required SupportViewBuilder result,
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
        case r'workspaceId':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.workspaceId = valueDes;
          break;
        case r'workspaceName':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.workspaceName = valueDes;
          break;
        case r'members':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.members = valueDes;
          break;
        case r'trialEndsAt':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(DateTime),
          ) as DateTime;
          result.trialEndsAt = valueDes;
          break;
        case r'expiresAt':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(DateTime),
          ) as DateTime;
          result.expiresAt = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  SupportView deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = SupportViewBuilder();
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

