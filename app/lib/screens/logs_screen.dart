import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../backend/backend.dart';
import '../util.dart';

/// Shows the newest core log lines, for diagnostics.
class LogsScreen extends StatefulWidget {
  const LogsScreen({super.key, required this.backend});
  final Backend backend;

  @override
  State<LogsScreen> createState() => _LogsScreenState();
}

class _LogsScreenState extends State<LogsScreen> {
  List<String> _lines = [];
  Timer? _timer;
  final _scroll = ScrollController();

  @override
  void initState() {
    super.initState();
    _load();
    _timer = Timer.periodic(const Duration(seconds: 3), (_) => _load());
  }

  @override
  void dispose() {
    _timer?.cancel();
    _scroll.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final r = await widget.backend.call('GET', '/api/logs');
      final lines = ((r['lines'] as List?) ?? []).map((e) => e.toString()).toList();
      if (!mounted) return;
      final atEnd = !_scroll.hasClients ||
          _scroll.position.pixels >= _scroll.position.maxScrollExtent - 40;
      setState(() => _lines = lines);
      if (atEnd) {
        WidgetsBinding.instance.addPostFrameCallback((_) {
          if (_scroll.hasClients) _scroll.jumpTo(_scroll.position.maxScrollExtent);
        });
      }
    } catch (_) {}
  }

  @override
  Widget build(BuildContext context) {
    return Column(children: [
      Padding(
        padding: const EdgeInsets.fromLTRB(16, 8, 16, 0),
        child: Row(children: [
          Expanded(
              child: Text('${_lines.length} lines',
                  style: Theme.of(context).textTheme.bodySmall)),
          IconButton(
            tooltip: 'Copy all',
            icon: const Icon(Icons.copy),
            onPressed: () async {
              await Clipboard.setData(ClipboardData(text: _lines.join('\n')));
              if (context.mounted) showMessage(context, 'Logs copied');
            },
          ),
          IconButton(
            tooltip: 'Clear',
            icon: const Icon(Icons.delete_outline),
            onPressed: () async {
              try {
                await widget.backend.call('POST', '/api/logs/clear');
              } catch (_) {}
              await _load();
            },
          ),
        ]),
      ),
      Expanded(
        child: SelectionArea(
          child: ListView.builder(
            controller: _scroll,
            padding: const EdgeInsets.all(16),
            itemCount: _lines.length,
            itemBuilder: (_, i) => Text(_lines[i],
                style: const TextStyle(fontFamily: 'monospace', fontSize: 12)),
          ),
        ),
      ),
    ]);
  }
}
