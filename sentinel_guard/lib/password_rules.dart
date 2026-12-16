/// Mesmas regras do servidor (backend/internal/security/validators.go).
final passwordRules = <String, bool Function(String)>{
  'Mínimo 8 caracteres': (p) => p.length >= 8,
  'Letra maiúscula': RegExp('[A-Z]').hasMatch,
  'Letra minúscula': RegExp('[a-z]').hasMatch,
  'Número': RegExp('[0-9]').hasMatch,
  'Símbolo (!@#)': RegExp(r'[^A-Za-z0-9\s]').hasMatch,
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
