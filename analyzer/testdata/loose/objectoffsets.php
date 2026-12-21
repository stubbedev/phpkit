<?php

namespace Loose\ObjectOffsets;

function written(object $object): void
{
    $object[0] = 1;
}

function read(object $object): mixed
{
    return $object['key'];
}

/** @param object|array<int, int> $value */
function either(object|array $value): mixed
{
    return $value[1];
}
