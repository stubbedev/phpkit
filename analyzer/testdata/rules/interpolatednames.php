<?php

namespace Rules\InterpolatedNames;

function f(string $a, ?int $n, array $l): string
{
    $only = 'x';
    echo "${missing}";
    echo "${l['k']} ${l}";
    if (rand(0, 1) === 1) {
        $maybe = 1;
    }
    echo "${maybe}";

    return "${a} ${n} ${only}";
}
