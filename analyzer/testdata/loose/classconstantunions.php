<?php

namespace App\Loose\ClassConstants;

final class Keyed
{
    public const C = 1;
}

final class Plain
{
}

function fetches(?int $maybeInt, Keyed|int $keyedOrInt, object $object, object|int $objectOrInt, Plain|int $plainOrInt, ?Keyed $nullable): int
{
    $a = $maybeInt::C;
    $b = $keyedOrInt::C;
    $c = $object::C;
    $d = $objectOrInt::C;
    $e = $plainOrInt::C;
    $f = $nullable::C;
    return $a + $b + $c + $d + $e + $f;
}
