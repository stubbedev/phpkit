<?php
namespace App\OffsetKeys;
class Known {}
/** @param array<non-empty-string, int> $a */
function f1(array $a): void { echo $a['']; echo $a['x']; }
/** @param array<numeric-string, int> $a */
function f2(array $a): void { echo $a['abc']; echo $a['1']; echo $a[1]; echo $a['1.5']; }
/** @param array<class-string, int> $a */
function f3(array $a): void { echo $a['abc']; echo $a['stdClass']; echo $a['App\OffsetKeys\Known']; echo $a[1]; }
/**
 * @template T of int
 * @param array<T, int> $a
 */
function f4(array $a): void { echo $a['abc']; echo $a[1]; }
/**
 * @template T of string
 * @param array<T, int> $a
 */
function f5(array $a): void { echo $a['abc']; echo $a[1]; }
/** @param array<lowercase-string, int> $a */
function f6(array $a): void { echo $a['ABC']; echo $a['abc']; echo $a[1]; }
/** @param array<non-falsy-string, int> $a */
function f7(array $a): void { echo $a['0']; echo $a['']; echo $a['a']; }
/** @param array<literal-string, int> $a */
function f8(array $a): void { echo $a['a']; echo $a[1]; }
/** @param array<int<0, 10>, int> $a */
function f9(array $a): void { echo $a[11]; echo $a['5']; echo $a[-1]; }
/** @param array<positive-int, int> $a */
function f10(array $a): void { echo $a[0]; echo $a[1]; }
/** @param array<key-of<array{a: 1, b: 2}>, int> $a */
function f11(array $a): void { echo $a['c']; echo $a['a']; }
/** @param array<truthy-string, int> $a */
function f12(array $a): void { echo $a['0']; }
/** @param array<uppercase-string, int> $a */
function f13(array $a): void { echo $a['abc']; echo $a['ABC']; }
/** @param array<array-key, int> $a */
function f14(array $a): void { echo $a['abc']; }
/** @param array<int|non-empty-string, int> $a */
function f15(array $a): void { echo $a['']; echo $a['1']; }
/** @param array<callable-string, int> $a */
function f16(array $a): void { echo $a['strlen']; echo $a['nope']; }
/** @param array<class-string<Known>, int> $a */
function f17(array $a): void { echo $a['stdClass']; echo $a['App\OffsetKeys\Known']; echo $a[1]; }
/** @param array<int<0, 10>|'x', int> $a */
function f18(array $a): void { echo $a['y']; echo $a[3]; echo $a[12]; }
/** @param array<non-empty-lowercase-string, int> $a */
function f19(array $a): void { echo $a['']; echo $a['Ab']; echo $a['ab']; }
/** @param array<numeric-string, int> $a */
function f20(array $a): void { echo $a['01']; echo $a['1e3']; echo $a[' 1']; }
/** @param array<non-empty-string, int> $a */
function g1(array $a): void { echo $a[1]; }
/** @param array<callable-string, int> $a */
function g2(array $a): void { echo $a[1]; }
/**
 * @template T
 * @param array<T, int> $a
 */
function g3(array $a): void { echo $a[1]; echo $a['x']; }
/** @param array<decimal-int-string, int> $a */
function g4(array $a): void { echo $a[1]; echo $a['x']; }
/** @param array<non-decimal-int-string, int> $a */
function g5(array $a): void { echo $a[1]; echo $a['x']; }
/** @param array<class-string, int> $a */
function g6(array $a): void { echo $a[\stdClass::class]; echo $a['\stdClass']; echo $a['STDCLASS']; }
/** @param array<interface-string, int> $a */
function g7(array $a): void { echo $a[\stdClass::class]; echo $a['Countable']; }
