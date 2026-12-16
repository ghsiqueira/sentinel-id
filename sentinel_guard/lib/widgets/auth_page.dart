import 'dart:async';

import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';

/// Estrutura comum das telas de fora da conta: marca, aviso, campos e botão.
class AuthPage extends StatelessWidget {
  const AuthPage({
    super.key,
    required this.subtitle,
    required this.children,
    required this.action,
    required this.onSubmit,
    this.loading = false,
    this.error,
    this.footer = const [],
  });

  final String subtitle;
  final List<Widget> children;
  final String action;

  /// Nulo deixa o botão desligado.
  final VoidCallback? onSubmit;
  final bool loading;
  final String? error;
  final List<Widget> footer;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: SafeArea(
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(32),
            child: AutofillGroup(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  const Icon(Icons.shield_moon, size: 80, color: Colors.blue),
                  const SizedBox(height: 16),
                  Text(
                    'SENTINEL ID',
                    textAlign: TextAlign.center,
                    style: GoogleFonts.jetBrainsMono(
                      fontSize: 28,
                      fontWeight: FontWeight.bold,
                      letterSpacing: 2,
                    ),
                  ),
                  const SizedBox(height: 8),
                  Text(
                    subtitle,
                    textAlign: TextAlign.center,
                    style: TextStyle(color: Colors.blue[200]),
                  ),
                  const SizedBox(height: 40),
                  ...children,
                  if (error != null)
                    Padding(
                      padding: const EdgeInsets.only(bottom: 16),
                      child: Text(
                        error!,
                        textAlign: TextAlign.center,
                        style: const TextStyle(color: Colors.redAccent),
                      ),
                    ),
                  SizedBox(
                    height: 56,
                    child: FilledButton(
                      onPressed: loading ? null : onSubmit,
                      child: loading
                          ? const CircularProgressIndicator()
                          : Text(action),
                    ),
                  ),
                  if (loading) const _SlowServerHint(),
                  ...footer,
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// O servidor gratuito dorme sem uso; avisa quando a espera passa do normal.
class _SlowServerHint extends StatefulWidget {
  const _SlowServerHint();

  @override
  State<_SlowServerHint> createState() => _SlowServerHintState();
}

class _SlowServerHintState extends State<_SlowServerHint> {
  late final Timer _timer;
  bool _visible = false;

  @override
  void initState() {
    super.initState();
    _timer = Timer(const Duration(seconds: 5), () {
      setState(() => _visible = true);
    });
  }

  @override
  void dispose() {
    _timer.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    if (!_visible) return const SizedBox.shrink();
    return const Padding(
      padding: EdgeInsets.only(top: 16),
      child: Text(
        'Acordando o servidor. Pode levar cerca de 1 minuto.',
        textAlign: TextAlign.center,
        style: TextStyle(color: Colors.grey),
      ),
    );
  }
}

class AuthField extends StatelessWidget {
  const AuthField({
    super.key,
    required this.controller,
    required this.label,
    required this.icon,
    this.autofill,
    this.obscure = false,
    this.keyboard,
    this.capitalization = TextCapitalization.none,
    this.onChanged,
    this.onSubmitted,
  });

  final TextEditingController controller;
  final String label;
  final IconData icon;
  final String? autofill;
  final bool obscure;
  final TextInputType? keyboard;
  final TextCapitalization capitalization;
  final ValueChanged<String>? onChanged;

  /// Nulo leva o teclado para o próximo campo.
  final VoidCallback? onSubmitted;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 16),
      child: TextField(
        controller: controller,
        obscureText: obscure,
        keyboardType: keyboard,
        textCapitalization: capitalization,
        autocorrect: false,
        autofillHints: autofill == null ? null : [autofill!],
        textInputAction: onSubmitted == null
            ? TextInputAction.next
            : TextInputAction.done,
        onChanged: onChanged,
        onSubmitted: onSubmitted == null ? null : (_) => onSubmitted!(),
        decoration: InputDecoration(
          labelText: label,
          prefixIcon: Icon(icon, color: Colors.blue),
          border: OutlineInputBorder(borderRadius: BorderRadius.circular(12)),
          filled: true,
          fillColor: Colors.blue.withValues(alpha: 0.05),
        ),
      ),
    );
  }
}
