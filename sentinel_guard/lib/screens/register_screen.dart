import 'package:flutter/material.dart';

import '../password_rules.dart';
import '../services/api_service.dart';
import '../widgets/auth_page.dart';
import '../widgets/common.dart';

class RegisterScreen extends StatefulWidget {
  const RegisterScreen({super.key});

  @override
  State<RegisterScreen> createState() => _RegisterScreenState();
}

class _RegisterScreenState extends State<RegisterScreen> {
  final _name = TextEditingController();
  final _cpf = TextEditingController();
  final _email = TextEditingController();
  final _password = TextEditingController();
  String? _error;
  bool _isLoading = false;

  @override
  void dispose() {
    _name.dispose();
    _cpf.dispose();
    _email.dispose();
    _password.dispose();
    super.dispose();
  }

  bool get _ready =>
      _name.text.trim().isNotEmpty &&
      _cpf.text.length == 14 &&
      _email.text.contains('@') &&
      isStrongPassword(_password.text);

  void _refresh(String _) => setState(() {});

  void _formatCpf(String value) {
    final text = formatCpf(value);
    _cpf.value = TextEditingValue(
      text: text,
      selection: TextSelection.collapsed(offset: text.length),
    );
    setState(() {});
  }

  Future<void> _submit() async {
    if (_isLoading || !_ready) return;
    setState(() {
      _isLoading = true;
      _error = null;
    });
    final api = ApiService();
    final credentials = {
      'email': _email.text.trim(),
      'password': _password.text,
    };
    try {
      await api.dio.post(
        '/auth/register',
        data: {
          ...credentials,
          'full_name': _name.text.trim(),
          'cpf': _cpf.text,
        },
      );
    } catch (e) {
      if (mounted) {
        setState(() {
          _error = errorMessage(e);
          _isLoading = false;
        });
      }
      return;
    }
    try {
      final response = await api.dio.post('/auth/login', data: credentials);
      await api.saveTokens(response.data);
      if (!mounted) return;
      Navigator.pushNamedAndRemoveUntil(context, '/dashboard', (_) => false);
    } catch (_) {
      // A conta já existe: repetir o cadastro só daria "e-mail já cadastrado".
      if (!mounted) return;
      showMessage(context, 'Conta criada. Entre com seu e-mail e senha.');
      Navigator.pop(context);
    }
  }

  @override
  Widget build(BuildContext context) {
    return AuthPage(
      subtitle: 'Crie sua conta',
      action: 'Criar conta',
      onSubmit: _ready ? _submit : null,
      loading: _isLoading,
      error: _error,
      footer: [
        const SizedBox(height: 8),
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('Já tem uma conta? Entrar'),
        ),
      ],
      children: [
        AuthField(
          controller: _name,
          label: 'Nome completo',
          icon: Icons.person_outline,
          autofill: AutofillHints.name,
          capitalization: TextCapitalization.words,
          onChanged: _refresh,
        ),
        AuthField(
          controller: _cpf,
          label: 'CPF',
          icon: Icons.badge_outlined,
          keyboard: TextInputType.number,
          onChanged: _formatCpf,
        ),
        AuthField(
          controller: _email,
          label: 'E-mail',
          icon: Icons.email_outlined,
          keyboard: TextInputType.emailAddress,
          autofill: AutofillHints.newUsername,
          onChanged: _refresh,
        ),
        AuthField(
          controller: _password,
          label: 'Senha',
          icon: Icons.lock_outline,
          obscure: true,
          autofill: AutofillHints.newPassword,
          onChanged: _refresh,
          onSubmitted: _submit,
        ),
        Padding(
          padding: const EdgeInsets.only(bottom: 24),
          child: Wrap(
            spacing: 16,
            runSpacing: 8,
            children: [
              for (final rule in passwordRules.entries)
                _Rule(rule.key, met: rule.value(_password.text)),
            ],
          ),
        ),
      ],
    );
  }
}

class _Rule extends StatelessWidget {
  const _Rule(this.label, {required this.met});

  final String label;
  final bool met;

  @override
  Widget build(BuildContext context) {
    final color = met ? Colors.greenAccent : Colors.grey;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(met ? Icons.check : Icons.close, size: 14, color: color),
        const SizedBox(width: 4),
        Text(label, style: TextStyle(fontSize: 12, color: color)),
      ],
    );
  }
}
