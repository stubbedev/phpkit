<?php

namespace Arrays;

const NAME = 'a';

class K
{
    public const A = 'a';
    public const B = 1;
}

enum E: string
{
    case X = 'x';
}

/** @param 'a'|'b' $u */
function duplicates(string $u, int $i, string $s, array $list): void
{
    $a = ['a' => 1, 'b' => 2, 'a' => 3];
    $a = [1, 2, 1 => 3];
    $a = [1 => 1, 2, 2 => 3];
    $a = ['1' => 1, 1 => 2];
    $a = [true => 1, 1 => 2];
    $a = [1.5 => 1, 1 => 2];
    $a = [null => 1, '' => 2];
    $a = [K::A => 1, 'a' => 2];
    $a = [K::B => 1, 1 => 2];
    $a = [$i => 1, $i => 2];
    $a = [$i => 1, 1, 0 => 2];
    $a = ['a' => 1, 'b' => 2, $u => 3];
    $a = [$u => 1, 'a' => 3];
    $a = [...['a' => 1], 'a' => 2];
    $a = [...[1, 2], 1 => 2];
    $a = [...$list, 1, 0 => 1];
    $a = ['a' => ['a' => 1], 'b' => ['a' => 1, 'a' => 2]];
    $a = [
        'x' => 1,
        'y' => 1,
        'x' => 2,
        'x' => 3,
    ];
    $a = [-5 => 1, 2, 0 => 3];
    $a = ["a$s" => 1, "a$s" => 2];
    ['a' => $p, 'a' => $q] = ['a' => 1];
}

/**
 * @param int|object $mixedKey
 * @param int|null $nullable
 */
function keys(object $o, array $l, mixed $m, $mixedKey, ?int $nullable, float $f, bool $b, \Stringable $st, $untyped): void
{
    $a = [$o => 1];
    $a = [$l => 1];
    $a = [$m => 1];
    $a = [$mixedKey => 1];
    $a = [$nullable => 1];
    $a = [$f => 1];
    $a = [$b => 1];
    $a = [$st => 1];
    $a = [$untyped => 1];
    $a = [E::X => 1];
    $a = [fn() => 1 => 1];
}
