<?php
namespace Callablekeys;
use function PHPStan\dumpType;
/** @param array<string> $s
 * @param array<int|string, int> $k
 * @param array<array-key, int> $kk
 * @param array<int> $kv
 * @param callable(string): bool $c */
function f(array $s, array $k, array $kk, array $kv, callable $c, mixed $m): void {
  var_dump(array_filter($s, 'strlen')); var_dump(array_filter($s, 'is_numeric')); var_dump(array_filter($s, 'trim')); var_dump(array_filter($s, 'is_int')); var_dump(array_filter($s, 'preg_match'));
  f($s, $s, $s, $s, 'strlen', 1);
  f($s, $s, $s, $s, 'ctype_digit', 1);
  var_dump(array_filter($k, fn (int $x) => true, ARRAY_FILTER_USE_KEY));
  var_dump(array_filter($kk, fn (int $x) => true, ARRAY_FILTER_USE_KEY));
  var_dump(array_filter($kv, fn (int $x) => true, ARRAY_FILTER_USE_KEY));
  var_dump(array_filter($k, fn (mixed $v, string $x) => true, ARRAY_FILTER_USE_BOTH));
  var_dump(array_find($kv, fn (mixed $v, string $x) => true));
  var_dump(array_map(fn (int $v) => 1, array_keys($kv)));
  var_dump(array_map(fn (int $v) => 1, array_keys($k)));
  usort($s, 'strcmp'); usort($s, 'strlen'); uasort($k, 'max');
}
/** @param string|array<string> $u */
function g($u, ?\ReflectionType $t): void {
  var_dump(array_map(fn (string $x) => 1, (array) $u));
  $ts = $t instanceof \ReflectionUnionType ? $t->getTypes() : [$t];
  var_dump(array_map(fn (\ReflectionType $x) => 1, $ts));
}
/** @param callable(array-key): bool $a
 * @param callable(int|string): bool $b */
function h(callable $a, callable $b): void { h(fn (int $x) => true, fn (int $x) => true); h(fn (bool $x) => true, fn (string $x) => true); usort($_GET, 'min'); }
