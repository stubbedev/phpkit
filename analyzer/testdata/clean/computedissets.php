<?php

namespace ComputedIssets;

/** @param array<mixed> $sorted */
function sortOnce(array $sorted, string $eventName): int
{
    $sorted[$eventName] = [];
    if (isset($sorted[$eventName])) {
        return 1;
    }
    return 0;
}
