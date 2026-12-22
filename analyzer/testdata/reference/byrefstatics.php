<?php
namespace Byrefstatics;
use function PHPStan\dumpType;
interface P { /** @param (callable(int): mixed)|null $a
 * @param (callable(int): mixed)|null $b */ function then(?callable $a, ?callable $b = null): P; function wait(bool $u): void; }
function a(P $p): void {
  $r = null;
  $get = static function () use (&$r): ?array { return $r; };
  $i = $p->then(static function ($v) use (&$r): void { $r = ['s' => 1, 'v' => $v]; }, static function ($v) use (&$r): void { $r = ['s' => 2, 'r' => $v]; });
  dumpType($get()); dumpType($r);
  try { $i->wait(false); } catch (\Throwable $e) { dumpType($get()); dumpType($r); }
  dumpType($get()); dumpType($r);
}
function b(P $p): void {
  $r = null;
  $get = static function () use (&$r) { return $r; };
  $p->then(static function ($v) use (&$r): void { $r = 5; });
  dumpType($get()); dumpType($r);
}
function c(P $p): void {
  $r = null;
  $get = static function () use (&$r): ?int { return $r; };
  $p->then(static function ($v) use (&$r): void { $r = 5; });
  dumpType($get()); dumpType($r);
}
function d(P $p): void {
  $r = null;
  $p->then(static function ($v) use (&$r): void { $r = 5; });
  dumpType($r);
  if ($r !== null) { echo 1; }
}
function e(P $p): void {
  $r = null;
  $f = static function ($v) use (&$r): void { $r = 5; };
  dumpType($r);
  $p->then($f);
  dumpType($r);
}
/** @param callable(): void $x
 * @param-later-invoked-callable $x */
function later(callable $x): void {}
/** @param callable(): void $x */
function now(callable $x): void {}
function g(): void {
  $r = null; later(function () use (&$r): void { $r = 5; }); dumpType($r);
  $s = null; now(function () use (&$s): void { $s = 5; }); dumpType($s);
  $t = null; (function () use (&$t): void { $t = 5; })(); dumpType($t);
  $u = null; $f = function () use (&$u): void { $u = 5; }; $f(); dumpType($u);
  $w = null; array_map(function ($i) use (&$w) { $w = 5; return 1; }, [1]); dumpType($w);
}
