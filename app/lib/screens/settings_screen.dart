import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../backend/backend.dart';
import '../util.dart';

/// Device name, network key, relays and STUN/TURN servers.
class SettingsScreen extends StatefulWidget {
  const SettingsScreen(
      {super.key,
      required this.backend,
      required this.config,
      required this.onSave,
      this.network});
  final Backend backend;
  final String? network; // fingerprint of the saved network key
  final Map<String, dynamic> config;
  final Future<void> Function(Map<String, dynamic>) onSave;

  @override
  State<SettingsScreen> createState() => _SettingsScreenState();
}

/// One ICE server per line: "url[,url...] [username credential]".
String iceToText(List servers) => servers.map((s) {
      final urls = (s['urls'] as List).join(',');
      final u = s['username']?.toString() ?? '';
      final c = s['credential']?.toString() ?? '';
      return u.isEmpty ? urls : '$urls $u $c';
    }).join('\n');

List<Map<String, dynamic>> textToIce(String text) {
  final out = <Map<String, dynamic>>[];
  for (final line in text.split('\n')) {
    final parts = line.trim().split(RegExp(r'\s+'));
    if (parts.isEmpty || parts[0].isEmpty) continue;
    final m = <String, dynamic>{'urls': parts[0].split(',')};
    if (parts.length >= 3) {
      m['username'] = parts[1];
      m['credential'] = parts[2];
    }
    out.add(m);
  }
  return out;
}

class _SettingsScreenState extends State<SettingsScreen> {
  late TextEditingController _name, _key, _relays, _ice;
  bool _showKey = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  void _load() {
    final c = widget.config;
    _name = TextEditingController(text: c['name']?.toString());
    _key = TextEditingController(text: c['networkKey']?.toString());
    _relays = TextEditingController(text: ((c['relays'] as List?) ?? []).join('\n'));
    _ice = TextEditingController(text: iceToText((c['iceServers'] as List?) ?? []));
  }

  Future<void> _save() async {
    final c = Map<String, dynamic>.from(widget.config);
    c['name'] = _name.text.trim();
    c['networkKey'] = _key.text.trim();
    c['relays'] = _relays.text
        .split('\n')
        .map((e) => e.trim())
        .where((e) => e.isNotEmpty)
        .toList();
    c['iceServers'] = textToIce(_ice.text);
    await widget.onSave(c);
  }

  Future<void> _restoreDefaults() async {
    try {
      final d = await widget.backend.defaults();
      setState(() {
        _relays.text = (d['relays'] as List).join('\n');
        _ice.text = iceToText(d['iceServers'] as List);
      });
    } catch (e) {
      if (mounted) showMessage(context, '$e', error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    const gap = SizedBox(height: 16);
    return ListView(padding: const EdgeInsets.all(16), children: [
      TextField(
        controller: _name,
        decoration:
            const InputDecoration(labelText: 'Device name', border: OutlineInputBorder()),
      ),
      gap,
      TextField(
        controller: _key,
        obscureText: !_showKey,
        // Keys are case-sensitive: stop the keyboard from changing them.
        autocorrect: false,
        enableSuggestions: false,
        keyboardType: TextInputType.visiblePassword,
        textCapitalization: TextCapitalization.none,
        decoration: InputDecoration(
          labelText: 'Network key',
          helperText: 'All devices with this key join the same network. Keep it secret.\n'
              'Network code: ${widget.network ?? '-'}. It must be the same on all devices.',
          border: const OutlineInputBorder(),
          suffixIcon: Row(mainAxisSize: MainAxisSize.min, children: [
            IconButton(
              tooltip: _showKey ? 'Hide' : 'Show',
              icon: Icon(_showKey ? Icons.visibility_off : Icons.visibility),
              onPressed: () => setState(() => _showKey = !_showKey),
            ),
            IconButton(
              tooltip: 'Copy',
              icon: const Icon(Icons.copy),
              onPressed: () {
                Clipboard.setData(ClipboardData(text: _key.text));
                showMessage(context, 'Network key copied');
              },
            ),
          ]),
        ),
      ),
      gap,
      TextField(
        controller: _relays,
        maxLines: 6,
        minLines: 3,
        decoration: const InputDecoration(
          labelText: 'Nostr relays (one per line)',
          helperText: 'Free public relays. Peers use them to find each other.',
          border: OutlineInputBorder(),
        ),
      ),
      gap,
      TextField(
        controller: _ice,
        maxLines: 8,
        minLines: 3,
        style: const TextStyle(fontFamily: 'monospace', fontSize: 13),
        decoration: const InputDecoration(
          labelText: 'STUN / TURN servers (one per line)',
          helperText: 'Format: url[,url] [username password]. Example:\n'
              'turn:turn.example.com:3478 myuser mypass',
          helperMaxLines: 3,
          border: OutlineInputBorder(),
        ),
      ),
      gap,
      Wrap(spacing: 12, runSpacing: 8, children: [
        FilledButton.icon(onPressed: _save, icon: const Icon(Icons.save), label: const Text('Save')),
        OutlinedButton.icon(
            onPressed: _restoreDefaults,
            icon: const Icon(Icons.restore),
            label: const Text('Default relays and servers')),
      ]),
      gap,
      Text('Device key: ${widget.config['privateKey'] == null ? '-' : 'set'}',
          style: Theme.of(context).textTheme.bodySmall),
    ]);
  }
}
