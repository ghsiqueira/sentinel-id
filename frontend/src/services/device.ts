export interface Device {
  name: string;
  mobile: boolean;
}

const first = (ua: string, options: [RegExp, string][]) => options.find(([pattern]) => pattern.test(ua))?.[1];

/** Nome legível a partir do User-Agent. A ordem importa: Edge e Opera também dizem "Chrome". */
export function describeDevice(ua: string): Device {
  if (/^(Dart|SentinelGuard)\//.test(ua)) return { name: 'App Sentinel Guard', mobile: true };
  const browser = first(ua, [
    [/Edg/, 'Edge'], [/OPR\//, 'Opera'], [/Firefox|FxiOS/, 'Firefox'], [/Chrome|CriOS/, 'Chrome'], [/Safari/, 'Safari'],
  ]);
  const system = first(ua, [
    [/Android/, 'Android'], [/iPhone|iPad/, 'iOS'], [/Windows/, 'Windows'], [/Macintosh/, 'macOS'], [/Linux/, 'Linux'],
  ]);
  const name = browser && system ? `${browser} no ${system}` : browser ?? system ?? 'Dispositivo desconhecido';
  return { name, mobile: system === 'Android' || system === 'iOS' };
}
