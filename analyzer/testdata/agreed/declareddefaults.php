<?php
namespace Agreed\Declareddefaults;
class SS { }
class SB extends SS { }
/** @param class-string<SS> $c */
function g1(string $s, string $c = SS::class): void { }
/** @template T of SS
 * @param class-string<T> $c */
function g2(string $s, string $c = SS::class): void { }
/** @template T of SS
 * @param class-string<T> $c */
function g3(string $s, string $c = 'Agreed\Declareddefaults\SB'): void { }
/** @template T of object
 * @param class-string<T> $c */
function g4(string $s, string $c = SS::class): void { }
/** @template T
 * @param class-string<T> $c */
function g5(string $s, string $c = SS::class): void { }
/** @template T of SS
 * @param list<T> $c */
function g6(string $s, array $c = [1]): void { }
