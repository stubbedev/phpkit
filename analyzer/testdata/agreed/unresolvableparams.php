<?php
namespace Agreed\Unresolvableparams;
/** @template T
 * @param class-string<T> $c
 * @param class-string<object|null> $d
 * @param class-string<int> $e
 * @param class-string<int> $f
 * @param class-string<int> $g */
function f(mixed $c, mixed $d, string $e, $f, ?string $g): void {
 \Agreed\shown($d);
 \Agreed\shown($e);
 \Agreed\shown($f);
 \Agreed\shown($g);
 h($c); h($d); h($e); h($f); h($g);
}
/** @template T of object|null
 * @param class-string<T> $a
 * @param class-string<T> $b
 * @param class-string<T> $c */
function g($a, string $b, mixed $c): void {
 \Agreed\shown($a);
 \Agreed\shown($b);
 \Agreed\shown($c);
 h($a); h($b); h($c);
}
/** @param class-string<object> $x */
function h(string $x): void {}
/** @return array<int, string> */
function first($unknown) { return reset($unknown); }
/** @return array<int, string> */
function filled($unknown) {
 if (count($unknown) === 0) { return []; }
 \Agreed\shown($unknown);
 return reset($unknown);
}
/** @return array<int, string> */
function single(mixed $known) {
 if (count($known) === 1) { return reset($known); }
 return [];
}
