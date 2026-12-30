//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:fenlow_api_client/src/model/billing_invoice.dart';
import 'package:built_collection/built_collection.dart';
import 'package:fenlow_api_client/src/model/storage_usage_warning.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'billing_overview.g.dart';

/// BillingOverview
///
/// Properties:
/// * [subscriptionAvailable] 
/// * [subscriptionStatus] 
/// * [enabled] 
/// * [currency] 
/// * [billingCountry] 
/// * [mode] 
/// * [maxBytes] 
/// * [balanceMinor] 
/// * [monthlyCapMinor] 
/// * [rateMinorPerGb] 
/// * [fixedBytes] 
/// * [fixedPriceMinor] 
/// * [paidUntil] 
/// * [trialUntil] 
/// * [usageWarnings] 
/// * [invoices] 
@BuiltValue()
abstract class BillingOverview implements Built<BillingOverview, BillingOverviewBuilder> {
  @BuiltValueField(wireName: r'subscriptionAvailable')
  bool get subscriptionAvailable;

  @BuiltValueField(wireName: r'subscriptionStatus')
  String get subscriptionStatus;

  @BuiltValueField(wireName: r'enabled')
  bool get enabled;

  @BuiltValueField(wireName: r'currency')
  String get currency;

  @BuiltValueField(wireName: r'billingCountry')
  String get billingCountry;

  @BuiltValueField(wireName: r'mode')
  String get mode;

  @BuiltValueField(wireName: r'maxBytes')
  int get maxBytes;

  @BuiltValueField(wireName: r'balanceMinor')
  int get balanceMinor;

  @BuiltValueField(wireName: r'monthlyCapMinor')
  int get monthlyCapMinor;

  @BuiltValueField(wireName: r'rateMinorPerGb')
  int get rateMinorPerGb;

  @BuiltValueField(wireName: r'fixedBytes')
  int get fixedBytes;

  @BuiltValueField(wireName: r'fixedPriceMinor')
  int get fixedPriceMinor;

  @BuiltValueField(wireName: r'paidUntil')
  DateTime? get paidUntil;

  @BuiltValueField(wireName: r'trialUntil')
  DateTime? get trialUntil;

  @BuiltValueField(wireName: r'usageWarnings')
  BuiltList<StorageUsageWarning> get usageWarnings;

  @BuiltValueField(wireName: r'invoices')
  BuiltList<BillingInvoice> get invoices;

  BillingOverview._();

  factory BillingOverview([void updates(BillingOverviewBuilder b)]) = _$BillingOverview;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(BillingOverviewBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<BillingOverview> get serializer => _$BillingOverviewSerializer();
}

class _$BillingOverviewSerializer implements PrimitiveSerializer<BillingOverview> {
  @override
  final Iterable<Type> types = const [BillingOverview, _$BillingOverview];

  @override
  final String wireName = r'BillingOverview';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    BillingOverview object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'subscriptionAvailable';
    yield serializers.serialize(
      object.subscriptionAvailable,
      specifiedType: const FullType(bool),
    );
    yield r'subscriptionStatus';
    yield serializers.serialize(
      object.subscriptionStatus,
      specifiedType: const FullType(String),
    );
    yield r'enabled';
    yield serializers.serialize(
      object.enabled,
      specifiedType: const FullType(bool),
    );
    yield r'currency';
    yield serializers.serialize(
      object.currency,
      specifiedType: const FullType(String),
    );
    yield r'billingCountry';
    yield serializers.serialize(
      object.billingCountry,
      specifiedType: const FullType(String),
    );
    yield r'mode';
    yield serializers.serialize(
      object.mode,
      specifiedType: const FullType(String),
    );
    yield r'maxBytes';
    yield serializers.serialize(
      object.maxBytes,
      specifiedType: const FullType(int),
    );
    yield r'balanceMinor';
    yield serializers.serialize(
      object.balanceMinor,
      specifiedType: const FullType(int),
    );
    yield r'monthlyCapMinor';
    yield serializers.serialize(
      object.monthlyCapMinor,
      specifiedType: const FullType(int),
    );
    yield r'rateMinorPerGb';
    yield serializers.serialize(
      object.rateMinorPerGb,
      specifiedType: const FullType(int),
    );
    yield r'fixedBytes';
    yield serializers.serialize(
      object.fixedBytes,
      specifiedType: const FullType(int),
    );
    yield r'fixedPriceMinor';
    yield serializers.serialize(
      object.fixedPriceMinor,
      specifiedType: const FullType(int),
    );
    yield r'paidUntil';
    yield object.paidUntil == null ? null : serializers.serialize(
      object.paidUntil,
      specifiedType: const FullType.nullable(DateTime),
    );
    yield r'trialUntil';
    yield object.trialUntil == null ? null : serializers.serialize(
      object.trialUntil,
      specifiedType: const FullType.nullable(DateTime),
    );
    yield r'usageWarnings';
    yield serializers.serialize(
      object.usageWarnings,
      specifiedType: const FullType(BuiltList, [FullType(StorageUsageWarning)]),
    );
    yield r'invoices';
    yield serializers.serialize(
      object.invoices,
      specifiedType: const FullType(BuiltList, [FullType(BillingInvoice)]),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    BillingOverview object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object, specifiedType: specifiedType).toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required BillingOverviewBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'subscriptionAvailable':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(bool),
          ) as bool;
          result.subscriptionAvailable = valueDes;
          break;
        case r'subscriptionStatus':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.subscriptionStatus = valueDes;
          break;
        case r'enabled':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(bool),
          ) as bool;
          result.enabled = valueDes;
          break;
        case r'currency':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.currency = valueDes;
          break;
        case r'billingCountry':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.billingCountry = valueDes;
          break;
        case r'mode':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.mode = valueDes;
          break;
        case r'maxBytes':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.maxBytes = valueDes;
          break;
        case r'balanceMinor':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.balanceMinor = valueDes;
          break;
        case r'monthlyCapMinor':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.monthlyCapMinor = valueDes;
          break;
        case r'rateMinorPerGb':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.rateMinorPerGb = valueDes;
          break;
        case r'fixedBytes':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.fixedBytes = valueDes;
          break;
        case r'fixedPriceMinor':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(int),
          ) as int;
          result.fixedPriceMinor = valueDes;
          break;
        case r'paidUntil':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(DateTime),
          ) as DateTime?;
          if (valueDes == null) continue;
          result.paidUntil = valueDes;
          break;
        case r'trialUntil':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(DateTime),
          ) as DateTime?;
          if (valueDes == null) continue;
          result.trialUntil = valueDes;
          break;
        case r'usageWarnings':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(BuiltList, [FullType(StorageUsageWarning)]),
          ) as BuiltList<StorageUsageWarning>;
          result.usageWarnings.replace(valueDes);
          break;
        case r'invoices':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(BuiltList, [FullType(BillingInvoice)]),
          ) as BuiltList<BillingInvoice>;
          result.invoices.replace(valueDes);
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  BillingOverview deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = BillingOverviewBuilder();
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

