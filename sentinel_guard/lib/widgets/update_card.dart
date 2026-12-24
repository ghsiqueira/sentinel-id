import 'dart:io';

import 'package:crypto/crypto.dart';
import 'package:flutter/material.dart';
import 'package:open_filex/open_filex.dart';
import 'package:package_info_plus/package_info_plus.dart';
import 'package:path_provider/path_provider.dart';

import '../services/api_service.dart';

/// "Tem versão nova": baixa do Sentinel, confere e entrega para o Android instalar por cima. Sem cabo.
class UpdateCard extends StatefulWidget {
  const UpdateCard({super.key});

  @override
  State<UpdateCard> createState() => _UpdateCardState();
}

class _UpdateCardState extends State<UpdateCard> {
  final _api = ApiService();
  Map<String, dynamic>? _release;
  double? _done; // nulo = parado
  String? _problem;

  @override
  void initState() {
    super.initState();
    _check();
  }

  Future<void> _check() async {
    try {
      final info = await PackageInfo.fromPlatform();
      final r = await _api.dio.get('/guard/latest');
      final release = r.data is Map ? Map<String, dynamic>.from(r.data) : null;
      if (release != null &&
          (release['code'] as int) > (int.tryParse(info.buildNumber) ?? 0) &&
          mounted) {
        setState(() => _release = release);
      }
    } catch (_) {
      // Sem conexão: tenta na próxima vez que abrir.
    }
  }

  Future<void> _update() async {
    final release = _release!;
    setState(() {
      _done = 0;
      _problem = null;
    });
    try {
      final file = File(
        '${(await getTemporaryDirectory()).path}/sentinel-guard-${release['code']}.apk',
      );
      Future<bool> good() async =>
          await file.exists() &&
          (await sha256.bind(file.openRead()).first).toString() ==
              release['sha256'];
      // Se já baixou e a pessoa desistiu na hora de instalar, não baixa de novo.
      if (!await good()) {
        for (final old in file.parent.listSync().whereType<File>()) {
          if (old.path.endsWith('.apk')) old.deleteSync();
        }
        await _api.dio.download(
          '/guard/${release['code']}/apk',
          file.path,
          onReceiveProgress: (n, _) {
            if (mounted) {
              setState(
                () => _done = (n / release['size']).clamp(0, 1).toDouble(),
              );
            }
          },
        );
        if (!await good()) {
          await file.delete();
          throw const FormatException();
        }
      }
      final opened = await OpenFilex.open(
        file.path,
        type: 'application/vnd.android.package-archive',
      );
      if (opened.type != ResultType.done) {
        _problem = 'Permita que o Sentinel Guard instale apps e toque de novo.';
      }
    } catch (_) {
      _problem = 'Não consegui baixar agora. Tente de novo em instantes.';
    }
    if (mounted) setState(() => _done = null);
  }

  @override
  Widget build(BuildContext context) {
    final release = _release;
    if (release == null) return const SizedBox.shrink();
    final notes = '${release['notes'] ?? ''}';
    return Padding(
      padding: const EdgeInsets.only(bottom: 16),
      child: Card(
        child: Padding(
          padding: const EdgeInsets.fromLTRB(4, 6, 16, 16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              ListTile(
                leading: const Icon(
                  Icons.system_update,
                  color: Colors.greenAccent,
                ),
                title: Text('Tem versão nova (${release['version']})'),
                subtitle: Text(
                  _problem ??
                      (notes.isEmpty
                          ? 'Seu celular de confiança continua o mesmo.'
                          : notes),
                  style: TextStyle(
                    color: _problem == null
                        ? Colors.white70
                        : Colors.amberAccent,
                  ),
                ),
              ),
              Padding(
                padding: const EdgeInsets.only(left: 12),
                child: _done != null
                    ? Column(
                        children: [
                          LinearProgressIndicator(value: _done, minHeight: 8),
                          const SizedBox(height: 8),
                          Text(
                            'Baixando… ${(_done! * 100).round()}%',
                            style: const TextStyle(color: Colors.white70),
                          ),
                        ],
                      )
                    : FilledButton(
                        onPressed: _update,
                        child: const Text('Atualizar'),
                      ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
