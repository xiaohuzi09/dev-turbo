/**
 * 密码生成与强度评估（工具页与密钥对话框共用）
 * 随机源使用 crypto.getRandomValues + 拒绝采样，保证无取模偏差
 */

export interface PasswordOptions {
  length: number;
  lowercase: boolean;
  uppercase: boolean;
  numbers: boolean;
  symbols: boolean;
  excludeAmbiguous: boolean;
}

export const DEFAULT_PASSWORD_OPTIONS: PasswordOptions = {
  length: 16,
  lowercase: true,
  uppercase: true,
  numbers: true,
  symbols: true,
  excludeAmbiguous: false,
};

// 易混淆字符：0O 1lI 及形近符号
const AMBIGUOUS_CHARS = new Set("0O1lI|`'\";:,.{}[]()/\\");

const LOWER = "abcdefghijklmnopqrstuvwxyz";
const UPPER = "ABCDEFGHIJKLMNOPQRSTUVWXYZ";
const DIGITS = "0123456789";
const SYMBOLS = "!@#$%^&*-_=+?~";

/** 按选项构建字符组（每类一组，保证至少各出一位） */
export function buildCharClasses(options: PasswordOptions): string[][] {
  const filter = (chars: string) =>
    options.excludeAmbiguous
      ? chars
          .split("")
          .filter((c) => !AMBIGUOUS_CHARS.has(c))
          .join("")
      : chars;

  const classes: string[][] = [];
  const add = (chars: string) => {
    const filtered = filter(chars);
    if (filtered) classes.push(filtered.split(""));
  };

  if (options.lowercase) add(LOWER);
  if (options.uppercase) add(UPPER);
  if (options.numbers) add(DIGITS);
  if (options.symbols) add(SYMBOLS);
  return classes;
}

/** 合并字符池大小（用于熵评估） */
export function poolSize(options: PasswordOptions): number {
  return buildCharClasses(options).reduce((sum, cls) => sum + cls.length, 0);
}

/** 无偏差随机整数 [0, max) */
const randomIndex = (max: number): number => {
  const limit = Math.floor(256 / max) * max;
  for (;;) {
    const byte = crypto.getRandomValues(new Uint8Array(1))[0];
    if (byte < limit) return byte % max;
  }
};

const pick = (chars: string[]): string => chars[randomIndex(chars.length)];

/** 生成随机密码：每类至少一位，再补满并洗牌 */
export function generatePassword(options: PasswordOptions): string {
  const classes = buildCharClasses(options);
  if (classes.length === 0) {
    throw new Error("请至少选择一种字符类型");
  }

  const length = Math.min(Math.max(options.length, classes.length), 128);
  const result: string[] = classes.map((cls) => pick(cls));

  const pool = classes.flat();
  while (result.length < length) {
    result.push(pick(pool));
  }

  // Fisher-Yates 洗牌（避免各类字符位置固定）
  for (let i = result.length - 1; i > 0; i--) {
    const j = randomIndex(i + 1);
    [result[i], result[j]] = [result[j], result[i]];
  }

  return result.join("");
}

export interface PasswordStrength {
  bits: number;
  level: 0 | 1 | 2 | 3;
  label: string;
  color: string;
}

/** 基于字符池熵的强度评估 */
export function estimateStrength(
  length: number,
  pool: number
): PasswordStrength {
  const bits = length > 0 && pool > 1 ? Math.round(length * Math.log2(pool)) : 0;

  if (bits < 28) return { bits, level: 0, label: "弱", color: "#ef4444" };
  if (bits < 36) return { bits, level: 1, label: "一般", color: "#f59e0b" };
  if (bits < 60) return { bits, level: 2, label: "强", color: "#3b82f6" };
  return { bits, level: 3, label: "极强", color: "#10b981" };
}
