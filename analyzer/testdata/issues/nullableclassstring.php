<?php

namespace App\NullableClassString;

final class Widget
{
    public static function make(): int
    {
        return 1;
    }
}

/** @param class-string<Widget>|null $maybe */
function nullable(?string $maybe): int
{
    return $maybe::make();
}

function nullableObject(?Widget $maybe): int
{
    return $maybe::make();
}
