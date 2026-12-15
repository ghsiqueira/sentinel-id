import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';

import '../services/api_service.dart';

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

  Widget _field(
    TextEditingController controller,
    String label,
    IconData icon, {
    bool obscure = false,
    TextInputType? keyboard,
    required String autofill,
  }) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 16),
      child: TextField(
        controller: controller,
        obscureText: obscure,
        keyboardType: keyboard,
        autocorrect: false,
        autofillHints: [autofill],
        onSubmitted: (_) => _isLoading ? null : _submit(),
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

  @override
  Widget build(BuildContext context) {
    final needsCode = _mfaToken != null;
    return Scaffold(
      body: Center(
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
                  needsCode
                      ? 'Digite o código do autenticador ou um código de recuperação'
                      : 'Seu celular é a sua chave',
                  textAlign: TextAlign.center,
                  style: TextStyle(color: Colors.blue[200]),
                ),
                const SizedBox(height: 48),
                if (needsCode)
                  _field(
                    _code,
                    'Código',
                    Icons.pin_outlined,
                    autofill: AutofillHints.oneTimeCode,
                  )
                else ...[
                  _field(
                    _email,
                    'E-mail',
                    Icons.email_outlined,
                    keyboard: TextInputType.emailAddress,
                    autofill: AutofillHints.username,
                  ),
                  _field(
                    _password,
                    'Senha',
                    Icons.lock_outline,
                    obscure: true,
                    autofill: AutofillHints.password,
                  ),
                ],
                if (_error != null)
                  Padding(
                    padding: const EdgeInsets.only(bottom: 16),
                    child: Text(
                      _error!,
                      textAlign: TextAlign.center,
                      style: const TextStyle(color: Colors.redAccent),
                    ),
                  ),
                SizedBox(
                  height: 56,
                  child: FilledButton(
                    onPressed: _isLoading ? null : _submit,
                    child: _isLoading
                        ? const CircularProgressIndicator()
                        : Text(needsCode ? 'Confirmar' : 'Entrar'),
                  ),
                ),
                if (needsCode)
                  TextButton(
                    onPressed: () => setState(() {
                      _mfaToken = null;
                      _error = null;
                      _code.clear();
                    }),
                    child: const Text('Voltar'),
                  ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
