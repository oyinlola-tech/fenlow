//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'share_password.g.dart';

/// SharePassword
///
/// Properties:
/// * [password] 
@BuiltValue()
abstract class SharePassword implements Built<SharePassword, SharePasswordBuilder> {
  @BuiltValueField(wireName: r'password')
  String? get password;

  SharePassword._();

  factory SharePassword([void updates(SharePasswordBuilder b)]) = _$SharePassword;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(SharePasswordBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<SharePassword> get serializer => _$SharePasswordSerializer();
}

class _$SharePasswordSerializer implements PrimitiveSerializer<SharePassword> {
  @override
  final Iterable<Type> types = const [SharePassword, _$SharePassword];

  @override
  final String wireName = r'SharePassword';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    SharePassword object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    if (object.password != null) {
      yield r'password';
      yield serializers.serialize(
        object.password,
        specifiedType: const FullType(String),
      );
    }
  }

  @override
  Object serialize(
    Serializers serializers,
    SharePassword object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required SharePasswordBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'password':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.password = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  SharePassword deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = SharePasswordBuilder();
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

