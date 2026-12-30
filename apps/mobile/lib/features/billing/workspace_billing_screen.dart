import 'package:fenlow_api_client/fenlow_api_client.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/fenlow_session.dart';
import 'native_upload_limits.dart';

typedef BillingSnapshot = ({BillingOverview billing, StorageUsage usage});

class WorkspaceBillingScreen extends ConsumerStatefulWidget {
  const WorkspaceBillingScreen({super.key, required this.workspaceId});

  final String workspaceId;

  @override
  ConsumerState<WorkspaceBillingScreen> createState() =>
      _WorkspaceBillingScreenState();
}

class _WorkspaceBillingScreenState
    extends ConsumerState<WorkspaceBillingScreen> {
  late Future<BillingSnapshot> snapshot = load();

  Future<BillingSnapshot> load() async {
    final api = ref.read(sessionProvider).client.getDefaultApi();
    final billing = await api.getBilling(id: widget.workspaceId);
    final usage = await api.getStorageUsage(id: widget.workspaceId);
    return (billing: billing.data!, usage: usage.data!);
  }

  void refresh() => setState(() => snapshot = load());

  String money(int minor, String currency) =>
      '$currency ${minor ~/ 100}.${(minor % 100).toString().padLeft(2, '0')}';

  String storage(int bytes) => '${(bytes / 1000000000).toStringAsFixed(2)} GB';

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(
      title: const Text('Workspace billing'),
      actions: [
        IconButton(
          onPressed: refresh,
          icon: const Icon(Icons.refresh),
          tooltip: 'Refresh',
        ),
      ],
    ),
    body: FutureBuilder<BillingSnapshot>(
      future: snapshot,
      builder: (context, state) {
        if (state.connectionState != ConnectionState.done) {
          return const Center(child: CircularProgressIndicator());
        }
        if (state.hasError || !state.hasData) {
          return Center(
            child: TextButton(
              onPressed: refresh,
              child: const Text('Could not load billing. Retry'),
            ),
          );
        }
        final billing = state.data!.billing;
        final usage = state.data!.usage;
        final fraction = usage.limitBytes > 0
            ? (usage.usedBytes / usage.limitBytes).clamp(0.0, 1.0).toDouble()
            : 0.0;
        final warnings = billing.usageWarnings;
        return ListView(
          padding: const EdgeInsets.all(16),
          children: [
            Text(
              'Storage usage',
              style: Theme.of(context).textTheme.titleLarge,
            ),
            const SizedBox(height: 12),
            LinearProgressIndicator(value: fraction),
            Text('${storage(usage.usedBytes)} of ${storage(usage.limitBytes)}'),
            if (usage.reservedBytes > 0)
              Text('${storage(usage.reservedBytes)} reserved'),
            if (warnings.isNotEmpty)
              Text(
                'Storage reached ${warnings.first.thresholdPercent}% during the billing month.',
              ),
            const SizedBox(height: 24),
            Text(
              'Billing overview',
              style: Theme.of(context).textTheme.titleLarge,
            ),
            ListTile(title: const Text('Plan'), subtitle: Text(billing.mode)),
            if (billing.rateMinorPerGb > 0)
              ListTile(
                title: const Text('Starter rate per GB'),
                subtitle: Text(money(billing.rateMinorPerGb, billing.currency)),
              ),
            ListTile(
              title: const Text('Balance'),
              subtitle: Text(money(billing.balanceMinor, billing.currency)),
            ),
            ListTile(
              title: const Text('Monthly cap'),
              subtitle: Text(money(billing.monthlyCapMinor, billing.currency)),
            ),
            ListTile(
              title: const Text('Monthly upload limits'),
              trailing: const Icon(Icons.chevron_right),
              onTap: () => showDialog<void>(
                context: context,
                builder: (_) =>
                    NativeUploadLimits(workspaceId: widget.workspaceId),
              ),
            ),
            Text('Invoices', style: Theme.of(context).textTheme.titleLarge),
            if (billing.invoices.isEmpty) const Text('No invoices yet.'),
            for (final invoice in billing.invoices)
              ListTile(
                title: Text(money(invoice.amountMinor, invoice.currency)),
                subtitle: Text(
                  invoice.periodStart.toLocal().toString().split(' ').first,
                ),
              ),
          ],
        );
      },
    ),
  );
}
