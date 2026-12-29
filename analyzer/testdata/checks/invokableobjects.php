<?php
namespace InvokableObjects;
final class C { public function __invoke(int $a, int $b): int { return $a + $b; } }
function a(C $c): int { return call_user_func_array($c, [1, 2]); }
function b(C $c): int { return call_user_func($c, 1, 2); }
function c(C $c): int { return call_user_func_array($c, [1]); }
function d(C $c): int { return call_user_func($c, 1); }
function e(C $c): int { return call_user_func_array($c, ['x', 2]); }
/** @return list<int> */
function f(C $c): array { return array_map($c, [1], [2]); }
/** @param list<int> $x */
function g(C $c, array $x): int { return call_user_func_array($c, $x); }
/** @param list<int> $x */
function h(array $x): int { return call_user_func_array(fn(int ...$i): int => count($i), $x); }
/** @template T */
final class G { /** @param T $x */ public function __construct(private mixed $x) {} /** @return T */ public function __invoke(): mixed { return $this->x; } }
function k(): int { return call_user_func(new G(5)); }
function l(): int { return (new G(5))(); }
function m(C $c): int { return \Closure::fromCallable($c)(1, 2); }
function n(callable $c): void {}
function o(C $c): void { n($c); }
/** @param callable(string): int $c */
function p(callable $c): void {}
function q(C $c): void { p($c); }
final class D { public function __invoke(string $s): int { return 1; } }
function r(D $c): void { p($c); }
/** @param list<string> $l
 * @return list<int> */
function s(D $c, array $l): array { return array_map($c, $l); }
/** @param list<int> $l
 * @return list<int> */
function t(D $c, array $l): array { return array_map($c, $l); }
/** @template T */
final class H { /** @param T $x */ public function __construct(private mixed $x) {} /** @param T $y
 * @return T */ public function __invoke(mixed $y): mixed { return $y; } }
/** @param H<int> $g */
function u(H $g): int { return call_user_func($g, 1); }
/** @param H<int> $g */
function v(H $g): int { return call_user_func($g, 'x'); }
/** @param H<int> $g
 * @return list<int> */
function w(H $g): array { return array_map($g, [1]); }
/** @param H<int> $g */
function x(H $g): void { p($g); }
final class J { /** @template U
 * @param U $u
 * @return U */ public function __invoke(mixed $u): mixed { return $u; } }
function z(J $j): int { return call_user_func($j, 1); }
function aa(J $j): int { return call_user_func([$j, '__invoke'], 1); }
function ab(J $j): int { return call_user_func_array($j, [1]); }
function ac(J $j): string { return call_user_func($j, 1); }
