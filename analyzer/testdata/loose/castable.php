<?php

namespace Loose\Castable;

/**
 * @param list<\stdClass> $objects
 * @param list<int|array<int>> $intsOrArrays
 * @param list<object> $plain
 * @param list<string>|null $maybe
 */
function castable(array $objects, array $intsOrArrays, array $plain, ?array $maybe): void
{
    echo implode(',', $objects);
    echo implode(',', $intsOrArrays);
    echo implode(',', $plain);
    echo implode(',', $maybe);
}
