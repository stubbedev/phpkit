<?php
namespace Validatedelements;
use function PHPStan\dumpType;
class O { public int $n = 0; public function m(): void {} }
class C {
  /** @var array<string, mixed> */ private array $p = [];
  /** @param array<mixed> $a */
  function a(array $a): void { foreach ($a as $v) { if (!is_string($v)) { throw new \Exception; } } dumpType($a); }
  /** @param array<mixed> $a */
  function b(array $a): void { foreach ($a as $k => $v) { if (!is_string($v)) { throw new \Exception; } } dumpType($a); }
  /** @param list<mixed> $a */
  function c(array $a): void { foreach ($a as $v) { if (!is_string($v)) { continue; } } dumpType($a); }
  /** @param list<mixed> $a */
  function d(array $a): void { foreach ($a as $v) { if (!is_string($v)) { break; } } dumpType($a); }
  /** @param list<mixed> $a */
  function e(array $a): void { foreach ($a as $v) { if (!is_string($v)) { throw new \Exception; } $v = 1; } dumpType($a); }
  /** @param list<mixed> $a */
  function f(array $a): void { foreach ($a as $k => $v) { if (!is_string($v)) { throw new \Exception; } $v = 1; } dumpType($a); }
  /** @param list<mixed> $a */
  function g(array $a): void { foreach ($a as $v) { if (!$v instanceof O) { throw new \Exception; } $v->n = 4; $v->m(); } dumpType($a); }
  function h(): void { foreach ($this->p as $v) { if (!is_string($v)) { throw new \Exception; } } dumpType($this->p); }
  function i(): void { foreach ($this->p as $k => $v) { if (!is_string($v)) { throw new \Exception; } } dumpType($this->p); }
  /** @param list<int|string> $a */
  function j(array $a): void { foreach ($a as $v) { if (is_string($v)) { return; } } dumpType($a); }
  /** @param non-empty-array<int|string> $a */
  function k(array $a): void { foreach ($a as $v) { if (is_string($v)) { continue; } if ($v > 4) { return; } } dumpType($a); }
  /** @param array{a: mixed, b: mixed} $a */
  function l(array $a): void { foreach ($a as $v) { if (!is_string($v)) { throw new \Exception; } } dumpType($a); }
  /** @param list<mixed> $a */
  function m(array $a): void { foreach ($a as $v) { if (!is_string($v)) { throw new \Exception; } $a[] = 1; } dumpType($a); }
  /** @param list<mixed> $a */
  function n(array $a): void { foreach ($a as &$v) { if (!is_string($v)) { throw new \Exception; } } dumpType($a); }
  /** @param list<mixed> $a */
  function o(array $a): void { foreach ($a as [$x, $v]) { if (!is_string($v)) { throw new \Exception; } } dumpType($a); }
  /** @param iterable<mixed> $a */
  function q(iterable $a): void { foreach ($a as $v) { if (!is_string($v)) { throw new \Exception; } } dumpType($a); }
  /** @param list<string|null> $a */
  function r(array $a): void { foreach ($a as $k => $v) { if ($v === null) { $a[$k] = 'x'; } } dumpType($a); }
  /** @param list<string|null> $a */
  function s(array $a): void { foreach ($a as $k => $v) { if ($v === null) { continue; } $a[$k] = 5; } dumpType($a); }
  /** @param array<int, array<string, mixed>> $a */
  function t(array $a): void { foreach ($a as $v) { if (!isset($v['x'])) { throw new \Exception; } } dumpType($a); }
  /** @param list<mixed> $a */
  function u(array $a): void { foreach ($a as $v) { assert(is_int($v)); } dumpType($a); foreach ($a as $v) { dumpType($v); } }
  /** @param list<mixed> $a */
  function w(array $a): void { foreach ($a as $v) { if ($v) { dumpType($a); } } dumpType($a); }
  function x(mixed $m, $n): void { $l = []; $l[] = '['. $m . ']'; dumpType($l); dumpType('[' . $m); dumpType('['. $n . ']');  dumpType($m . 'x'); dumpType($m . $m); }
  function y(string $h, $m): void { foreach (\socket_addrinfo_lookup($h, '0', []) ?: [] as $info) { dumpType(\socket_addrinfo_explain($info)['ai_addr']['sin6_addr']); $z = '['. \socket_addrinfo_explain($info)['ai_addr']['sin6_addr'] . ']'; dumpType($z); } }
}
