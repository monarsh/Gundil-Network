import 'package:flutter/material.dart';

import 'backend/backend.dart';
import 'screens/home_screen.dart';

void main() {
  runApp(GundilApp(backend: Backend.create()));
}

class GundilApp extends StatelessWidget {
  const GundilApp({super.key, required this.backend});
  final Backend backend;

  @override
  Widget build(BuildContext context) {
    const seed = Color(0xFF4F46E5);
    return MaterialApp(
      title: 'Gundil Network',
      debugShowCheckedModeBanner: false,
      theme: ThemeData(colorSchemeSeed: seed, useMaterial3: true),
      darkTheme: ThemeData(
          colorSchemeSeed: seed, brightness: Brightness.dark, useMaterial3: true),
      home: HomeScreen(backend: backend),
    );
  }
}
