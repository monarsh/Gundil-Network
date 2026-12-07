import 'package:flutter/material.dart';

import '../util.dart';

/// Share local subnets (Linux) and use subnets of other peers.
class SubnetsScreen extends StatefulWidget {
  const SubnetsScreen({
    super.key,
    required this.config,
    required this.status,
    required this.canRouteLan,
    required this.onSave,
  });
  final Map<String, dynamic> config;
  final Map<String, dynamic> status;
  final bool canRouteLan;
  final Future<void> Function(Map<String, dynamic>) onSave;

  @override
  State<SubnetsScreen> createState() => _SubnetsScreenState();
}

class _SubnetsScreenState extends State<SubnetsScreen> {
  final _input = TextEditingController();

  List<String> get _subnets =>
      ((widget.config['subnets'] as List?) ?? []).cast<String>();

  Future<void> _set(List<String> subnets) {
    final c = Map<String, dynamic>.from(widget.config);
    c['subnets'] = subnets;
    return widget.onSave(c);
  }

  Future<void> _add() async {
    final v = _input.text.trim();
    if (!cidrPattern.hasMatch(v)) {
      showMessage(context, 'Use CIDR format, for example 192.168.1.0/24', error: true);
      return;
    }
    if (_subnets.contains(v)) return;
    await _set([..._subnets, v]);
    _input.clear();
  }

  @override
  Widget build(BuildContext context) {
    final t = Theme.of(context).textTheme;
    final eng = widget.status['engine'] as Map<String, dynamic>?;
    final peers = ((eng?['peers'] as List?) ?? []).cast<Map<String, dynamic>>();
    final offered = [
      for (final p in peers)
        for (final s in (p['subnets'] as List).cast<String>()) (s, p['name'].toString()),
    ];
    final routes = ((eng?['routes'] as List?) ?? []).cast<String>();
    return ListView(padding: const EdgeInsets.all(16), children: [
      Text('Share my local subnets', style: t.titleMedium),
      const SizedBox(height: 4),
      if (!widget.canRouteLan)
        const Text('Only Linux devices can share local subnets. '
            'This device can still use subnets that Linux peers share.')
      else ...[
        const Text('Other peers can reach these networks through this device.'),
        const SizedBox(height: 12),
        Row(children: [
          Expanded(
            child: TextField(
              controller: _input,
              decoration: const InputDecoration(
                  hintText: '192.168.1.0/24', border: OutlineInputBorder(), isDense: true),
              onSubmitted: (_) => _add(),
            ),
          ),
          const SizedBox(width: 8),
          FilledButton.icon(onPressed: _add, icon: const Icon(Icons.add), label: const Text('Add')),
        ]),
        const SizedBox(height: 8),
        for (final s in _subnets)
          ListTile(
            leading: const Icon(Icons.lan),
            title: Text(s),
            trailing: IconButton(
              icon: const Icon(Icons.delete_outline),
              tooltip: 'Remove',
              onPressed: () => _set(_subnets.where((x) => x != s).toList()),
            ),
          ),
        if (_subnets.isEmpty)
          const Padding(padding: EdgeInsets.all(8), child: Text('No shared subnets.')),
      ],
      const Divider(height: 32),
      SwitchListTile(
        contentPadding: EdgeInsets.zero,
        title: Text('Use subnets from other peers', style: t.titleMedium),
        subtitle: const Text('Adds routes on this device to the subnets that peers share.'),
        value: widget.config['acceptRoutes'] == true,
        onChanged: (v) {
          final c = Map<String, dynamic>.from(widget.config);
          c['acceptRoutes'] = v;
          widget.onSave(c);
        },
      ),
      const SizedBox(height: 8),
      Text('Subnets offered by peers', style: t.titleSmall),
      if (offered.isEmpty)
        const Padding(padding: EdgeInsets.all(8), child: Text('None.')),
      for (final (s, name) in offered)
        ListTile(
          dense: true,
          leading: Icon(routes.contains(s) ? Icons.check_circle : Icons.circle_outlined,
              color: routes.contains(s) ? Colors.green : null),
          title: Text(s),
          subtitle: Text('via $name${routes.contains(s) ? ' · route active' : ''}'),
        ),
    ]);
  }
}
