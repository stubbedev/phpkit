<?php

namespace NullableClassConst;

final class Keyed
{
    public const C = 1;
    public static int $p = 1;

    public static function m(): int
    {
        return 1;
    }
}

/** @param class-string<Keyed>|null $maybe */
function fromString(?string $maybe, ?Keyed $object, int $number, string $text, mixed $anything): int
{
    $a = $maybe::C;
    $b = $object::C;
    $c = $number::C;
    $d = $text::C;
    $e = $anything::C;
    $f = $maybe::$p;
    $g = $maybe::m();
    $h = $object::class;
    return $a + $b + $c + $d + $e + $f + $g + strlen($h);
}

enum Suit
{
    case Hearts;

    public const D = 2;
}

/**
 * @template T of Keyed
 * @param T $template
 * @param int|null $maybeInt
 * @param array<int, int> $list
 * @param int|string $key
 */
function more(object $object, Suit $suit, mixed $template, ?int $maybeInt, array $list, int|string $key, ?Keyed $nullable): int
{
    $null = null;
    $a = $object::C;
    $b = $suit::D;
    $c = Suit::Hearts::D;
    $d = $template::C;
    $e = $maybeInt::C;
    $f = $list::C;
    $g = $key::C;
    $h = $null::C;
    if ($nullable !== null) {
        $i = $nullable::C;
    } else {
        $i = 0;
    }
    return $a + $b + $c + $d + $e + $f + $g + $h + $i;
}

final class Plain
{
}

function unions(Keyed|int $keyedOrInt, Keyed|string $keyedOrName, Keyed|int|null $maybe, object|int $objectOrInt, Plain|int $plainOrInt): int
{
    $a = $keyedOrInt::C;
    $b = $keyedOrName::C;
    $c = $maybe::C;
    $d = $objectOrInt::C;
    return $a + $b + $c + $d + $plainOrInt::C;
}
