import 'dart:io';

/// Starts the privileged gundild service on desktop systems.
class ServiceControl {
  static String get _exeDir => File(Platform.resolvedExecutable).parent.path;

  /// Short help text for the user.
  static String get help {
    if (Platform.isWindows) {
      return 'The Gundil Network service is not running. Click "Start service" and accept the Administrator prompt.';
    }
    return 'The gundild service is not running. Click "Start service" and enter your password. '
        'This installs and starts a systemd service.';
  }

  /// Tries to start the service. Returns an error text, or null on success.
  static Future<String?> start() async {
    try {
      if (Platform.isWindows) {
        final r = await Process.run('powershell', [
          '-NoProfile',
          '-Command',
          "Start-Process sc.exe -ArgumentList 'start','Gundil' -Verb RunAs -WindowStyle Hidden -Wait",
        ]);
        return r.exitCode == 0 ? null : '${r.stderr}';
      }
      if (Platform.isLinux) {
        // Installed from the .deb: the unit already exists.
        if (File('/lib/systemd/system/gundild.service').existsSync() ||
            File('/etc/systemd/system/gundild.service').existsSync()) {
          final r = await Process.run('pkexec', ['systemctl', 'enable', '--now', 'gundild']);
          return r.exitCode == 0 ? null : '${r.stderr}';
        }
        // AppImage: root cannot read the FUSE mount, so copy the files to a temp folder first.
        final src = File('$_exeDir/gundild');
        final script = File('$_exeDir/install-service.sh');
        if (!src.existsSync() || !script.existsSync()) {
          return 'gundild was not found next to the app ($_exeDir).';
        }
        final tmp = await Directory.systemTemp.createTemp('gundil-');
        final d = await src.copy('${tmp.path}/gundild');
        final s = await script.copy('${tmp.path}/install-service.sh');
        final r = await Process.run('pkexec', ['/bin/sh', s.path, d.path]);
        await tmp.delete(recursive: true);
        return r.exitCode == 0 ? null : '${r.stderr}${r.stdout}';
      }
      return 'Unsupported platform';
    } catch (e) {
      return e.toString();
    }
  }
}
