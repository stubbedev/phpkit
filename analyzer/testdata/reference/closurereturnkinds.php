<?php
namespace Closurereturnkinds;
use function PHPStan\dumpType;
class P { }
/**
 * @template TValue
 * @template TReturn
 * @param  TValue  $value
 * @param  callable(TValue): TReturn  $callback
 * @return TReturn
 */
function tr($value, callable $callback) { throw new \Exception; }
/**
 * @template TValue
 * @template TReturn
 * @param  TValue  $value
 * @param  callable(TValue): TReturn  $callback
 * @return ($value is empty ? int : TReturn)
 */
function co($value, callable $callback) { throw new \Exception; }
/** @template T
 *  @param T $v
 *  @return T */
function id($v) { return $v; }
function run(P $o): void {
  $x = tr([$o->t()], function ($u) { dumpType($u); dumpType($u[0]); return ['id' => $u[0]]; });
  $x = tr([$o->t()], function ($u) { return $u; });
  $x = tr([$o->t()], function ($u) { return $u[0]; });
  $x = tr([$o->t()], fn ($u) => ['id' => $u[0]]);
  $x = co([$o->t()], fn ($u) => ['id' => $u[0]]);
  $x = co([$o->t()], fn ($u) => 1);
  $x = co([$o->t()], fn ($u) => $o->t());
  $x = co([$o->t()], fn ($u) => [$o->t()]);
  $x = co([1], fn ($u) => [$o->t()]);
  $x = tr([1], fn ($u) => [$o->t()]);
  $x = tr([1], fn ($u) => $o->t());
}
