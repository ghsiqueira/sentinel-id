import 'dart:async';
import 'dart:io';

import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import 'push.dart';

final GlobalKey<NavigatorState> navigatorKey = GlobalKey<NavigatorState>();

/// Definido na compilação: flutter run --dart-define=API_URL=http://192.168.0.10:8080/api
const _apiUrl = String.fromEnvironment('API_URL');

String get _baseUrl {
  if (_apiUrl.isNotEmpty) return _apiUrl;
  // 10.0.2.2 é o computador visto de dentro do emulador Android.
  return Platform.isAndroid
      ? 'http://10.0.2.2:8080/api'
      : 'http://localhost:8080/api';
}

/// Mensagem do servidor ou um texto genérico de conexão.
String errorMessage(Object error) {
  if (error is DioException) {
    final data = error.response?.data;
    if (data is Map && data['error'] is String) return data['error'];
    return 'Não foi possível conectar ao servidor.';
  }
  return 'Algo deu errado. Tente novamente.';
}

class ApiService {
  factory ApiService() => _instance;
  static final ApiService _instance = ApiService._();

  static const _storage = FlutterSecureStorage();
  final Dio dio = Dio(
    BaseOptions(
      baseUrl: _baseUrl,
      connectTimeout: const Duration(seconds: 10),
      // A hospedagem gratuita segura a requisição por cerca de 1 min ao acordar.
      receiveTimeout: const Duration(seconds: 90),
      headers: {
        'User-Agent': 'SentinelGuard/1.0 (${Platform.operatingSystem})',
      },
    ),
  );
  Future<String?>? _refreshing;

  ApiService._() {
    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (options, handler) async {
          final token = await _storage.read(key: 'access_token');
          if (token != null && !options.path.startsWith('/auth/')) {
            options.headers['Authorization'] = 'Bearer $token';
          }
          handler.next(options);
        },
        onError: _renewAndRetry,
      ),
    );
  }

  Future<void> _renewAndRetry(
    DioException error,
    ErrorInterceptorHandler handler,
  ) async {
    final request = error.requestOptions;
    if (error.response?.statusCode != 401 ||
        request.path.startsWith('/auth/') ||
        request.extra['retried'] == true) {
      return handler.next(error);
    }
    try {
      final current = await _storage.read(key: 'access_token');
      // O refresh token é de uso único: requisições simultâneas dividem a renovação.
      final token =
          current != null &&
              'Bearer $current' != request.headers['Authorization']
          ? current
          : await (_refreshing ??= _refresh().whenComplete(
              () => _refreshing = null,
            ));
      if (token == null) {
        await endSession();
        return handler.next(error);
      }
      request.extra['retried'] = true;
      handler.resolve(await dio.fetch(request));
    } on DioException catch (retryError) {
      handler.next(retryError);
    }
  }

  /// Devolve null só quando o servidor recusa; queda de rede não encerra a sessão.
  Future<String?> _refresh() async {
    final refreshToken = await _storage.read(key: 'refresh_token');
    if (refreshToken == null) return null;
    try {
      final response = await dio.post(
        '/auth/refresh',
        data: {'refresh_token': refreshToken},
      );
      await saveTokens(response.data);
      return response.data['access_token'];
    } on DioException catch (e) {
      if (e.response?.statusCode == 401) return null;
      rethrow;
    }
  }

  Future<bool> get hasSession async =>
      await _storage.read(key: 'refresh_token') != null;

  Future<void> saveTokens(Map<String, dynamic> tokens) async {
    await _storage.write(key: 'access_token', value: tokens['access_token']);
    await _storage.write(key: 'refresh_token', value: tokens['refresh_token']);
  }

  /// Apaga só os tokens: a chave do aparelho continua valendo no próximo login.
  Future<void> endSession() async {
    unawaited(Push.forget());
    await _storage.delete(key: 'access_token');
    await _storage.delete(key: 'refresh_token');
    navigatorKey.currentState?.pushNamedAndRemoveUntil('/login', (_) => false);
  }

  Future<void> logout() async {
    final refreshToken = await _storage.read(key: 'refresh_token');
    try {
      await dio.post('/auth/logout', data: {'refresh_token': refreshToken});
    } on DioException {
      // Sem rede, a sessão local é encerrada mesmo assim.
    }
    await endSession();
  }
}
