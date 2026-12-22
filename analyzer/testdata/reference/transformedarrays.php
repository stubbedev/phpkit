<?php
namespace Transformedarrays;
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
function run(P $o, mixed $m): void {
  dumpType(tr([1], function ($u): array { return [1]; }));
  dumpType(tr([1], function ($u): array { return ['id' => $u[0]]; }));
  dumpType(tr([1], fn ($u): array => ['id' => $u[0]]));
  dumpType(tr([1], fn ($u): iterable => ['id' => $u[0]]));
  dumpType(tr([1], fn ($u): int|string => 5));
  dumpType(tr([$o->t()], function ($u): array { return ['id' => $u[0]]; }));
  dumpType(tr([$o->t()], fn ($u): array => ['id' => $u[0]]));
  dumpType(tr([1], function ($u) use ($o): array { return [$o->t()]; }));
  dumpType(tr([1], function ($u) use ($o): mixed { return [$o->t()]; }));
  dumpType(tr([1], function ($u) use ($m): array { return [$m]; }));
  $c = function ($u) use ($o): array { return [$o->t()]; };
  dumpType($c);
  dumpType($c(1));
  $d = function ($u) use ($m): array { return [$m]; };
  dumpType($d);
  dumpType($d(1));
}
