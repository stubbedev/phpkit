<?php
namespace App\UnrolledForeach;
/** @param array{a: int} $a */
function summed(array $a): void { $n = 0; foreach ([1, 2] as $v) { $n += $v; } echo $a[$n]; }
function listed(): void { $r = []; foreach (['a', 'b'] as $v) { $r[] = $v; } echo $r[2]; }
function keyed(): void { $r = []; foreach (['x' => 1, 'y' => 2] as $k => $v) { $r[$k] = $v; } echo $r['z']; }
function sixteen(): void { $r = []; foreach ([1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16] as $v) { $r[] = $v; } echo $r[16]; }
function seventeen(): void { $r = []; foreach ([1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17] as $v) { $r[] = $v; } echo $r[17]; }
function nestedTen(): void { $r = []; foreach ([1, 2] as $i) { foreach ([1, 2, 3, 4, 5] as $j) { $r[] = $j; } } echo $r[10]; }
function nestedEight(): void { $r = []; foreach ([1, 2] as $i) { foreach ([1, 2, 3, 4] as $j) { $r[] = $j; } } echo $r[8]; }
function byRef(): void { $r = []; $s = [1, 2]; foreach ($s as &$v) { $r[] = $v; } echo $r[2]; }
function destructured(): void { $r = []; foreach ([[1], [2]] as [$v]) { $r[] = $v; } echo $r[2]; }
function inForLoop(): void { for ($i = 0; $i < 2; $i++) { $r = []; foreach ([1, 2] as $v) { $r[] = $v; } echo $r[2]; } }
function inForLoopWritingOffset(): void { for ($i = 0; $i < 2; $i++) { $r = []; foreach (['x', 'y'] as $k) { $r[$k] = 1; } echo $r['z']; } }
/** @param array{0: 'a', 1?: 'b'} $s */
function optional(array $s): void { $r = []; foreach ($s as $v) { $r[] = $v; } echo $r[1]; echo $r[2]; }
function broken(): void { $r = []; foreach ([1, 2, 3] as $v) { if ($v === 2) { break; } $r[] = $v; } echo $r[1]; }
function continued(): void { $r = []; foreach ([1, 2, 3] as $v) { if ($v === 2) { continue; } $r[] = $v; } echo $r[2]; }
/** @param array{x: int}|array{y: int, z: int} $s */
function unionOfShapes(array $s): void { $r = []; foreach ($s as $k => $v) { $r[$k] = $v; } echo $r['w']; }
function bodySeesJoin(): void { foreach (['a', 'b'] as $v) { $m = ['a' => 1, 'b' => 2]; echo $m[$v]; $o = ['a' => 1]; echo $o[$v]; } }
function emptyShape(): void { $r = [1]; foreach ([] as $v) { $r[] = $v; } echo $r[1]; }
/** @param array{a: int} $a */
function afterTerminating(array $a): void { foreach ([1, 2] as $v) { return; } echo $a['b']; }
function countedUp(): void { $i = 0; foreach (['a', 'b', 'c'] as $v) { $i++; } $m = [3 => 'x']; echo $m[$i]; $o = [2 => 'y']; echo $o[$i]; }
function inTwoLoops(int $m): void { while ($m-- > 0) { foreach ([1, 2] as $w) { $r = []; foreach (['a' => 1, 'b' => 2] as $v) { $r[] = $v; } echo $r[2]; } } }
/** @param array{a: int, b: int, ...} $s */
function unsealedCounted(array $s): int { $n = 0; foreach ($s as $v) { $n++; } if ($n < 2) { return 0; } return $n; }
/** @param array{a: int, ...} $s */
function unsealedBroken(array $s): void { $n = 0; foreach ($s as $v) { if ($v > 1) { break; } $n = 1; } $m = [2 => 'x']; echo $m[$n]; }
/** @param array{a: int, ...<string, int>} $s */
function unsealedKeyed(array $s): void { $r = []; foreach ($s as $k => $v) { $r[$k] = $v; } echo $r['a']; echo $r[0]; }
