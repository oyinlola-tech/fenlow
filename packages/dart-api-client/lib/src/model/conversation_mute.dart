//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'conversation_mute.g.dart';

/// ConversationMute
///
/// Properties:
/// * [muted] 
@BuiltValue()
abstract class ConversationMute implements Built<ConversationMute, ConversationMuteBuilder> {
  @BuiltValueField(wireName: r'muted')
  bool get muted;

  ConversationMute._();

  factory ConversationMute([void updates(ConversationMuteBuilder b)]) = _$ConversationMute;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(ConversationMuteBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<ConversationMute> get serializer => _$ConversationMuteSerializer();
}

class _$ConversationMuteSerializer implements PrimitiveSerializer<ConversationMute> {
  @override
  final Iterable<Type> types = const [ConversationMute, _$ConversationMute];

  @override
  final String wireName = r'ConversationMute';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    ConversationMute object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'muted';
    yield serializers.serialize(
      object.muted,
      specifiedType: const FullType(bool),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    ConversationMute object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required ConversationMuteBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'muted':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(bool),
          ) as bool;
          result.muted = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  ConversationMute deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = ConversationMuteBuilder();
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

