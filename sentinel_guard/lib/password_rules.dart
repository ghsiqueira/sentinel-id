/// Mesmas regras do servidor (backend/internal/security/validators.go):
/// letra com acento é letra, não símbolo.
final passwordRules = <String, bool Function(String)>{
  'Mínimo 8 caracteres': (p) => p.length >= 8,
  'Letra maiúscula': RegExp(r'\p{Lu}', unicode: true).hasMatch,
  'Letra minúscula': RegExp(r'\p{Ll}', unicode: true).hasMatch,
  'Número': RegExp(r'\p{N}', unicode: true).hasMatch,
  'Símbolo (!@#)': RegExp(r'[\p{P}\p{S}]', unicode: true).hasMatch,
};

bool isStrongPassword(String password) =>
    passwordRules.values.every((rule) => rule(password));

/// 52998224725 -> 529.982.247-25, também enquanto a pessoa digita.
String formatCpf(String value) {
  final digits = value.replaceAll(RegExp(r'\D'), '');
  final out = StringBuffer();
  for (var i = 0; i < digits.length && i < 11; i++) {
    if (i == 3 || i == 6) out.write('.');
    if (i == 9) out.write('-');
    out.write(digits[i]);
  }
  return out.toString();
}
