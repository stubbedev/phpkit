<?php

namespace App\ExtractedReferences;

function referred(): string
{
    $all = ['name' => 'a', 'size' => 1];
    extract($all, EXTR_REFS);
    $size = 'large';

    return $all['size'] . $name . $size;
}

/** @return 'large' */
function referredItem(): string
{
    $all = ['name' => 'a', 'size' => 1];
    extract($all, EXTR_REFS);
    $size = 'large';

    return $all['size'];
}

/** @return 'large' */
function prefixed(): string
{
    $all = ['name' => 'a', 'size' => 1];
    extract($all, EXTR_PREFIX_ALL | EXTR_REFS, 'my');
    $my_size = 'large';

    return $all['size'];
}

/** @return 1|'large' */
function writtenItem(): int|string
{
    $all = ['name' => 'a', 'size' => 1];
    extract($all, EXTR_REFS);
    $all['size'] = 'large';

    return $size;
}

/** @return 1 */
function copied(): int
{
    $all = ['name' => 'a', 'size' => 1];
    extract($all);
    $size = 'large';

    return $all['size'];
}

/** @return 1 */
function kept(): int
{
    $size = 2;
    $all = ['name' => 'a', 'size' => 1];
    extract($all, EXTR_SKIP | EXTR_REFS);
    $size = 'large';

    return $all['size'];
}
