<?php

namespace Agreed\ListedNames;

function length(int $size): int
{
    return $size;
}

function both(string $from, string $to): int
{
    $size = 0;
    foreach (['from', 'to'] as $key) {
        $size += length($$key);
    }
    return $size;
}

function assigned(string $from, string $to): string
{
    foreach (['from', 'to'] as $key) {
        $$key = 5;
    }
    return $from;
}
