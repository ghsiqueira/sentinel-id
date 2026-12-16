import 'package:flutter/material.dart';

import '../services/api_service.dart';
import '../widgets/auth_page.dart';

class ForgotPasswordScreen extends StatefulWidget {
  const ForgotPasswordScreen({super.key});

  @override
  State<ForgotPasswordScreen> createState() => _ForgotPasswordScreenState();
}

class _ForgotPasswordScreenState extends State<ForgotPasswordScreen> {
  final _email = TextEditingController();
  String? _error;
  bool _isLoading = false;
  bool _sent = false;

  @override
  void dispose() {
    _email.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (_isLoading) return;
    setState(() {
      _isLoading = true;
      _error = null;
    });
    try {
      await ApiService().dio.post(
        '/auth/password/forgot',
        data: {'email': _email.text.trim()},
      );
      if (mounted) setState(() => _sent = true);
    } catch (e) {
      if (mounted) setState(() => _error = errorMessage(e));
    } finally {
      if (mounted) setState(() => _isLoading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_sent) {
      return AuthPage(
        subtitle: 'Confira seu e-mail',
        action: 'Voltar ao login',
        onSubmit: () => Navigator.pop(context),
        children: [
          Padding(
            padding: const EdgeInsets.only(bottom: 24),
            child: Text(
              'Se houver uma conta com ${_email.text.trim()}, o link chegará em '
              'instantes e vale por 30 minutos. Se não aparecer, veja o spam.',
              textAlign: TextAlign.center,
            ),
          ),
        ],
      );
    }
    return AuthPage(
      subtitle: 'Enviaremos um link para você criar uma senha nova',
      action: 'Enviar link',
      onSubmit: _submit,
      loading: _isLoading,
      error: _error,
      footer: [
        const SizedBox(height: 8),
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('Voltar ao login'),
        ),
      ],
      children: [
        AuthField(
          controller: _email,
          label: 'E-mail',
          icon: Icons.email_outlined,
          keyboard: TextInputType.emailAddress,
          autofill: AutofillHints.username,
          onSubmitted: _submit,
        ),
      ],
    );
  }
}
