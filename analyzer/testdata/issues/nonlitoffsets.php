<?php
namespace App\NonLiteralOffsets;
/** @param array{a: int} $a */
function viaVariable(array $a): void { $k = 'x'; echo $a[$k]; $i = 3; echo $a[$i]; }
/** @param list<int> $l */
function onList(array $l): void { $k = 'x'; echo $l[$k]; $m = -1; echo $l[$m]; }
/** @param array{a: int} $a */
function guardedIsset(array $a): void { $k = 'x'; if (isset($a[$k])) { echo $a[$k]; } }
/** @param array{a: int} $a */
function guardedKeyExists(array $a): void { $k = 'x'; if (array_key_exists($k, $a)) { echo $a[$k]; } }
/** @param array{a: int} $a */
function written(array $a): void { $k = 'x'; $a[$k] = 1; echo $a[$k]; }
/** @param array{a: int} $a */
function coalesced(array $a): int { $k = 'x'; return $a[$k] ?? 0; }
/** @param array{a: int} $a */
function issetEmpty(array $a): bool { $k = 'x'; return isset($a[$k]) || empty($a[$k]); }
/** @param array{a: int} $a */
function constOffset(array $a): void { echo $a[KEY]; echo $a[Keys::X]; }
const KEY = 'x';
final class Keys { public const X = 'x'; }
/** @param array{a: int, b?: int} $a */
function optional(array $a): void { $k = 'b'; echo $a[$k]; }
/** @param array<string, int> $a */
function general(array $a): void { $k = 'x'; echo $a[$k]; $i = 1; echo $a[$i]; }
/** @param array{a: int} $a */
function loopCounter(array $a): void { $i = 0; while ($i < 3) { echo $a[$i]; $i++; } }
/** @param array{0: int, 1: int} $a */
function forLoop(array $a): void { for ($i = 0; $i < 2; $i++) { echo $a[$i]; } }
/** @param array{a: int} $a */
function inClosure(array $a): void { $k = 'x'; $f = function () use ($a, $k): int { return $a[$k]; }; $g = fn (): int => $a[$k]; }
/** @param array{a: int} $a */
function unsetThen(array $a): void { $k = 'a'; unset($a[$k]); echo $a[$k]; }
/** @param array{a: int} $a */
function byRefOffset(array &$a): void { $k = 'x'; echo $a[$k]; }
function fromParam(string $k = 'x'): void { $a = ['a' => 1]; echo $a[$k]; }
/** @param array{a: int} $a */
function nestedOffset(array $a): void { $o = ['k' => 'x']; echo $a[$o['k']]; }
/** @param array{a: array{b: int}} $a */
function deeper(array $a): void { $k = 'c'; echo $a['a'][$k]; $j = 'a'; echo $a[$j]['z']; }
/** @param array{a: int} $a */
function concatenated(array $a): void { $k = 'x' . 'y'; echo $a[$k]; $n = 1 + 1; echo $a[$n]; }
/** @param array{a: int} $a */
function narrowedByMatch(array $a, string $s): void { if ($s === 'x') { echo $a[$s]; } }
/** @param array{a: int} $a */
function staticVar(array $a): void { static $k = 'x'; echo $a[$k]; }
/** @param array{a: int} $a */
function globalVar(array $a): void { global $gk; echo $a[$gk]; }
/** @param array{a: int} $a */
function guardedKeyExistsLiteral(array $a): void { if (array_key_exists('x', $a)) { echo $a['x']; } }
/** @param array{a: int} $a */
function guardedIssetLiteral(array $a): void { if (isset($a['x'])) { echo $a['x']; } }
