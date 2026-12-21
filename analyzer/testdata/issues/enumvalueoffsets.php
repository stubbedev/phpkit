<?php
namespace App\EnumValueOffsets;
enum Kind: string { case X = 'x'; case Y = 'y'; }
enum Num: int { case A = 1; }
final class Holder { const K = Kind::X->value; }
/** @param array<string, int> $a */
function strings(array $a): int { return $a[Kind::X->value]; }
/** @param array<int, int> $a */
function ints(array $a): int { return $a[Num::A->value]; }
/** @param array{x: int} $a */
function present(array $a): int { return $a[Kind::X->value] + $a[Holder::K]; }
/** @param array{y: int} $a */
function absent(array $a): int { return $a[Kind::X->value] + $a[Holder::K]; }
/** @param array{y: int} $a */
function absentConstant(array $a): int { return $a[Holder::K]; }
