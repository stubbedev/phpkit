<?php
namespace Compoundoffsets;
/** @return list<string>|false */
function code() { return ['a']; }
/** @param array<string, int> $s */
function f(int $i, array $s, int|float $u): void {
    $a = code(); $a[$i] .= 'x';
    $b = code(); if (stripos($b[$i], 'x') !== false) { return; } $b[$i] .= 'x';
    $o = $s['a'] ?? 0; $q = $i + $o;
    $c = code(); $c[$q] .= 'x';
    $k = rand() + $s['z'] - 2; $d = code(); $d[$k] .= 'x';
    $e = code(); $e[] .= 'x';
    $g = code(); $g['q'] .= 'x';
    $h = code(); $h[$u] .= 'x';
    $m = $s['a'] ?? 0;
}
class B { /** @var array<string, int> */ private static array $o = []; private static $w = [];
function g(\ReflectionMethod $m): void { $fo = self::$w['q'] ?? 0; $l = $m->getStartLine() + $fo - 2; $c = file('x'); echo $c[$l]; $c[$l] .= 'x'; }
function h(\ReflectionMethod $m): void { $fo = self::$w['q'] ?? 0; $l = $m->getStartLine() + $fo - 2; $c = ['a', 'b']; $c[$l] .= 'x'; $d = 'abc'; $d[$l] = 'x'; $e = code(); $e[$l] = 'x'; }
}
