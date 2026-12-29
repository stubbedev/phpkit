<?php

namespace Origins\Arrows;

function arrows(string $given): array
{
    $kept = $given . 'kept';

    return [
        fn() => $kept,
        fn(string $own) => $own,
        fn() => fn() => $kept,
    ];
}

final class Hooked
{
    public string $name {
        set => $value;
    }
}
