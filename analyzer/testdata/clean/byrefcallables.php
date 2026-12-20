<?php

namespace App\ByRefCallables;

function closure(): int
{
    $fill = function (&$out): void {
        $out = 1;
    };
    $fill($created);
    return $created;
}

function named(): int
{
    $fill = function (int ...$values): void {
    };
    $fill(1, 2);
    $collect = static function (&...$outs): void {
    };
    $collect($first, $second);
    return 1;
}
