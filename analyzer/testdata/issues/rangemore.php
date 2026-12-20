<?php

namespace App\RangeMore;

function a(): void { $r = range(1, 100); $r[200] = 1; echo $r[200]; echo $r[150]; }
function b(): void { $r = range(1, 100); foreach ([1, 2] as $x) { $r[] = $x; } echo $r[101]; }
function c(): void { $r = range(1, 100); for ($i = 0; $i < 10; $i++) { $r[] = $i; } echo $r[105]; }
function d(): void { $r = array_map(fn (int $x): int => $x * 2, range(1, 100)); echo $r[100]; }
function e(): void { $r = array_reverse(range(1, 100)); echo $r[100]; }
function f(): void { $r = array_merge(range(1, 100), [1]); echo $r[100]; }
function g(): void { $r = range(1, 100); array_pop($r); echo $r[99]; echo $r[100]; }
function h(): void { $r = range(1, 100); array_shift($r); echo $r[99]; echo $r[100]; }
function i(): void { $r = range(1, 100); foreach ($r as &$v) { $v = 1; } unset($v); echo $r[100]; }
function j(): void { $r = range(1, 100); array_splice($r, 0, 0, [1, 2]); echo $r[101]; }
function k(): void { $r = range(1, 100); shuffle($r); echo $r[100]; }
function l(): void { $r = range(1, 100); usort($r, fn (int $a, int $b): int => $a <=> $b); echo $r[100]; }
function m(): void { $r = range(1, 100); array_unshift($r, 0); echo $r[100]; }
function n(): void { $r = range(1, 100); $r = [...$r, 1]; echo $r[100]; }
function o(): void { $r = range(1, 100); $s = $r + [100 => 1]; echo $s[100]; }
function p(): void { $r = range(1, 100); $r[100] = 1; $r[101] = 2; echo $r[101]; }
/** @return list<int> */
function q(): array { return range(1, 100); }
function qq(): void { $r = q(); echo $r[100]; }
final class Holder { /** @var list<int> */ public array $items; public function __construct() { $this->items = range(1, 100); } public function read(): int { return $this->items[100]; } }
function r(): void { $r = range(1, 100); $i = 100; echo $r[$i]; }
function s(): void { $r = range(1, 100); echo $r['100']; echo $r['a']; }
function t(): void { $r = range(1, 100); [$a, , $c] = $r; [100 => $z] = $r; echo $a, $c, $z; }
function u(): void { $r = range(1, 100); $r = array_values(array_filter($r, fn (int $x): bool => $x > 1)); echo $r[100]; }
function v(): void { $r = range(1, 100); $s = $r; $s[] = 1; echo $s[100]; echo $r[100]; }
function w(): void { $r = range(1, 100); while (count($r) < 200) { $r[] = 1; } echo $r[150]; }
function x(bool $c): void { $r = range(1, 100); if ($c) { $r[] = 1; } echo $r[100]; }
function y(): void { $r = range(0, 1000, 10); $r[] = 1; $r[] = 2; echo $r[102]; echo $r[103]; }
function z(): void { $r = range(100, 1); echo $r[99]; echo $r[100]; $s = range('a', 'z'); echo $s[30]; }

/** @param list<int> $list */
function absorbed(bool $c, array $list): void
{
    $r = $c ? range(1, 100) : $list;
    echo $r[150];
    $s = $c ? $list : range(1, 100);
    echo $s[150];
}

function mappedPopped(): void { $r = range(1, 100); array_pop($r); $m = array_map(fn (int $x): string => (string) $x, $r); echo $m[99]; echo $m[100]; }
function mergedRanges(): void { $r = array_merge(range(1, 10), range(1, 20)); echo $r[19]; echo $r[20]; echo $r[29]; }
function reversedKept(): void { $r = array_reverse(range(1, 100), true); echo $r[100]; }
/** @param list<int> $l */
function appendedLoop(array $l): void { $r = range(1, 100); foreach ($l as $x) { $r[] = $x; } echo $r[102]; }
