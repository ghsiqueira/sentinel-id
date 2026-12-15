import 'package:flutter_test/flutter_test.dart';
import 'package:sentinel_guard/models/login_request.dart';
import 'package:sentinel_guard/services/device_key.dart';

void main() {
  test('assina exatamente o que o backend verifica', () async {
    // Vetor compartilhado com backend/internal/services/vector_test.go.
    final key = await DeviceKey.fromSeed(List.filled(32, 7));
    final request = LoginRequest.fromJson({
      'request_id': '00000000-0000-4000-8000-000000000001',
      'challenge': 'desafio',
      'device_info': '',
      'ip_address': '',
      'location': '',
    });
    expect(
      await key.signApproval(request),
      'eAOnj/fUEDBhRQDafBEJL7iOeyCp/6PynLdAWPfybIpF91vfLiIeyLkeksMkhiC9xCODlo1eMfIL0g5ZoXinAQ==',
    );
  });
}
