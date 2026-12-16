import 'dart:io';

import 'package:firebase_core/firebase_core.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter/foundation.dart';

import 'api_service.dart';
import 'device_key.dart';

/// Avisos de pedido de login com o app fechado. O toque só abre o app: quem
/// mostra e confere o pedido é a tela principal.
class Push {
  static const _options = FirebaseOptions(
    apiKey: String.fromEnvironment('FIREBASE_API_KEY'),
    appId: String.fromEnvironment('FIREBASE_APP_ID'),
    messagingSenderId: String.fromEnvironment('FIREBASE_SENDER_ID'),
    projectId: String.fromEnvironment('FIREBASE_PROJECT_ID'),
  );

  /// Sem as definições do Firebase na compilação, o app funciona sem avisos.
  static bool get _available => Platform.isAndroid && _options.appId.isNotEmpty;

  static Future<FirebaseMessaging>? _ready;

  static Future<FirebaseMessaging> _messaging() => _ready ??= () async {
    await Firebase.initializeApp(options: _options);
    return FirebaseMessaging.instance;
  }();

  /// Registra este celular no servidor. Nunca falha: aviso é conveniência.
  static Future<void> register() async {
    if (!_available) return;
    try {
      final messaging = await _messaging();
      await messaging.requestPermission();
      // register()/onRegistered trocam o token por outro identificador (FID), que o
      // servidor ainda não usa.
      // ignore: deprecated_member_use
      final token = await messaging.getToken();
      if (token == null) return;
      final key = await DeviceKey.load();
      await ApiService().dio.put(
        '/users/trusted-device/push-token',
        data: {'token': token, 'signature': await key.signPushToken(token)},
      );
    } catch (e) {
      debugPrint('Avisos não registrados: $e');
    }
  }

  /// Invalida o token, para a conta que saiu não avisar mais este celular.
  static Future<void> forget() async {
    if (!_available) return;
    try {
      // ignore: deprecated_member_use
      await (await _messaging()).deleteToken();
    } catch (e) {
      debugPrint('Token de avisos não apagado: $e');
    }
  }
}
