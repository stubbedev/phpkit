<?php
namespace OperandParts;
/** @param int|array<int> $x */
function negated(int|array $x): string { return (string) -$x; }
/** @param int|array<int> $x */
function flipped(int|array $x): string { return (string) ~$x; }
/** @param int|array<int> $x
 * @param int|array<int> $y */
function added(int|array $x, int|array $y): string { return gettype($x + $y); }
/** @param array<int> $items */
function keys(array $items): string { $all = ''; foreach ($items as $key => $_) { $all .= gettype($key - 1); } return $all; }
/** @param array<int> $items */
function steppedKeys(array $items): string { $all = ''; foreach ($items as $key => $_) { $key--; $all .= gettype($key); } return $all; }
/** @param array<int> $x
 * @param array<int> $y
 * @return array<int> */
function joined(array $x, array $y): array { return $x + $y; }
function masked(string $x, string $y): string { return $x & $y; }
function flippedKey(int|string $x): string { return gettype(~$x); }
function shared(int $x, int $y): int { return $x & $y; }
/** @param list<int> $items */
function positions(array $items): string { $all = ''; foreach ($items as $key => $_) { $all .= gettype($key % 2); } return $all; }
/** @param array<int>|int $x */
function partOfMixed(mixed $a, array|int $x): string { /** @phpstan-ignore binaryOp.invalid */ $sum = $a + $a; return gettype($sum + $x); }
