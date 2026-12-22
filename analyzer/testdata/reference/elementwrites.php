<?php
namespace Elementwrites;
use function PHPStan\dumpType;
class O { public int $n = 0; function m(): void { echo 1; } /** @phpstan-pure */ function p(): int { return 1; } }
class T {
  /** @param list<mixed> $a */ function a(array $a): void { foreach ($a as $v) { if (!$v instanceof O) { throw new \Exception; } } dumpType($a); }
  /** @param list<mixed> $a */ function b(array $a): void { foreach ($a as $v) { if (!$v instanceof O) { throw new \Exception; } $v->n = 4; } dumpType($a); }
  /** @param list<mixed> $a */ function c(array $a): void { foreach ($a as $v) { if (!$v instanceof O) { throw new \Exception; } $v->m(); } dumpType($a); }
  /** @param list<mixed> $a */ function d(array $a): void { foreach ($a as $v) { if (!$v instanceof O) { throw new \Exception; } $v->p(); } dumpType($a); }
  /** @param list<mixed> $a */ function e(array $a): void { foreach ($a as $v) { if (!$v instanceof O) { throw new \Exception; } foo($v); } dumpType($a); }
  /** @param list<mixed> $a */ function f(array $a): void { foreach ($a as $k => $v) { if (!$v instanceof O) { throw new \Exception; } $v->m(); } dumpType($a); }
  /** @param list<mixed> $a */ function g(array $a): void { foreach ($a as $k => $v) { if (!is_array($v)) { throw new \Exception; } $v['x'] = 1; } dumpType($a); }
  /** @param list<mixed> $a */ function h(array $a): void { foreach ($a as $v) { if (!is_array($v)) { throw new \Exception; } $v['x'] = 1; } dumpType($a); }
  /** @param list<string|null> $a */ function i(array $a): void { foreach ($a as $k => $v) { if ($v === null) { continue; } $a[$k] = 5; } dumpType($a); }
  /** @param list<string|null> $a */ function j(array $a): void { foreach ($a as $k => $v) { if ($v === null) { $a[$k] = 5; } } dumpType($a); }
  /** @param list<string|null> $a */ function k(array $a): void { foreach ($a as $k => $v) { if ($v === null) { $a[$k] = 5; continue; } echo 1; } dumpType($a); }
  /** @param list<string|null> $a */ function l(array $a): void { foreach ($a as $v) { if ($v === null) { continue; } echo 1; } dumpType($a); }
  /** @param list<string|null> $a */ function m(array $a): void { foreach ($a as $v) { if ($v === null) { throw new \Exception; } if ($v === 'a') { continue; } if ($v === 'b') { throw new \Exception; } } dumpType($a); }
  /** @param list<string|null> $a */ function n(array $a): void { foreach ($a as $k => $v) { if ($a[$k] === null) { throw new \Exception; } } dumpType($a); }
  /** @param list<string|null> $a */ function o(array $a): void { foreach ($a as $k => $v) { if ($v === null) { continue; } if ($v === 'a') { $a[$k] = 1; continue; } $a[$k] = 5; } dumpType($a); }
  /** @param list<mixed> $a */ function p(array $a): void { foreach ($a as $v) { assert($v instanceof O); $v->m(); $v = 5; } dumpType($a); }
}
function foo(O $o): void { echo 1; }
class U {
  /** @param list<string|null> $a */ function j(array $a): void { foreach ($a as $k => $v) { dumpType($v); if ($v === null) { $a[$k] = 5; } } \PHPStan\dumpType($a); }
  /** @param list<string|null> $a */ function j2(array $a): void { foreach ($a as $k => $v) { if (rand(0,1)) { $a[$k] = 5; } } dumpType($a); }
  /** @param list<string|null> $a */ function j3(array $a): void { foreach ($a as $k => $v) { if ($v === null) { throw new \Exception; } if (rand(0,1)) { $a[$k] = 5; } } dumpType($a); }
  /** @param list<string|null> $a */ function j4(array $a): void { foreach ($a as $k => $v) { if ($v === null) { throw new \Exception; } dumpType($a[$k]); $a[$k] = 5; } \PHPStan\dumpType($a); }
  /** @param list<string|null> $a */ function j5(array $a): void { foreach ($a as $k => $v) { if ($v === null) { throw new \Exception; } if (rand(0,1)) { $a[$k] = null; } } dumpType($a); }
}
