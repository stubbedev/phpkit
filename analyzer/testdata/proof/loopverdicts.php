<?php

function comparedWithUnknown(mixed $given): bool
{
    $held = '1';
    $same = false;
    foreach ([1, 'x', null] as $item) {
        $same = $held == $item;
        $held = $given;
    }

    return $same;
}

function comparedWithSame(): bool
{
    $same = false;
    foreach ([1, 1.0] as $item) {
        $same = '1' == $item;
    }

    return $same;
}
