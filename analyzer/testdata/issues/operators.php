<?php

namespace App\Operators;

/**
 * @param non-empty-string $name
 * @param numeric-string $number
 */
function operate(string $text, string $name, string $number, int $count, ?\Exception $maybe, object $any, \Exception $error): void
{
    echo +$text;
    echo -$name;
    echo +$number;
    echo -$count;
    echo ~$text;
    echo 1 - $text;
    echo $number * 2;
    if ($count > 1) {
        throw $maybe;
    }
    if ($count > 2) {
        throw $any;
    }
    throw $error;
}
