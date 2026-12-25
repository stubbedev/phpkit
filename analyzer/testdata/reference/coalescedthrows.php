<?php

namespace CoalescedThrows;
use function PHPStan\dumpType;
class P { public ?int $x = null; public ?P $n = null; /** @var array<string,?int> */ public array $m = []; }
function a(?int $a): void { $b = $a ?? throw new \Exception(); dumpType($a); dumpType($b); }
function b(?int $a): int { $a ?? throw new \Exception(); dumpType($a); return $a; }
function c(P $p): void { $b = $p->x ?? throw new \Exception(); dumpType($p->x); dumpType($b); }
function d(P $p): void { $b = $p->n?->x ?? throw new \Exception(); dumpType($p->n); dumpType($p->n?->x); }
/** @param array<string,?int> $m */
function e(array $m): void { $b = $m['k'] ?? throw new \Exception(); dumpType($m); dumpType($m['k']); }
function g(?int $a): void { $b = $a ?? exit(); dumpType($a); }
function h(?int $a): void { $b = $a ?? null; dumpType($a); }
function i(?int $a, bool $c): void { if ($c) { $z = 1; } $b = $z ?? throw new \Exception(); echo $z; }
function j(?int $a, ?int $c): void { $b = $a ?? $c ?? throw new \Exception(); dumpType($a); dumpType($c); }
function k(?int $a): void { f1($a ?? throw new \Exception(), $a); }
function f1(int $x, int $y): void {}
function l(?int $a): void { $a ??= throw new \Exception(); dumpType($a); }
function m(mixed $a): void { $b = $a ?? throw new \Exception(); dumpType($a); }
function n(?int $a): ?int { $b = $a ?? null; if ($a === null) { return 1; } return $b; }
function o(?P $p): void { $x = $p->x ?? throw new \Exception(); dumpType($p); dumpType($p->x); }
function p(?int $a): void { $b = $a ?: throw new \Exception(); dumpType($a); }
function q(P $p): void { $b = $p->m['q'] ?? throw new \Exception(); dumpType($p->m['q']); }
/** @param list<int> $l */
function r(array $l): void { $first = $l[0] ?? throw new \Exception(); dumpType($l); }
function s(?int $a): void { $b = $a ?? ($a = 3); dumpType($a); }
function t(?int $a, bool $c): void { $b = $a ?? ($c ? throw new \Exception() : null); dumpType($a); }
function u(P $p): void { $p->x ??= throw new \Exception(); dumpType($p->x); }
function v(): void { $b = $nope ?? throw new \Exception(); echo 1; }
function w(int $a): void { $b = $a ?? throw new \Exception(); dumpType($a); }
function x(P $p): P { $p->n ?? throw new \Exception(); change($p); dumpType($p->n); return $p->n ?? $p; }
function change(P $p): void { $p->n = null; }
class Q { private ?P $p = null; function y(): int { $this->p ?? throw new \Exception(); return $this->p->x ?? 1; } function z(): P { $this->p ?? throw new \Exception(); return $this->p; } function set(P $p): void { $this->p = $p; } }
function aa(?int $a, ?int $c): void { $b = $a ?? ($c === null ? throw new \Exception() : 1); dumpType($c); }
function ab(?int $a, ?int $c): void { if (($a ?? $c ?? throw new \Exception()) === 5) { dumpType($c); } else { dumpType($c); } }
