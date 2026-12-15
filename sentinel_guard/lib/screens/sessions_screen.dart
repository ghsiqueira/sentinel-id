import 'package:flutter/material.dart';

import '../formatters.dart';
import '../models/session.dart';
import '../services/api_service.dart';
import '../widgets/common.dart';

class SessionsScreen extends StatelessWidget {
  const SessionsScreen({super.key});

  Future<List<Session>> _load() async {
    final response = await ApiService().dio.get('/users/sessions');
    return [for (final item in response.data) Session.fromJson(item)];
  }

  Future<void> _revoke(
    BuildContext context,
    Session session,
    Future<void> Function() reload,
  ) async {
    final confirmed = await confirm(
      context,
      title: 'Desconectar dispositivo',
      message: 'Encerrar a sessão em ${describeDevice(session.deviceInfo)}?',
      action: 'Desconectar',
    );
    if (!confirmed) return;
    try {
      await ApiService().dio.delete('/users/sessions/${session.id}');
      await reload();
    } catch (e) {
      if (context.mounted) showMessage(context, errorMessage(e), error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Dispositivos conectados')),
      body: AsyncList(
        load: _load,
        describeError: errorMessage,
        emptyText: 'Nenhuma sessão ativa.',
        itemBuilder: (session, reload) => Card(
          child: ListTile(
            leading: Icon(
              session.isCurrent ? Icons.smartphone : Icons.devices,
              color: session.isCurrent ? Colors.greenAccent : Colors.blue,
            ),
            title: Text(describeDevice(session.deviceInfo)),
            subtitle: Text(
              '${session.location} (${session.ipAddress})\n'
              'Último uso: ${formatDate(session.lastUsedAt)}',
            ),
            isThreeLine: true,
            trailing: session.isCurrent
                ? const Text(
                    'Este aparelho',
                    style: TextStyle(color: Colors.greenAccent),
                  )
                : IconButton(
                    tooltip: 'Desconectar',
                    icon: const Icon(
                      Icons.delete_outline,
                      color: Colors.redAccent,
                    ),
                    onPressed: () => _revoke(context, session, reload),
                  ),
          ),
        ),
      ),
    );
  }
}
