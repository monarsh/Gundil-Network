import 'dart:convert';

import 'package:http/http.dart' as http;

import 'backend.dart';

/// Talks to the gundild daemon on 127.0.0.1:41641.
class DesktopBackend extends Backend {
  static const base = 'http://127.0.0.1:41641';
  final _client = http.Client();

  @override
  Future<bool> reachable() async {
    try {
      await call('GET', '/api/status').timeout(const Duration(seconds: 2));
      return true;
    } catch (_) {
      return false;
    }
  }

  @override
  Future<Map<String, dynamic>> call(String method, String path,
      [Map<String, dynamic>? body]) async {
    final req = http.Request(method, Uri.parse('$base$path'));
    req.headers['X-Gundil'] = '1';
    if (body != null) {
      req.headers['Content-Type'] = 'application/json';
      req.body = jsonEncode(body);
    }
    final res = await http.Response.fromStream(
        await _client.send(req).timeout(const Duration(seconds: 20)));
    final data = jsonDecode(res.body) as Map<String, dynamic>;
    if (res.statusCode != 200) {
      throw BackendException(data['error']?.toString() ?? 'HTTP ${res.statusCode}');
    }
    return data;
  }
}
