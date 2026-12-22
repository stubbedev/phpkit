<?php

namespace Natives\Piped;

/** @return non-empty-string */
function label(int $v): string
{
    return "l$v";
}

function plain(string $v): string
{
    return $v;
}

function piped(int $v): void
{
    $a = $v |> 'Natives\Piped\label';
    echo $a;
    $b = $a |> 'Natives\Piped\plain';
    echo $b;
    $c = 'x' |> 'strlen';
    echo $c;
}
