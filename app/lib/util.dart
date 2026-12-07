import 'package:flutter/material.dart';

String formatBytes(num b) {
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  var v = b.toDouble();
  var i = 0;
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024;
    i++;
  }
  return '${v.toStringAsFixed(i == 0 ? 0 : 1)} ${units[i]}';
}

void showMessage(BuildContext context, String text, {bool error = false}) {
  final cs = Theme.of(context).colorScheme;
  ScaffoldMessenger.of(context).showSnackBar(SnackBar(
    content: Text(text),
    backgroundColor: error ? cs.error : null,
  ));
}

/// Readable label and color for a connection path.
(String, Color) pathLabel(String path, ColorScheme cs) {
  switch (path) {
    case 'direct-lan':
      return ('Direct (LAN)', Colors.green);
    case 'direct-stun':
      return ('Direct (STUN)', Colors.teal);
    case 'relay-turn':
      return ('Relay (TURN)', Colors.orange);
    default:
      return ('Connecting', cs.outline);
  }
}

final cidrPattern = RegExp(r'^(\d{1,3}\.){3}\d{1,3}/\d{1,2}$');
