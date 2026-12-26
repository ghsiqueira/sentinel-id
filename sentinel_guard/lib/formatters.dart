/// Nome legível a partir do User-Agent. A ordem importa: Edge e Opera também
/// dizem "Chrome", e Android também diz "Linux".
String describeDevice(String userAgent) {
  if (userAgent.startsWith('SentinelGuard/') || userAgent.startsWith('Dart/')) {
    return 'App Sentinel Guard';
  }
  String? first(Map<String, String> options) {
    for (final option in options.entries) {
      if (RegExp(option.key).hasMatch(userAgent)) return option.value;
    }
    return null;
  }

  final browser = first({
    'Edg': 'Edge',
    'OPR/': 'Opera',
    'Firefox|FxiOS': 'Firefox',
    'Chrome|CriOS': 'Chrome',
    'Safari': 'Safari',
  });
  final system = first({
    'Android': 'Android',
    'iPhone|iPad': 'iOS',
    'Windows': 'Windows',
    'Macintosh': 'macOS',
    'Linux': 'Linux',
  });
  if (browser != null && system != null) return '$browser no $system';
  return browser ?? system ?? 'Dispositivo desconhecido';
}

String formatDate(DateTime date) {
  String two(int n) => n.toString().padLeft(2, '0');
  return '${two(date.day)}/${two(date.month)}/${date.year} ${two(date.hour)}:${two(date.minute)}';
}

const _actions = {
  'REGISTERED': 'Conta criada',
  'LOGIN_SUCCESS': 'Login com senha',
  'LOGIN_MFA_SUCCESS': 'Login com senha e segundo fator',
  'LOGIN_QR_SUCCESS': 'Login por QR Code',
  'LOGIN_PROMPT_SUCCESS': 'Login aprovado pelo celular',
  'LOGIN_FAILED': 'Senha incorreta',
  'MFA_FAILED': 'Segundo fator incorreto',
  'LOGIN_APPROVED': 'Login liberado no celular',
  'LOGIN_REJECTED': 'Login negado no celular',
  'LOGIN_APPROVAL_FAILED': 'Aprovação recusada: aparelho não confiável',
  'REFRESH_TOKEN_REUSED': 'Token copiado detectado: sessão derrubada',
  'RECOVERY_CODE_USED': 'Código de recuperação usado',
  'LOGOUT': 'Saída da conta',
  'SESSION_REVOKED': 'Dispositivo desconectado',
  'KILL_SWITCH_ACTIVATED': 'Todos os dispositivos desconectados',
  'PASSWORD_RESET_REQUESTED': 'Recuperação de senha pedida',
  'PASSWORD_RESET': 'Senha redefinida',
  'TRUSTED_DEVICE_SET': 'Celular de confiança cadastrado',
  'TRUSTED_DEVICE_REMOVED': 'Celular de confiança removido',
  'MFA_ENABLED': 'Verificação em duas etapas ativada',
  'MFA_DISABLED': 'Verificação em duas etapas desativada',
  'APP_CREATED': 'Aplicação criada',
  'APP_DELETED': 'Aplicação excluída',
  'APP_SECRET_ROTATED': 'Segredo de aplicação trocado',
  'APP_AUTHORIZED': 'Acesso concedido a uma aplicação',
  'APP_DISCONNECTED': 'App desconectado',
};

String describeAction(String action) => _actions[action] ?? action;

bool isAlertAction(String action) =>
    RegExp('FAILED|REJECTED|REUSED|KILL_SWITCH|DISABLED').hasMatch(action);
