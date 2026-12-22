<?php
namespace Magicreceivers;
use function PHPStan\dumpType;
class R { public function __get(string $n): mixed { return 1; } public function __call(string $n, array $a): mixed { return 1; } }
class Q extends R { function t(): string { return ''; } }
class P { }
class PQ extends P { function t(): string { return ''; } }
/**
 * @template TValue
 * @template TReturn
 * @template TDefault
 *
 * @param  TValue  $value
 * @param  callable(TValue): TReturn  $callback
 * @param  TDefault|callable(TValue): TDefault  $default
 * @return ($value is empty ? TDefault : TReturn)
 */
function transform($value, callable $callback, $default = null) { throw new \Exception; }
/** @template T
 *  @param T $v
 *  @return T */
function id($v) { return $v; }
function run(R|Q $r, P|PQ $p, P $o, R $rr): void {
  dumpType($r->t()); dumpType($p->t());
  id([$r->t()]);
  id([$p->t()]);
  id([$o->t()]);
  id([$rr->t()]);
  transform([$p->t(), $p->t()], function ($u) { return [1]; });
  transform([$o->t(), $o->t()], function ($u): array { return [1]; });
  transform([$o->t(), $o->t()], function ($u): array { return ['id' => $u[1]]; });
}
