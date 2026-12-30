//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:fenlow_api_client/src/model/staff_principal.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'staff_login_response.g.dart';

/// StaffLoginResponse
///
/// Properties:
/// * [token] 
/// * [principal] 
@BuiltValue()
abstract class StaffLoginResponse implements Built<StaffLoginResponse, StaffLoginResponseBuilder> {
  @BuiltValueField(wireName: r'token')
  String get token;

  @BuiltValueField(wireName: r'principal')
  StaffPrincipal get principal;

  StaffLoginResponse._();

  factory StaffLoginResponse([void updates(StaffLoginResponseBuilder b)]) = _$StaffLoginResponse;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(StaffLoginResponseBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<StaffLoginResponse> get serializer => _$StaffLoginResponseSerializer();
}

class _$StaffLoginResponseSerializer implements PrimitiveSerializer<StaffLoginResponse> {
  @override
  final Iterable<Type> types = const [StaffLoginResponse, _$StaffLoginResponse];

  @override
  final String wireName = r'StaffLoginResponse';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    StaffLoginResponse object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'token';
    yield serializers.serialize(
      object.token,
      specifiedType: const FullType(String),
    );
    yield r'principal';
    yield serializers.serialize(
      object.principal,
      specifiedType: const FullType(StaffPrincipal),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    StaffLoginResponse object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required StaffLoginResponseBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'token':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.token = valueDes;
          break;
        case r'principal':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(StaffPrincipal),
          ) as StaffPrincipal;
          result.principal.replace(valueDes);
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  StaffLoginResponse deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = StaffLoginResponseBuilder();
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

