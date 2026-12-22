<?php
namespace Agreed\Callablestrings;
class HB { static function st(int $a): string { return ''; } function inst(int $a): ?int { return 1; } function run(callable $c): mixed { return $c(1); } }
class HX { /** @template X of HB
 * @param class-string<HB> $h
 * @param X $x
 * @param class-string<X> $cx
 * @param class-string $any */
 function a(string $h, HB $x, string $cx, string $any): void {
     usort($q, [$h, 'st']); } }
