import 'package:flutter/material.dart';

import '../backend/backend.dart';
import '../util.dart';

/// First run: choose a device name and a network key.
class SetupScreen extends StatefulWidget {
  const SetupScreen(
      {super.key, required this.backend, required this.config, required this.onDone});
  final Backend backend;
  final Map<String, dynamic> config;
  final void Function(Map<String, dynamic>) onDone;

  @override
  State<SetupScreen> createState() => _SetupScreenState();
}

class _SetupScreenState extends State<SetupScreen> {
  late final _name = TextEditingController(text: widget.config['name']?.toString());
  final _key = TextEditingController();
  final _form = GlobalKey<FormState>();

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: Center(
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(24),
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 460),
            child: Form(
              key: _form,
              child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
                Center(
                  child: Image.asset('assets/logo.png', width: 112, height: 112),
                ),
                const SizedBox(height: 12),
                Text('Gundil Network',
                    textAlign: TextAlign.center,
                    style: Theme.of(context).textTheme.headlineSmall),
                const SizedBox(height: 8),
                const Text(
                  'Enter the same network key on every device. '
                  'Make a new key for a new network.',
                  textAlign: TextAlign.center,
                ),
                const SizedBox(height: 24),
                TextFormField(
                  controller: _name,
                  decoration: const InputDecoration(
                      labelText: 'Device name', border: OutlineInputBorder()),
                  validator: (v) => (v == null || v.trim().isEmpty) ? 'Enter a name' : null,
                ),
                const SizedBox(height: 16),
                TextFormField(
                  controller: _key,
                  // Keys are case-sensitive: stop the keyboard from changing them.
                  autocorrect: false,
                  enableSuggestions: false,
                  keyboardType: TextInputType.visiblePassword,
                  textCapitalization: TextCapitalization.none,
                  decoration: InputDecoration(
                    labelText: 'Network key',
                    border: const OutlineInputBorder(),
                    suffixIcon: IconButton(
                      tooltip: 'Make a new key',
                      icon: const Icon(Icons.casino_outlined),
                      onPressed: () async {
                        try {
                          _key.text = await widget.backend.newKey();
                        } catch (e) {
                          if (context.mounted) showMessage(context, '$e', error: true);
                        }
                      },
                    ),
                  ),
                  validator: (v) =>
                      (v == null || v.trim().length < 8) ? 'Use at least 8 characters' : null,
                ),
                const SizedBox(height: 24),
                FilledButton(
                  onPressed: () {
                    if (!_form.currentState!.validate()) return;
                    final c = Map<String, dynamic>.from(widget.config);
                    c['name'] = _name.text.trim();
                    c['networkKey'] = _key.text.trim();
                    widget.onDone(c);
                  },
                  child: const Text('Join network'),
                ),
              ]),
            ),
          ),
        ),
      ),
    );
  }
}
