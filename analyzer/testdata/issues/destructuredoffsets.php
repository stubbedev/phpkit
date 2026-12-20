<?php
namespace App\DestructuredOffsets;
/** @param array{a: int} $r */
function keyed(array $r): void { ['b' => $x] = $r; ['a' => $y] = $r; echo $x, $y; }
/** @param array{a: int} $r */
function positional(array $r): void { [$y] = $r; echo $y; }
/** @param array{int, int} $r */
function skipped(array $r): void { [, , $z] = $r; [, $w] = $r; echo $z, $w; }
/** @param array<int, string> $r */
function general(array $r): void { ['x' => $x] = $r; [$y] = $r; echo $x, $y; }
/** @param list<array{a: int}> $rows */
function inForeach(array $rows): void { foreach ($rows as ['b' => $b, 'a' => $a]) { echo $b, $a; } }
/** @param array{a: array{b: int}} $r */
function nested(array $r): void { ['a' => ['c' => $c]] = $r; echo $c; }
/** @param array{a: int, b?: int} $r */
function optional(array $r): void { ['b' => $b] = $r; echo $b; }
/** @param array{a: int} $r */
function listSyntax(array $r): void { list('b' => $x) = $r; echo $x; }
/** @param array{a: int} $r */
function variableKey(array $r): void { $k = 'b'; [$k => $x] = $r; echo $x; }
/** @param array{a: int} $r */
function byRefDestructure(array $r): void { ['b' => &$x] = $r; echo $x; }
/** @param array{a: int}|null $r */
function nullable(?array $r): void { ['b' => $x] = $r; echo $x; }
/** @param array{a: int} $r */
function inForeachKeyed(array $r): void { foreach ([$r] as $i => ['b' => $b]) { echo $i, $b; } }
/** @param array{a: int} $r */
function assignedValue(array $r): void { $v = ['b' => $x] = $r; echo $x; var_dump($v); }
/** @param list<int> $r */
function onList(array $r): void { ['x' => $x] = $r; [-1 => $y] = $r; echo $x, $y; }
/** @param array{a: 1} $r */
function byRefForeach(array $r): void { foreach ($r as &$v) { echo $r[5]; } echo $r['b']; }
/** @param array{a: 1} $r */
function byRefForeachWrites(array $r): void { foreach ($r as $k => &$v) { $v = 2; } echo $r['b']; echo $r['a']; }
/** @param list<int> $r */
function byRefList(array $r): void { foreach ($r as &$v) { $v++; } echo $r['x']; }
