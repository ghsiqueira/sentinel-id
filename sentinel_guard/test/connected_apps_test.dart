import 'dart:convert';
import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:sentinel_guard/screens/connected_apps_screen.dart';
import 'package:sentinel_guard/services/api_service.dart';

class _Server implements HttpClientAdapter {
  bool offline = false;
  final deleted = <String>[];
  final apps = [
    for (final (id, name, connected) in [
      ('a', 'ComicVault', true),
      ('b', 'Cofrin', true),
      ('c', 'Antigo', false),
    ])
      {
        'app_id': id,
        'app': name,
        'url': 'https://$id.test',
        'user_agent': '',
        'last_at': '2026-12-20T10:00:00Z',
        'connected': connected,
      },
  ];

  @override
  Future<ResponseBody> fetch(
    RequestOptions options,
    Stream<Uint8List>? requestStream,
    Future<void>? cancelFuture,
  ) async {
    ResponseBody json(int status, Object data) => ResponseBody.fromString(
      jsonEncode(data),
      status,
      headers: {
        'content-type': ['application/json'],
      },
    );
    if (options.method == 'GET') return json(200, apps);
    if (offline) return json(502, {'error': 'O app não respondeu.'});
    deleted.add(options.path);
    apps.removeWhere((app) => options.path.endsWith('/${app['app_id']}'));
    return ResponseBody.fromString('', 204);
  }

  @override
  void close({bool force = false}) {}
}

void main() {
  testWidgets('lista os apps conectados e desconecta', (tester) async {
    FlutterSecureStorage.setMockInitialValues({});
    final server = _Server();
    ApiService().dio.httpClientAdapter = server;
    await tester.pumpWidget(const MaterialApp(home: ConnectedAppsScreen()));
    await tester.pumpAndSettle();
    expect(find.text('ComicVault'), findsOneWidget);
    expect(find.text('a.test'), findsOneWidget);
    expect(find.text('Antigo'), findsNothing);

    Future<void> disconnectFirst() async {
      await tester.tap(find.text('Desconectar').first);
      await tester.pumpAndSettle();
      await tester.tap(find.text('Desconectar').last);
      await tester.pumpAndSettle();
    }

    server.offline = true;
    await disconnectFirst();
    expect(find.text('O app não respondeu.'), findsOneWidget);
    expect(find.text('ComicVault'), findsOneWidget);

    server.offline = false;
    await disconnectFirst();
    expect(server.deleted, ['/users/apps/a']);
    expect(find.text('ComicVault'), findsNothing);
    expect(find.text('Cofrin'), findsOneWidget);
  });
}
