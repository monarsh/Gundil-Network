import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../util.dart';

/// List of peers with address, path and traffic.
class PeersScreen extends StatelessWidget {
  const PeersScreen({super.key, required this.status});
  final Map<String, dynamic> status;

  @override
  Widget build(BuildContext context) {
    final eng = status['engine'] as Map<String, dynamic>?;
    if (eng == null) {
      return const Center(child: Text('Turn on the switch to connect.'));
    }
    final peers = (eng['peers'] as List).cast<Map<String, dynamic>>();
    if (peers.isEmpty) {
      return const Center(
        child: Padding(
          padding: EdgeInsets.all(24),
          child: Text(
            'Looking for peers…\nOther devices appear here when they use the same network key.',
            textAlign: TextAlign.center,
          ),
        ),
      );
    }
    final cs = Theme.of(context).colorScheme;
    return ListView.separated(
      padding: const EdgeInsets.all(12),
      itemCount: peers.length,
      separatorBuilder: (_, __) => const SizedBox(height: 8),
      itemBuilder: (context, i) {
        final p = peers[i];
        final (label, color) = pathLabel(p['path'] as String, cs);
        final subnets = (p['subnets'] as List).cast<String>();
        final rtt = (p['rttMs'] as num?) ?? 0;
        return Card(
          child: ListTile(
            leading: Icon(_osIcon(p['os']?.toString() ?? ''), size: 32),
            title: Text(p['name']?.toString() ?? '?'),
            subtitle: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text(p['ip'].toString(), style: const TextStyle(fontFamily: 'monospace')),
              if (subnets.isNotEmpty) Text('Subnets: ${subnets.join(', ')}'),
              Text('↓ ${formatBytes(p['rxBytes'] as num)}  ↑ ${formatBytes(p['txBytes'] as num)}'
                  '${rtt > 0 ? '  ·  ${rtt.toStringAsFixed(rtt < 10 ? 1 : 0)} ms' : ''}'),
            ]),
            isThreeLine: true,
            trailing: Chip(
              label: Text(p['state'] == 'connected' ? label : p['state'].toString()),
              side: BorderSide(color: color),
            ),
            onTap: () {
              Clipboard.setData(ClipboardData(text: p['ip'].toString()));
              showMessage(context, 'Copied ${p['ip']}');
            },
          ),
        );
      },
    );
  }

  IconData _osIcon(String os) {
    if (os.startsWith('android')) return Icons.phone_android;
    if (os.startsWith('windows')) return Icons.desktop_windows;
    return Icons.computer;
  }
}
