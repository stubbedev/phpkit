<?php
namespace Nullablereceivers;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
/** @template TValue
 * @template TReason
 */
interface PI {}
/** @template TK of array-key
 * @template TValue
 * @template TReason */
class EP {
  /** @param iterable<TK, TValue|PI<TValue, TReason>> $it
   * @param array{f?: callable(TValue, TK): mixed, r?: callable(TReason, TK): mixed, c?: int} $cfg */
  public function __construct(iterable $it, array $cfg = []) { }
}
/** @template T
 * @param T|PI<T, int> $x
 * @return T */
function one($x) { return $x; }
/** @template T
 * @param PI<T, int> $x
 * @return T */
function two($x) { return $x; }
class U {
  public function d(?PI $raw, PI $r2, int|PI $r3): void {
    $o = ['f' => function ($x, $k) { show($x); show($k); }, 'r' => function ($x, $k) { show($x); show($k); }];
    $g = function () use ($raw) { yield 'a' => $raw; };
    new EP($g(), $o);
    $o = ['f' => function ($x, $k) { show($x); show($k); }, 'r' => function ($x, $k) { show($x); show($k); }];
    new EP([$r3], $o);
    show(one($raw));
    show(one($r2));
    show(one($r3));
    show(two($r2));
    show(new EP([$raw]));
    show(new EP([$r2]));
  }
}
