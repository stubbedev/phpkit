<?php
namespace Constantkeys;
use function PHPStan\dumpType;
final class K { const OPTS = ['a' => 1, 'b' => 2];
/** @var array<string, int> */ public array $gen = [];
/** @var list<int> */ public array $list = [];
/** @var array{x: 1, y?: 2} */ public array $sh = ['x' => 1];
/** @param array<int, string> $arr */
function f($m, string $s, int|string $is, array $plain, array $arr, mixed $e, ?string $ns): void {
  if (isset(self::OPTS[$m])) { dumpType($m); }
  if (isset(self::OPTS[$s])) { dumpType($s); }
  if (isset(self::OPTS[$is])) { dumpType($is); }
  if (isset(self::OPTS[$ns])) { dumpType($ns); }
  if (isset($this->gen[$m])) { dumpType($m); }
  if (isset($this->gen[$is])) { dumpType($is); }
  if (isset($this->list[$m])) { dumpType($m); }
  if (isset($this->list[$is])) { dumpType($is); }
  if (isset($this->sh[$m])) { dumpType($m); }
  if (isset($plain[$m])) { dumpType($m); }
  if (isset($plain[$ns])) { dumpType($ns); }
  if (isset($arr[$m])) { dumpType($m); }
  if (isset($arr[$s])) { dumpType($s); }
  if (isset($arr[$e])) { dumpType($e); }
  if (isset($arr[$e][$s])) { dumpType($e); }
  if (isset($arr[$e], $m)) { dumpType($e); }
  if (!isset($arr[$e])) { dumpType($e); }
  if (!empty($arr[$m])) { dumpType($m); }
  if (null !== ($arr[$m] ?? null)) { dumpType($m); }
}
function g($m, array $a, $n, array $er): void {
  if (array_key_exists($m ?? '', $a)) { dumpType($m ?? ''); dumpType($m); }
  if (array_key_exists($n, $a)) { dumpType($n); }
  if (array_key_exists($n, self::OPTS)) { dumpType($n); }
  dumpType($er['t'] &= 5); dumpType($er['t']); dumpType($m & 5); dumpType($m & $n); dumpType($m | 5); dumpType($m ^ 5); dumpType($m << 5); dumpType(5 & $m);
}
}
final class K2 { const ONE = [0 => 'a', 1 => 'b', '' => 'c'];
function f($m, string $s, int|string|null|bool $is, float $f, array $list): void {
  if (isset(self::ONE[$m])) { dumpType($m); }
  if (isset(self::ONE[$s])) { dumpType($s); }
  if (isset(self::ONE[$is])) { dumpType($is); }
  if (isset(self::ONE[$f])) { dumpType($f); }
  if (isset([1, 2][$m])) { dumpType($m); }
  if (isset(self::ONE[$m][0])) { dumpType($m); }
  if (array_key_exists($m, self::ONE)) { dumpType($m); }
  if (array_key_exists($s, self::ONE)) { dumpType($s); }
  if (array_key_exists($is, self::ONE)) { dumpType($is); }
  if (array_key_exists($is, $list)) { dumpType($is); }
}}
