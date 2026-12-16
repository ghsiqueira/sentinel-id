import 'dart:convert';

import 'package:cryptography/cryptography.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import '../models/login_request.dart';

/// Par de chaves Ed25519 que identifica este aparelho. A chave privada fica no
/// armazenamento seguro do sistema e nunca é enviada.
class DeviceKey {
  DeviceKey._(this._keyPair, this.publicKey);

  static const _storage = FlutterSecureStorage();
  static final _algorithm = Ed25519();
  static Future<DeviceKey>? _loaded;

  final SimpleKeyPair _keyPair;
  final String publicKey;

  static Future<DeviceKey> load() => _loaded ??= _load();

  static Future<DeviceKey> _load() async {
    final stored = await _storage.read(key: 'device_key');
    if (stored != null) return fromSeed(base64Decode(stored));
    final seed = await (await _algorithm.newKeyPair()).extractPrivateKeyBytes();
    await _storage.write(key: 'device_key', value: base64Encode(seed));
    return fromSeed(seed);
  }

  static Future<DeviceKey> fromSeed(List<int> seed) async {
    final keyPair = await _algorithm.newKeyPairFromSeed(seed);
    final publicKey = await keyPair.extractPublicKey();
    return DeviceKey._(keyPair, base64Encode(publicKey.bytes));
  }

  Future<String> signApproval(LoginRequest request) =>
      _sign(request.approvalMessage);

  /// Precisa ser idêntica a services.PushTokenMessage, no backend.
  Future<String> signPushToken(String token) =>
      _sign('sentinel-push-token:v1:$token');

  Future<String> _sign(String message) async {
    final signature = await _algorithm.sign(
      utf8.encode(message),
      keyPair: _keyPair,
    );
    return base64Encode(signature.bytes);
  }
}
