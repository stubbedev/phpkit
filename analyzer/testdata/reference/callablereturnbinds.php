<?php
namespace Callablereturnbinds;
use function PHPStan\dumpType;
/** @template T
 * @param callable(): T $c
 * @return T */
function run(callable $c) { return $c(); }
/** @template T
 * @param T $c
 * @return T */
function id($c) { return $c; }
/** @template T */
class B { /** @param callable(): T $c */ function __construct(callable $c) {}
 /** @template U
  * @param callable(T): U $c
  * @return U */
 function then(callable $c) { return $c($this->x()); }
 /** @return T */ function x() { throw new \Exception; }
}
function f(): void {
  $r = [];
  dumpType(run(function () use (&$r) { $r[] = 1; return $r; }));
  dumpType(run(function () use (&$r) { return $r; }));
  dumpType(function () use (&$r) { return $r; });
  dumpType(id(function () use (&$r) { return $r; }));
  $c = function () use (&$r) { return $r; };
  dumpType($c());
  dumpType(run($c));
  dumpType((function () use (&$r) { return $r; })());
  dumpType(array_map(function ($i) use (&$r) { return $r; }, [1, 2]));
  $b = new B(function () use (&$r) { return $r; });
  dumpType($b);
  dumpType($b->then(function ($x) use (&$r) { dumpType($r); return $r; }));
  dumpType(array_map(function ($i) use (&$r) { $r = 5; return $r; }, [1, 2]));
  dumpType(array_map(function ($i) use (&$r): int { return $r; }, [1, 2]));
  dumpType([function () use (&$r) { return $r; }]);
  dumpType(rand(0, 1) === 1 ? function () use (&$r) { return $r; } : null);
}
function g(): void {
  $r = null;
  $get = function () use (&$r) { return $r; };
  dumpType($get());
  $set = function () use (&$r) { $r = 5; };
  dumpType($get()); dumpType($r);
  $set();
  dumpType($get()); dumpType($r);
}
/** @param callable(): void $f */
function sink(callable $f): void {}
function h(): void {
  $r = null;
  $get = function () use (&$r) { return $r; };
  sink(function () use (&$r) { $r = 5; });
  sink(function () use (&$r) { $r = 'a'; });
  dumpType($get()); dumpType($r);
}
