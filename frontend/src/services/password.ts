// Mesmas regras do servidor (internal/security/validators.go): letra com acento é letra, não símbolo.
export const criteria: [string, (password: string) => boolean][] = [
  ['Mínimo 8 caracteres', (p) => p.length >= 8],
  ['Letra maiúscula', (p) => /\p{Lu}/u.test(p)],
  ['Letra minúscula', (p) => /\p{Ll}/u.test(p)],
  ['Número', (p) => /\p{N}/u.test(p)],
  ['Símbolo (!@#)', (p) => /[\p{P}\p{S}]/u.test(p)],
];

export const isStrongPassword = (password: string) => criteria.every(([, test]) => test(password));
