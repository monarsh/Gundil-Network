import 'dart:async';

import 'package:flutter/material.dart';

import '../backend/backend.dart';
import '../backend/service_control.dart';
import '../util.dart';
import 'logs_screen.dart';
import 'peers_screen.dart';
import 'settings_screen.dart';
import 'setup_screen.dart';
import 'subnets_screen.dart';

/// Root screen: polls the core and shows the sections.
class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key, required this.backend});
  final Backend backend;

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  Map<String, dynamic>? _status;
  Map<String, dynamic>? _config;
  bool? _reachable;
  bool _busy = false;
  int _tab = 0;
  Timer? _timer;

  Backend get b => widget.backend;

  @override
  void initState() {
    super.initState();
    _refresh(withConfig: true);
    _timer = Timer.periodic(const Duration(seconds: 2), (_) => _refresh());
  }

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }

  Future<void> _refresh({bool withConfig = false}) async {
    final ok = await b.reachable();
    if (!ok) {
      if (mounted) setState(() => _reachable = false);
      return;
    }
    try {
      final st = await b.status();
      Map<String, dynamic>? cfg = _config;
      if (withConfig || cfg == null) cfg = await b.getConfig();
      if (mounted) {
        setState(() {
          _reachable = true;
          _status = st;
          _config = cfg;
        });
      }
    } catch (_) {
      if (mounted) setState(() => _reachable = false);
    }
  }

  Future<void> _run(Future<void> Function() f) async {
    setState(() => _busy = true);
    try {
      await f();
    } catch (e) {
      if (mounted) showMessage(context, e.toString(), error: true);
    } finally {
      await _refresh(withConfig: true);
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _toggle(bool on) => _run(() async {
        if (on) {
          await b.up();
        } else {
          await b.down();
        }
      });

  Future<void> _saveConfig(Map<String, dynamic> cfg) => _run(() async {
        final saved = await b.setConfig(cfg);
        _config = saved;
        if (mounted) showMessage(context, 'Saved');
      });

  @override
  Widget build(BuildContext context) {
    if (_reachable == null) {
      return const Scaffold(body: Center(child: CircularProgressIndicator()));
    }
    if (_reachable == false) return _serviceDown(context);
    final st = _status!;
    final cfg = _config!;
    if (st['configured'] != true) {
      return SetupScreen(
        backend: b,
        config: cfg,
        onDone: (c) => _run(() async {
          await b.setConfig(c);
          await b.up();
        }),
      );
    }
    final running = st['running'] == true;
    final pages = [
      PeersScreen(status: st),
      SubnetsScreen(
          config: cfg, status: st, canRouteLan: b.canRouteLan, onSave: _saveConfig),
      SettingsScreen(
          backend: b, config: cfg, onSave: _saveConfig, network: st['network']?.toString()),
      LogsScreen(backend: b),
    ];
    const dests = [
      (Icons.hub_outlined, Icons.hub, 'Peers'),
      (Icons.lan_outlined, Icons.lan, 'Subnets'),
      (Icons.settings_outlined, Icons.settings, 'Settings'),
      (Icons.article_outlined, Icons.article, 'Logs'),
    ];
    final wide = MediaQuery.sizeOf(context).width >= 720;
    final body = Column(children: [
      _header(context, st, running),
      const Divider(height: 1),
      Expanded(child: pages[_tab]),
    ]);
    return Scaffold(
      body: SafeArea(
        child: wide
            ? Row(children: [
                NavigationRail(
                  selectedIndex: _tab,
                  labelType: NavigationRailLabelType.all,
                  leading: Padding(
                    padding: const EdgeInsets.symmetric(vertical: 8),
                    child: Image.asset('assets/logo.png', width: 44, height: 44),
                  ),
                  onDestinationSelected: (i) => setState(() => _tab = i),
                  destinations: [
                    for (final d in dests)
                      NavigationRailDestination(
                          icon: Icon(d.$1), selectedIcon: Icon(d.$2), label: Text(d.$3)),
                  ],
                ),
                const VerticalDivider(width: 1),
                Expanded(child: body),
              ])
            : body,
      ),
      bottomNavigationBar: wide
          ? null
          : NavigationBar(
              selectedIndex: _tab,
              onDestinationSelected: (i) => setState(() => _tab = i),
              destinations: [
                for (final d in dests)
                  NavigationDestination(
                      icon: Icon(d.$1), selectedIcon: Icon(d.$2), label: d.$3),
              ],
            ),
    );
  }

  Widget _header(BuildContext context, Map<String, dynamic> st, bool running) {
    final eng = st['engine'] as Map<String, dynamic>?;
    final cs = Theme.of(context).colorScheme;
    final relays = (eng?['relays'] as List?) ?? [];
    final relaysOk = relays.where((r) => r['ok'] == true).length;
    final warning = (eng?['warning'] ?? st['error'])?.toString();
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 12, 16, 12),
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Row(children: [
          Icon(Icons.shield, color: running ? Colors.green : cs.outline, size: 32),
          const SizedBox(width: 12),
          Expanded(
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text(_config?['name']?.toString() ?? '',
                  style: Theme.of(context).textTheme.titleLarge),
              Text(
                running
                    ? '${eng?['ip']}  ·  relays $relaysOk/${relays.length}  ·  network ${st['network'] ?? '-'}  ·  v${st['version']}'
                    : 'Disconnected  ·  network ${st['network'] ?? '-'}  ·  v${st['version']}',
                style: Theme.of(context).textTheme.bodySmall,
              ),
            ]),
          ),
          if (_busy)
            const Padding(
              padding: EdgeInsets.only(right: 12),
              child: SizedBox(
                  width: 20, height: 20, child: CircularProgressIndicator(strokeWidth: 2)),
            ),
          Switch(value: running, onChanged: _busy ? null : _toggle),
        ]),
        if (warning != null && warning.isNotEmpty)
          Padding(
            padding: const EdgeInsets.only(top: 8),
            child: Text(warning, style: TextStyle(color: cs.error)),
          ),
      ]),
    );
  }

  Widget _serviceDown(BuildContext context) {
    return Scaffold(
      body: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 460),
          child: Padding(
            padding: const EdgeInsets.all(24),
            child: Column(mainAxisSize: MainAxisSize.min, children: [
              Image.asset('assets/logo.png', width: 96, height: 96),
              const SizedBox(height: 16),
              Text(ServiceControl.help, textAlign: TextAlign.center),
              const SizedBox(height: 24),
              FilledButton.icon(
                icon: const Icon(Icons.play_arrow),
                label: const Text('Start service'),
                onPressed: _busy
                    ? null
                    : () => _run(() async {
                          final err = await ServiceControl.start();
                          if (err != null) throw BackendException(err);
                          await Future.delayed(const Duration(seconds: 2));
                        }),
              ),
            ]),
          ),
        ),
      ),
    );
  }
}
