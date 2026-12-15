import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:sentinel_guard/formatters.dart';
import 'package:sentinel_guard/main.dart';

void main() {
  test('descreve o dispositivo pelo User-Agent', () {
    const webkit = 'AppleWebKit/537.36 (KHTML, like Gecko)';
    expect(
      describeDevice(
        'Mozilla/5.0 (Linux; Android 15) $webkit Chrome/140.0 Mobile Safari/537.36',
      ),
      'Chrome no Android',
    );
    expect(
      describeDevice(
        'Mozilla/5.0 (Windows NT 10.0) $webkit Chrome/140.0 Safari/537.36 Edg/140.0',
      ),
      'Edge no Windows',
    );
    expect(describeDevice('SentinelGuard/1.0 (android)'), 'App Sentinel Guard');
    expect(describeDevice(''), 'Dispositivo desconhecido');
  });

  testWidgets('sem sessão, abre no login', (tester) async {
    FlutterSecureStorage.setMockInitialValues({});
    await tester.pumpWidget(const SentinelApp(loggedIn: false));
    expect(find.text('E-mail'), findsOneWidget);
    expect(find.text('Senha'), findsOneWidget);
    expect(find.text('Entrar'), findsOneWidget);
  });
}
