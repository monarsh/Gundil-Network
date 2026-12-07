import 'dart:convert';

import 'package:flutter/services.dart';

import 'backend.dart';

/// Calls the Go core in the same process through Kotlin.
class AndroidBackend extends Backend {
  static const _ch = MethodChannel('gundil/core');

  @override
  Future<bool> reachable() async => true;

  @override
  Future<Map<String, dynamic>> call(String method, String path,
      [Map<String, dynamic>? body]) async {
    String raw;
    if (method == 'POST' && path == '/api/up') {
      // Kotlin asks for VPN permission and starts the VpnService.
      raw = await _ch.invokeMethod<String>('up') ?? '{}';
    } else if (method == 'POST' && path == '/api/down') {
      raw = await _ch.invokeMethod<String>('down') ?? '{}';
    } else {
      raw = await _ch.invokeMethod<String>('call', {
            'method': method,
            'path': path,
            'body': body == null ? '' : jsonEncode(body),
          }) ??
          '{}';
    }
    final data = jsonDecode(raw) as Map<String, dynamic>;
    if (data['error'] != null && data['version'] == null) {
      throw BackendException(data['error'].toString());
    }
    return data;
  }
}
