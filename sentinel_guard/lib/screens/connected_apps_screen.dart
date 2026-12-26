import 'package:flutter/material.dart';

import '../formatters.dart';
import '../models/connected_app.dart';
import '../services/api_service.dart';
import '../widgets/common.dart';

/// Os sites e apps em que a pessoa entrou com o Sentinel ID.
class ConnectedAppsScreen extends StatelessWidget {
  const ConnectedAppsScreen({super.key});

  Future<List<ConnectedApp>> _load() async {
    final response = await ApiService().dio.get('/users/apps');
    return [
      for (final item in response.data)
        if (item['connected'] == true) ConnectedApp.fromJson(item),
    ];
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Apps conectados')),
      body: AsyncList(
        load: _load,
        describeError: errorMessage,
        emptyText:
            'Nenhum app conectado. Os sites e apps em que você entrar com o Sentinel ID aparecem aqui.',
        itemBuilder: (app, reload) =>
            _AppCard(key: ValueKey(app.id), app: app, reload: reload),
      ),
    );
  }
}

class _AppCard extends StatefulWidget {
  const _AppCard({super.key, required this.app, required this.reload});

  final ConnectedApp app;
  final Future<void> Function() reload;

  @override
  State<_AppCard> createState() => _AppCardState();
}

class _AppCardState extends State<_AppCard> {
  bool _leaving = false;

  Future<void> _disconnect() async {
    final name = widget.app.name;
    final confirmed = await confirm(
      context,
      title: 'Desconectar do $name',
      message:
          'Você sai dele em todos os aparelhos. Para voltar, é só entrar de novo.',
      action: 'Desconectar',
    );
    if (!confirmed || !mounted) return;
    setState(() => _leaving = true);
    try {
      await ApiService().dio.delete('/users/apps/${widget.app.id}');
      if (mounted) showMessage(context, 'Você saiu do $name.');
      await widget.reload();
    } catch (e) {
      if (mounted) showMessage(context, errorMessage(e), error: true);
    } finally {
      if (mounted) setState(() => _leaving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final app = widget.app;
    final faded = Theme.of(context).colorScheme.onSurfaceVariant;
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(app.name, style: Theme.of(context).textTheme.titleMedium),
            SelectableText(
              app.host,
              style: const TextStyle(color: Colors.lightBlueAccent),
            ),
            const SizedBox(height: 8),
            Text(
              'Último login: ${formatDate(app.lastLogin)}\n'
              '${describeDevice(app.userAgent)}',
              style: TextStyle(color: faded),
            ),
            const SizedBox(height: 8),
            if (_leaving)
              Row(
                children: [
                  const SizedBox.square(
                    dimension: 18,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Text(
                      'Avisando o app. Pode levar até um minuto.',
                      style: TextStyle(color: faded),
                    ),
                  ),
                ],
              )
            else
              Align(
                alignment: Alignment.centerRight,
                child: TextButton.icon(
                  onPressed: _disconnect,
                  icon: const Icon(Icons.link_off),
                  label: const Text('Desconectar'),
                  style: TextButton.styleFrom(
                    foregroundColor: Colors.redAccent,
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}
