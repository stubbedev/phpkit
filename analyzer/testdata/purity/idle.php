<?php
namespace App\Idle;
function a(int $x): void { $x['a'] = 1; }
function b(?int $x): void { $x['a'] = 1; }
function c(string $x): void { $x[0] = 'a'; }
function d(?array $x): void { $x[0] = 'a'; }
function e(mixed $x): void { $x[0] = 'a'; }
function f(): void { $x = null; $x[0] = 'a'; }
function g(): void { $x = false; $x[0] = 'a'; }
function h(array $x): void { $x[0][1] = 'a'; }
/** @param array<string> $x */
function i(array $x): void { $x[0][1] = 'a'; }
function j(\stdClass $x): void { $x[1] = 'a'; }
final class K {}
function k(K $x): void { $x[1] = 'a'; }
function l(\BackedEnum $x): void { $y = $x->value; }
function m(\UnitEnum $x): void { $y = $x->name; }
interface P { public int $v { get; } }
function n(P $x): void { $y = $x->v; }
class Q { public int $v { get => 1; } }
function o(Q $x): void { $y = $x->v; }
class R { public int $v = 1; public function __get(string $n): int { return 1; } }
function p(R $x): void { $y = $x->v; }
function q(R $x): void { $y = $x->w; }
function r(mixed $x): void { $y = $x->w; }
function s(string|array $x): void { $x['a'] = 1; }
function t(array|false $x): void { $x['a'] = 1; }
function u(array $x): void { $x['a']['b'] = 1; unset($x['c']); }
function v(string $x): void { $x .= 'a'; $x .= 1; $y = "$x"; }
function w(mixed $x): void { $y = "$x"; }
function x(object $x): void { $y = clone $x; }
function y(array $x): void { [$a, $b] = $x; ['a' => $c] = $x; }
function z(mixed $x): void { [$a, $b] = $x; }
