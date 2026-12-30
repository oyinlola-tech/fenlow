//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'platform_overview.g.dart';

/// PlatformOverview
///
/// Properties:
/// * [registeredUsers] 
/// * [workspaces] 
@BuiltValue()
abstract class PlatformOverview implements Built<PlatformOverview, PlatformOverviewBuilder> {
  @BuiltValueField(wireName: r'registeredUsers')
  int get registeredUsers;

  @BuiltValueField(wireName: r'workspaces')
  int get workspaces;

  PlatformOverview._();

  factory PlatformOverview([void updates(PlatformOverviewBuilder b)]) = _$PlatformOverview;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(PlatformOverviewBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<PlatformOverview> get serializer => _$PlatformOverviewSerializer();
}

class _$PlatformOverviewSerializer implements PrimitiveSerializer<PlatformOverview> {
  @override
  final Iterable<Type> types = const [PlatformOverview, _$PlatformOverview];

  @override
  final String wireName = r'PlatformOverview';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    PlatformOverview object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'registeredUsers';
    yield serializers.serialize(
      object.registeredUsers,
      specifiedType: const FullType(int),
    );
    yield r'workspaces';
    yield serializers.serialize(
      object.workspaces,
      specifiedType: const FullType(int),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    PlatformOverview object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required PlatformOverviewBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'registeredUsers':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.registeredUsers = valueDes;
          break;
        case r'workspaces':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.workspaces = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  PlatformOverview deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = PlatformOverviewBuilder();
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

