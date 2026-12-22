<?php
namespace Optionalcallables;
use function PHPStan\dumpType;
class P { }
/**
 * @template TValue
 * @template TReturn
 * @template TDefault
 * @param  TValue  $value
 * @param  callable(TValue): TReturn  $callback
 * @param  TDefault|callable(TValue): TDefault  $default
 * @return ($value is empty ? TDefault : TReturn)
 */
function a($value, callable $callback, $default = null) { throw new \Exception; }
/**
 * @template TValue
 * @template TReturn
 * @template TDefault
 * @param  TValue  $value
 * @param  callable(TValue): TReturn  $callback
 * @param  TDefault  $default
 * @return ($value is empty ? TDefault : TReturn)
 */
function b($value, callable $callback, $default = null) { throw new \Exception; }
/**
 * @template TValue
 * @template TReturn
 * @param  TValue  $value
 * @param  callable(TValue): TReturn  $callback
 * @return ($value is empty ? int : TReturn)
 */
function c($value, callable $callback) { throw new \Exception; }
function run(P $o, mixed $m): void {
  dumpType(a([$o->t()], fn ($u) => ['id' => $u[0]]));
  dumpType(b([$o->t()], fn ($u) => ['id' => $u[0]]));
  dumpType(c([$o->t()], fn ($u) => ['id' => $u[0]]));
  dumpType(a([$o->t(), 1], fn ($u) => ['id' => $u[0]]));
  dumpType(a([$o->t(), 1], fn ($u) => ['id' => $u[1]]));
  dumpType(a([$o->t(), 1], fn ($u): array => ['id' => $u[0]]));
  $x = a([$o->t(), 1], fn ($u): array => ['id' => $u[0]]);
  $x = ['d' => a([$o->t(), 1], fn ($u): array => ['id' => $u[0]])];
  a([$o->t(), 1], fn ($u): array => ['id' => $u[0]]);
}
