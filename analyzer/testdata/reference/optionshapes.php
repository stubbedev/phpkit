<?php
namespace Optionshapes;
/** @param array{a?: int, b?: string} $o */
function opt(array $o): void {}
/** @param array{a: int, b?: string} $o */
function req(array $o): void {}
/** @param array{a: int, b: int} $o */
function two(array $o): void {}
/** @param array{int, string} $o */
function lst(array $o): void {}
/** @param array<string, int> $si
 * @param array<string, mixed> $sm
 * @param array<int, int> $ii
 * @param array<int> $any
 * @param array{a: int, c: int} $extra
 * @param array{c: int} $other
 * @param array{b: int, a: int} $order
 * @param list<int> $li
 * @param non-empty-array<string, int> $ne
 * @param array<string, object> $so
 * @param array{a: int, ...} $un
 * @param list<int|string> $lis */
function calls(array $si, array $sm, array $ii, array $any, array $extra, array $other, array $order, array $li, array $ne, array $so, array $un, array $lis, array $m): void {
  opt($si);
  opt($sm);
  opt($ii);
  opt($any);
  opt($extra);
  opt($other);
  opt($order);
  opt($li);
  opt($ne);
  opt($so);
  opt($un);
  opt($m);
  opt([]);
  opt(['z' => 1]);
  req($si);
  req($sm);
  req($ii);
  req($any);
  req($extra);
  req($other);
  req($order);
  req($so);
  req($un);
  req($m);
  req(['z' => 1, 'a' => 1]);
  two($order);
  two($si);
  two($un);
  lst($lis);
  lst($li);
  lst($m);
}
class P { /** @var array{a?: int} */ public array $p = [];
  /** @param array<string, int> $a
   * @return array{a?: int} */ function r(array $a): array { $this->p = $a; return $a; }
  /** @param array{a: int, z: int} $a
   * @return array{a: int} */ function r2(array $a): array { return $a; } }
