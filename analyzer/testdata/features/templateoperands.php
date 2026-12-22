<?php
namespace Templateoperands;
use function PHPStan\dumpType;

/** @template T
 * @param T $x
 * @param T $y */
function ops($x, $y): void {
    dumpType($x + $y);
    dumpType($x . 'a');
    dumpType($x * 2);
    dumpType(-$x);
    dumpType(+$x);
    dumpType(~$x);
    dumpType($x & 1);
    dumpType($x | $y);
    dumpType($x ** 2);
    dumpType($x % 2);
    dumpType($x << 2);
    dumpType($x <=> $y);
    dumpType($x < 1);
    dumpType(2 - $x);
    dumpType([1] + $x);
    dumpType($x ?: 1);
    dumpType($x);
    if ($x) { dumpType($x); } else { dumpType($x); }
    dumpType($x);
    if ($x !== null) { dumpType($x); } else { dumpType($x); }
    dumpType($x);
    $x();
}
/** @template T
 * @param T $x */
function thrown($x): void { throw $x; }
/** @template T
 * @param T $x
 * @param T $y */
function assigned($x, $y): void { $a = $x; $a += 1; dumpType($a); $a = $x; $a .= 'q'; dumpType($a); $a = $x; $a++; dumpType($a); $b = $y; $b--; }
/** @param mixed $x */
function explicit($x): void { $x(); if ($x) { dumpType($x); } else { dumpType($x); } dumpType($x); throw $x; }
/** @template T of object
 * @param T $x */
function obj($x): void { dumpType($x + 1); dumpType($x . 'a'); dumpType(-$x); }
/** @template T of int
 * @param T $x */
function ints($x): void { dumpType($x + 1); dumpType($x . 'a'); dumpType(-$x); dumpType($x % 2); }
/** @template T of array<int>
 * @param T $x */
function arr($x): void { dumpType($x + 1); dumpType($x + [1]); dumpType($x . 'a'); }
/** @template T of int|string
 * @param T $x
 * @param int|string $y */
function un($x, $y): void { dumpType($y + 1); dumpType($x + 1); dumpType($x . 'a'); dumpType($x * 2); }
/** @template T of string
 * @param T $x */
function str($x): void { dumpType($x + 1); }
/** @param array<int>|null $n */
function sums(mixed $a, ?array $n, ?int $i, string|array $sa, int|array $ia, bool|array $ba): void {
    /** @phpstan-ignore binaryOp.invalid */
    $m = $a + $a;
    $k = $m + $n;
    $k = $m + $i;
    $k = $m + $sa;
    $k = $m + $ia;
    $k = $m + $ba;
    $k = $m + null;
    $k = $m + 'a';
    $k = $m + [1];
    $k = $m + 1;
    $k = $m - 1;
    $k = $m - $n;
    $k = $n + $m;
    $k = $n + $n;
    $k = $ia + $n;
    $k = $ia + $ia;
    $k = $ia + 1;
}
