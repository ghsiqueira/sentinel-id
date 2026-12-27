import 'package:flutter/material.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:sentinel_guard/formatters.dart';
import 'package:sentinel_guard/main.dart';
import 'package:sentinel_guard/password_rules.dart';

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

  test('formata o CPF durante a digitação', () {
    expect(formatCpf('5299'), '529.9');
    expect(formatCpf('529.982.247-2'), '529.982.247-2');
    expect(formatCpf('52998224725999'), '529.982.247-25');
    expect(formatCpf('abc'), '');
  });

  test('senha com acento: a mesma resposta do servidor', () {
    expect(isStrongPassword('Ébano@123'), isTrue);
    expect(isStrongPassword('Coração@2026'), isTrue);
    expect(isStrongPassword('Coração2026'), isFalse);
  });

  testWidgets('cadastro só libera o botão com tudo preenchido', (tester) async {
    tester.view.physicalSize = const Size(1080, 2340);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    FlutterSecureStorage.setMockInitialValues({});
    await tester.pumpWidget(const SentinelApp(loggedIn: false));
    await tester.ensureVisible(find.textContaining('Cadastre-se'));
    await tester.tap(find.textContaining('Cadastre-se'));
    await tester.pumpAndSettle();

    bool enabled() =>
        tester.widget<FilledButton>(find.byType(FilledButton)).onPressed !=
        null;
    Future<void> fill(String label, String text) async {
      await tester.enterText(find.widgetWithText(TextField, label), text);
      await tester.pump();
    }

    await fill('Nome completo', 'Pessoa Teste');
    await fill('CPF', '52998224725');
    await fill('E-mail', 'a@test.com');
    await fill('Senha', 'fraca');
    expect(find.text('529.982.247-25'), findsOneWidget);
    expect(enabled(), isFalse);
    await fill('Senha', 'Senha@123');
    expect(enabled(), isTrue);
  });
}
