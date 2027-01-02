<?php

namespace DeadWrites\Extracted;

function bound(): string
{
    $all = ['name' => 'a', 'size' => 1];
    extract($all, EXTR_REFS);
    $size = 'large';

    return $all['size'] . $name;
}

function source(): int|string
{
    $all = ['size' => 1];
    extract($all, EXTR_REFS);
    $all['size'] = 'large';

    return $size;
}

function copied(): int
{
    $all = ['size' => 1];
    extract($all);
    $size = 'large';

    return $all['size'];
}
