<?php

namespace App\StaticNullable;

class Counter
{
    public static int $count = 0;
}

/** @param class-string<Counter>|null $maybe */
function fromClassString(?string $maybe): int
{
    return $maybe::$count;
}

function fromObject(?Counter $counter): int
{
    return $counter::$count;
}

/** @param class-string<Counter>|null $maybe */
function resolved(?string $maybe): string
{
    return $maybe::$count;
}
