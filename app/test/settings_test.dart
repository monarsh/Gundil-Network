import 'package:flutter_test/flutter_test.dart';
import 'package:gundil/screens/settings_screen.dart';
import 'package:gundil/util.dart';

void main() {
  test('ICE server text round trip', () {
    const text = 'stun:a.example:3478\n'
        'turn:b.example:3478,turn:b.example:443?transport=tcp user pass';
    final servers = textToIce(text);
    expect(servers.length, 2);
    expect(servers[1]['username'], 'user');
    expect((servers[1]['urls'] as List).length, 2);
    expect(iceToText(servers), text);
  });

  test('formatBytes', () {
    expect(formatBytes(512), '512 B');
    expect(formatBytes(2048), '2.0 KB');
  });

  test('cidr pattern', () {
    expect(cidrPattern.hasMatch('192.168.1.0/24'), isTrue);
    expect(cidrPattern.hasMatch('192.168.1.0'), isFalse);
  });
}
