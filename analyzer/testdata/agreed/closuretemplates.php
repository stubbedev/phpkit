<?php
namespace Agreed\Closuretemplates;
/** @phpstan-type A = array<string, int> with text
 * @psalm-type B = array<string, int> with text
 * @phpstan-type C array{a: int}
 * @phpstan-type D =
 * @phpstan-type E */
class P { /** @param A $a
  * @param B $b
  * @param C $c
  * @param D $d
  * @param E $e */ function f($a, $b, $c, $d, $e): void { \Agreed\shown($a); \Agreed\shown($b); \Agreed\shown($c); \Agreed\shown($d); \Agreed\shown($e); } }
/** @phpstan-import-type A from P
 * @phpstan-import-type B from P
 * @phpstan-import-type D from P */
class Q { /** @param A $a
 * @param B $b
 * @param D $d */ function f($a, $b, $d): void { \Agreed\shown($a); \Agreed\shown($b); \Agreed\shown($d); } }
class R {
 function gg(P $context): array { $a = 1; /** @var array<string, int> $context->thing */
 $context->thing = []; $old = clone $context;  $y = $context->foo;  $context->foo = [];   return array_merge($y, $context->foo); }
 function h(string $src): void { if (preg_match_all('/a(b)?/', $src, $m, PREG_OFFSET_CAPTURE) === false) { return; }
  /** @var list<array{0: string, 1: int}> $r */
  $r = $m[0]; \Agreed\shown($r); \Agreed\shown($m[0]); \Agreed\shown($m);
  /** @var array<array{string, int}> $r2 */
  $r2 = $m[0]; }
}
