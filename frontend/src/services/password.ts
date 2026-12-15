// Mesmas regras do servidor (internal/security/validators.go).
export const criteria: [string, (password: string) => boolean][] = [
  ['Mínimo 8 caracteres', (p) => p.length >= 8],
  ['Letra maiúscula', (p) => /[A-Z]/.test(p)],
  ['Letra minúscula', (p) => /[a-z]/.test(p)],
  ['Número', (p) => /[0-9]/.test(p)],
  ['Símbolo (!@#)', (p) => /[^A-Za-z0-9\s]/.test(p)],
];

export const isStrongPassword = (password: string) => criteria.every(([, test]) => test(password));
