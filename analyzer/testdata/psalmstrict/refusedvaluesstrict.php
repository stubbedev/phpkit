<?php

declare(strict_types=1);

namespace RefusedValues\Strict;

function takesInt(int $x): void {}
function takesFloat(float $x): void {}
function takesString(string $x): void {}

function proven(mixed $int, mixed $float, mixed $string): string
{
    takesInt($int);
    takesInt($int);
    echo $int + 1;
    takesFloat($float);
    takesFloat($float);
    takesInt($float);
    takesString($string);
    takesInt($string);

    return $string;
}
