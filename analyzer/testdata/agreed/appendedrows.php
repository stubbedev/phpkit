<?php
namespace Agreed\Appendedrows;
/** @param list<string> $a */
function c1(array $a): void { $l = []; foreach ($a as $x) { $l[] = [$x, 1]; } \Agreed\shown($l); }
/** @param list<string> $a */
function c2(array $a): void { $l = []; $c = null; foreach ($a as $x) { if ($c === null) { $c = $x; } $l[] = [$c, $x]; } \Agreed\shown($l); }
/** @param list<string> $a */
function c3(array $a): void { $l = []; $b = ''; foreach ($a as $x) { $l[] = [$b, $x]; $b .= $x; } \Agreed\shown($l); }
/** @param list<string> $a */
function c4(array $a): void { $l = []; $b = ''; foreach ($a as $x) { $l[] = [$b]; $b = $x; } \Agreed\shown($l); }
/** @param list<string> $a */
function c5(array $a): void { $l = []; $l[] = ['a', 1]; $l[] = ['b', 2]; foreach ($a as $x) { $l[] = [$x, 3]; } \Agreed\shown($l); }
/** @param list<string> $a */
function c6(array $a): void { $ls = []; $l = []; foreach ($a as $x) { if ($x === 'a') { $ls[] = $l; $l = []; } $l[] = [$x, 'q']; } $ls[] = $l; \Agreed\shown($ls); }
/** @param array<array{string,string}> $a
 * @param array<array{string,string}> $b */
function c7(array $a, array $b): void { $l = []; foreach ($a as $x) { $l[] = $b[0]; } \Agreed\shown([$l, array_merge($a, $b), [...$a, ...$b], [...$a, ['a', 'b']]]); $z = rand(0, 1) ? $a : $b; \Agreed\shown($z); if (rand(0, 1)) { $b[] = ['a', 'c']; } \Agreed\shown($b); }
