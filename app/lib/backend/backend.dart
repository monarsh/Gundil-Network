import 'dart:io';

import 'android_backend.dart';
import 'desktop_backend.dart';

/// Error from the core with a readable message.
class BackendException implements Exception {
  BackendException(this.message);
  final String message;
  @override
  String toString() => message;
}

/// Connection from the UI to the Go core.
abstract class Backend {
  static Backend create() =>
      Platform.isAndroid ? AndroidBackend() : DesktopBackend();

  /// True if this platform can share local subnets (Linux only).
  bool get canRouteLan => Platform.isLinux;

  /// Desktop only: true if the gundild service answers.
  Future<bool> reachable();

  Future<Map<String, dynamic>> call(String method, String path,
      [Map<String, dynamic>? body]);

  Future<Map<String, dynamic>> status() => call('GET', '/api/status');
  Future<Map<String, dynamic>> getConfig() => call('GET', '/api/config');
  Future<Map<String, dynamic>> setConfig(Map<String, dynamic> cfg) =>
      call('PUT', '/api/config', cfg);
  Future<Map<String, dynamic>> defaults() => call('GET', '/api/defaults');
  Future<String> newKey() async =>
      (await call('GET', '/api/newkey'))['key'] as String;
  Future<Map<String, dynamic>> up() => call('POST', '/api/up');
  Future<Map<String, dynamic>> down() => call('POST', '/api/down');
}
