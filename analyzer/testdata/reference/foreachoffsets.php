<?php
namespace Foreachoffsets;
use function PHPStan\dumpType;
/** @param array<string, string|false> $e
 * @param array{string, string} $m
 * @param array<string, int> $x
 */
function f(array $e, array $m, array $x, \ArrayObject $o, int $i): void {
  if (false === $e[$m[1]]) { return; }
  dumpType($e[$m[1]]);
  $m = ['a', 'b'];
  dumpType($e[$m[1]]);
}
/** @param array<string, string|false> $e
 * @param array{string, string} $m */
function g(array $e, array $m): void {
  if (false === $e[$m[1]]) { return; }
  $m[0] = 'x';
  dumpType($e[$m[1]]);
}
/** @param array<string, string|false> $e
 * @param array{string, string} $m */
function g2(array $e, array $m): void {
  if (false === $e[$m[1]]) { return; }
  $m[1] = 'x';
  dumpType($e[$m[1]]);
}
class K { public string $k = ''; public function n(): string { return ''; }
  /** @param array<string, string|false> $e */
  function h(array $e): void {
    if (false === $e[$this->k]) { return; }
    dumpType($e[$this->k]);
    $this->k = 'b';
    dumpType($e[$this->k]);
  }
  /** @param array<string, string|false> $e */
  function i(array $e): void {
    if (false === $e[$this->n()]) { return; }
    dumpType($e[$this->n()]);
    if (false === $e[strtolower($this->k)]) { return; }
    dumpType($e[strtolower($this->k)]);
    if (false === $e['a'.$this->k]) { return; }
    dumpType($e['a'.$this->k]);
    if (false === $e[(string) $this->k]) { return; }
    dumpType($e[(string) $this->k]);
  }
}
