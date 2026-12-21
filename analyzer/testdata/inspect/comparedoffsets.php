<?php

namespace ComparedOffsets;

/** @param array<string, int> $counts */
function compared(array $counts, int $limit): void
{
    if ($counts['a'] > $limit) {
        $over = $counts;
    }
    $always = $counts;
}

/** @param array<string, int> $counts */
function read(array $counts): void
{
    $read = $counts['a'];
    $maybe = $counts;
}
