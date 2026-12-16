import 'package:flutter/material.dart';

import '../services/api_service.dart';
import '../widgets/auth_page.dart';

class LoginScreen extends StatefulWidget {
  const LoginScreen({super.key});

  @override
  State<LoginScreen> createState() => _LoginScreenState();
}

class _LoginScreenState extends State<LoginScreen> {
  final _email = TextEditingController();
  final _password = TextEditingController();
  final _code = TextEditingController();
  String? _mfaToken;
  String? _error;
  bool _isLoading = false;

  @override
  void dispose() {
    _email.dispose();
    _password.dispose();
    _code.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (_isLoading) return;
    setState(() {
      _isLoading = true;
      _error = null;
    });
    try {
      final api = ApiService();
      final response = _mfaToken == null
          ? await api.dio.post(
              '/auth/login',
              data: {'email': _email.text.trim(), 'password': _password.text},
            )
          : await api.dio.post(
              '/auth/mfa/verify',
              data: {'mfa_token': _mfaToken, 'code': _code.text},
            );
      if (response.data['mfa_required'] == true) {
        _password.clear();
        setState(() => _mfaToken = response.data['mfa_token']);
        return;
      }
      await api.saveTokens(response.data);
      if (mounted) Navigator.pushReplacementNamed(context, '/dashboard');
    } catch (e) {
      if (mounted) setState(() => _error = errorMessage(e));
    } finally {
      if (mounted) setState(() => _isLoading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final needsCode = _mfaToken != null;
    return AuthPage(
      subtitle: needsCode
          ? 'Digite o código do autenticador ou um código de recuperação'
          : 'Seu celular é a sua chave',
      action: needsCode ? 'Confirmar' : 'Entrar',
      onSubmit: _submit,
      loading: _isLoading,
      error: _error,
      footer: needsCode
          ? [
              TextButton(
                onPressed: () => setState(() {
                  _mfaToken = null;
                  _error = null;
                  _code.clear();
                }),
                child: const Text('Voltar'),
              ),
            ]
          : [
              const SizedBox(height: 8),
              TextButton(
                onPressed: () =>
                    Navigator.pushNamed(context, '/forgot-password'),
                child: const Text('Esqueci minha senha'),
              ),
              TextButton(
                onPressed: () => Navigator.pushNamed(context, '/register'),
                child: const Text('Não tem uma conta? Cadastre-se'),
              ),
            ],
      children: needsCode
          ? [
              AuthField(
                controller: _code,
                label: 'Código',
                icon: Icons.pin_outlined,
                autofill: AutofillHints.oneTimeCode,
                onSubmitted: _submit,
              ),
            ]
          : [
              AuthField(
                controller: _email,
                label: 'E-mail',
                icon: Icons.email_outlined,
                keyboard: TextInputType.emailAddress,
                autofill: AutofillHints.username,
              ),
              AuthField(
                controller: _password,
                label: 'Senha',
                icon: Icons.lock_outline,
                obscure: true,
                autofill: AutofillHints.password,
                onSubmitted: _submit,
              ),
            ],
    );
  }
}
