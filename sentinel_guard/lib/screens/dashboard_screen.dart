import 'dart:async';
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:local_auth/local_auth.dart';

import '../formatters.dart';
import '../models/login_request.dart';
import '../services/api_service.dart';
import '../services/device_key.dart';
import '../services/push.dart';
import '../widgets/common.dart';
import '../widgets/update_card.dart';
import 'qr_scanner_screen.dart';

class DashboardScreen extends StatefulWidget {
  const DashboardScreen({super.key});

  @override
  State<DashboardScreen> createState() => _DashboardScreenState();
}

class _DashboardScreenState extends State<DashboardScreen> {
  final _api = ApiService();
  final _localAuth = LocalAuthentication();
  late final AppLifecycleListener _lifecycle;

  Timer? _timer;
  bool _checking = false;
  bool _isLoading = false;
  Map<String, dynamic>? _profile;
  bool _trusted = false;
  String? _error;
  final Set<String> _handled = {};

  @override
  void initState() {
    super.initState();
    // A consulta só roda com o app aberto, para não gastar bateria à toa.
    _lifecycle = AppLifecycleListener(onShow: _start, onHide: _stop);
    _start();
  }

  @override
  void dispose() {
    _lifecycle.dispose();
    _stop();
    super.dispose();
  }

  void _start() {
    _stop();
    _loadProfile();
    _timer = Timer.periodic(
      const Duration(seconds: 3),
      (_) => _checkPendingPrompt(),
    );
  }

  void _stop() => _timer?.cancel();

  Future<void> _loadProfile() async {
    try {
      final response = await _api.dio.get('/users/me');
      final key = await DeviceKey.load();
      if (!mounted) return;
      setState(() {
        _profile = response.data;
        _trusted = _profile!['trusted_device']?['public_key'] == key.publicKey;
        _error = null;
      });
      if (_trusted) unawaited(Push.register());
    } catch (e) {
      if (mounted) setState(() => _error = errorMessage(e));
    }
  }

  Future<void> _checkPendingPrompt() async {
    if (_checking) return;
    _checking = true;
    try {
      if (_profile == null) {
        await _loadProfile();
        return;
      }
      // Também serve para notar uma sessão revogada: o 401 leva ao login.
      final response = await _api.dio.get('/users/login-requests/pending');
      if (response.statusCode != 200 || !_trusted) return;
      final request = LoginRequest.fromJson(response.data);
      if (_handled.contains(request.id) || !mounted) return;
      await _decide(request);
    } catch (e) {
      debugPrint('Consulta de pedidos falhou: $e');
    } finally {
      _checking = false;
    }
  }

  /// Mostra quem está pedindo acesso e envia a decisão ao servidor.
  Future<void> _decide(LoginRequest request) async {
    final approve = await showDialog<bool>(
      context: context,
      barrierDismissible: false,
      builder: (context) => AlertDialog(
        icon: const Icon(Icons.security, color: Colors.blue),
        title: const Text('É você tentando entrar?'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('Dispositivo: ${describeDevice(request.deviceInfo)}'),
            const SizedBox(height: 4),
            Text('Local: ${request.location} (${request.ipAddress})'),
            const SizedBox(height: 16),
            const Text('Se não reconhece este acesso, bloqueie.'),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: const Text(
              'Não, bloquear',
              style: TextStyle(color: Colors.redAccent),
            ),
          ),
          FilledButton.icon(
            onPressed: () => Navigator.pop(context, true),
            icon: const Icon(Icons.fingerprint),
            label: const Text('Sim, sou eu'),
          ),
        ],
      ),
    );
    if (approve == null) return;
    _handled.add(request.id);

    try {
      final path = '/users/login-requests/${request.id}';
      if (!approve) {
        await _api.dio.post('$path/reject');
        _notify('Acesso bloqueado.');
        return;
      }
      if (!await _localAuth.isDeviceSupported()) {
        _notify(
          'Configure um bloqueio de tela no celular para aprovar logins.',
          error: true,
        );
        return;
      }
      final confirmed = await _localAuth.authenticate(
        localizedReason: 'Confirme sua identidade para liberar o acesso',
      );
      if (!confirmed) {
        _handled.remove(request.id); // dá para tentar de novo até expirar
        return;
      }
      final signature = await (await DeviceKey.load()).signApproval(request);
      await _api.dio.post('$path/approve', data: {'signature': signature});
      _notify('Login autorizado!');
    } on LocalAuthException {
      _handled.remove(request.id);
      _notify('Não foi possível confirmar sua identidade.', error: true);
    } catch (e) {
      _notify(errorMessage(e), error: true);
    }
  }

  void _notify(String message, {bool error = false}) {
    if (mounted) showMessage(context, message, error: error);
  }

  Future<void> _run(Future<void> Function() action) async {
    setState(() => _isLoading = true);
    try {
      await action();
    } catch (e) {
      _notify(errorMessage(e), error: true);
    } finally {
      if (mounted) setState(() => _isLoading = false);
    }
  }

  Future<void> _scan() async {
    final id = await Navigator.push<String>(
      context,
      MaterialPageRoute(builder: (_) => const QRScannerScreen()),
    );
    if (id == null || !mounted) return;
    if (!RegExp(r'^[0-9a-fA-F-]{36}$').hasMatch(id)) {
      _notify('Este QR Code não é do Sentinel ID.', error: true);
      return;
    }
    await _run(() async {
      final response = await _api.dio.get('/users/login-requests/$id');
      if (mounted) await _decide(LoginRequest.fromJson(response.data));
    });
  }

  Future<void> _trustThisDevice() async {
    final password = await showDialog<String>(
      context: context,
      builder: (_) => const _PasswordDialog(),
    );
    if (password == null || password.isEmpty) return;
    await _run(() async {
      final key = await DeviceKey.load();
      await _api.dio.put(
        '/users/trusted-device',
        data: {
          'name': Platform.isIOS ? 'iPhone' : 'Celular Android',
          'public_key': key.publicKey,
          'password': password,
        },
      );
      await _loadProfile();
      _notify('Este é agora o seu celular de confiança.');
    });
  }

  Future<void> _revokeAll() async {
    final confirmed = await confirm(
      context,
      title: 'Zona de perigo',
      message:
          'Isto vai desconectar você, TODOS os outros dispositivos e os apps conectados.',
      action: 'DERRUBAR TUDO',
    );
    if (!confirmed) return;
    await _run(() async {
      await _api.dio.post('/users/revoke-all');
      await _api.endSession();
    });
  }

  Widget _statusCard() {
    final profile = _profile;
    final (icon, color, title, subtitle) = switch ((profile, _error)) {
      (null, null) => (Icons.sync, Colors.grey, 'Conectando...', ''),
      (null, _) => (Icons.wifi_off, Colors.red, 'Sem conexão', _error!),
      _ when _trusted => (
        Icons.verified_user,
        Colors.green,
        profile!['full_name'] as String,
        'Este é o seu celular de confiança',
      ),
      _ => (
        Icons.gpp_maybe,
        Colors.orange,
        profile!['full_name'] as String,
        'Este celular ainda não pode aprovar logins',
      ),
    };
    return Card(
      child: ListTile(
        contentPadding: const EdgeInsets.all(16),
        leading: Icon(icon, color: color, size: 32),
        title: Text(title),
        subtitle: Text(subtitle),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        backgroundColor: Colors.transparent,
        title: Text(
          'COMANDO CENTRAL',
          style: GoogleFonts.jetBrainsMono(fontWeight: FontWeight.bold),
        ),
        centerTitle: true,
        actions: [
          IconButton(
            tooltip: 'Sair',
            icon: const Icon(Icons.logout),
            onPressed: _isLoading ? null : () => _run(_api.logout),
          ),
        ],
      ),
      body: ListView(
        padding: const EdgeInsets.all(24),
        children: [
          const UpdateCard(),
          _statusCard(),
          const SizedBox(height: 16),
          if (_profile != null)
            FilledButton.icon(
              onPressed: _isLoading
                  ? null
                  : (_trusted ? _scan : _trustThisDevice),
              icon: Icon(
                _trusted ? Icons.qr_code_scanner : Icons.phonelink_lock,
              ),
              label: Padding(
                padding: const EdgeInsets.symmetric(vertical: 14),
                child: Text(
                  _trusted
                      ? 'Aprovar login por QR Code'
                      : 'Tornar este o celular de confiança',
                ),
              ),
            ),
          const SizedBox(height: 12),
          OutlinedButton.icon(
            onPressed: () => Navigator.pushNamed(context, '/sessions'),
            icon: const Icon(Icons.devices),
            label: const Text('Dispositivos conectados'),
          ),
          OutlinedButton.icon(
            onPressed: () => Navigator.pushNamed(context, '/apps'),
            icon: const Icon(Icons.apps),
            label: const Text('Apps conectados'),
          ),
          OutlinedButton.icon(
            onPressed: () => Navigator.pushNamed(context, '/audit-logs'),
            icon: const Icon(Icons.history),
            label: const Text('Histórico de segurança'),
          ),
          const SizedBox(height: 40),
          Center(
            child: Semantics(
              button: true,
              label: 'Kill switch: desconectar todos os dispositivos',
              child: GestureDetector(
                onTap: _isLoading ? null : _revokeAll,
                child: Container(
                  width: 160,
                  height: 160,
                  decoration: BoxDecoration(
                    shape: BoxShape.circle,
                    gradient: LinearGradient(
                      colors: [Colors.red.shade900, Colors.red.shade600],
                      begin: Alignment.bottomLeft,
                      end: Alignment.topRight,
                    ),
                    boxShadow: [
                      BoxShadow(
                        color: Colors.red.withValues(alpha: 0.5),
                        blurRadius: 30,
                        spreadRadius: 5,
                      ),
                    ],
                  ),
                  child: Center(
                    child: _isLoading
                        ? const CircularProgressIndicator(color: Colors.white)
                        : const Icon(
                            Icons.power_settings_new,
                            size: 72,
                            color: Colors.white,
                          ),
                  ),
                ),
              ),
            ),
          ),
          const SizedBox(height: 32),
          Text(
            'KILL SWITCH',
            textAlign: TextAlign.center,
            style: GoogleFonts.jetBrainsMono(
              fontSize: 22,
              fontWeight: FontWeight.bold,
              color: Colors.redAccent,
            ),
          ),
          const Text(
            'Toque para desconectar todos os dispositivos e apps',
            textAlign: TextAlign.center,
          ),
        ],
      ),
    );
  }
}

class _PasswordDialog extends StatefulWidget {
  const _PasswordDialog();

  @override
  State<_PasswordDialog> createState() => _PasswordDialogState();
}

class _PasswordDialogState extends State<_PasswordDialog> {
  final _password = TextEditingController();

  @override
  void dispose() {
    _password.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('Celular de confiança'),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          const Text(
            'Só este aparelho poderá aprovar logins sem senha. Se já houver outro cadastrado, ele será substituído.',
          ),
          const SizedBox(height: 16),
          TextField(
            controller: _password,
            obscureText: true,
            autofocus: true,
            decoration: const InputDecoration(labelText: 'Confirme sua senha'),
            onSubmitted: (value) => Navigator.pop(context, value),
          ),
        ],
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('Cancelar'),
        ),
        FilledButton(
          onPressed: () => Navigator.pop(context, _password.text),
          child: const Text('Cadastrar'),
        ),
      ],
    );
  }
}
