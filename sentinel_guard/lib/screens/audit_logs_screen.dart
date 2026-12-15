import 'package:flutter/material.dart';

import '../formatters.dart';
import '../services/api_service.dart';
import '../widgets/common.dart';

class AuditLogsScreen extends StatelessWidget {
  const AuditLogsScreen({super.key});

  Future<List<Map<String, dynamic>>> _load() async {
    final response = await ApiService().dio.get('/users/audit-logs');
    return (response.data as List).cast<Map<String, dynamic>>();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Histórico de segurança')),
      body: AsyncList(
        load: _load,
        describeError: errorMessage,
        emptyText: 'Nenhum registro encontrado.',
        itemBuilder: (log, _) {
          final alert = isAlertAction(log['action']);
          return Card(
            child: ListTile(
              leading: Icon(
                alert
                    ? Icons.warning_amber_rounded
                    : Icons.verified_user_outlined,
                color: alert ? Colors.redAccent : Colors.greenAccent,
              ),
              title: Text(describeAction(log['action'])),
              subtitle: Text(
                '${describeDevice(log['user_agent'])} · ${log['ip_address']}\n'
                '${formatDate(DateTime.parse(log['created_at']).toLocal())}',
              ),
              isThreeLine: true,
            ),
          );
        },
      ),
    );
  }
}
