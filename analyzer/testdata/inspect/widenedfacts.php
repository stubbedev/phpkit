<?php

namespace Inspect\WidenedFacts;

/**
 * @param list<string> $names
 * @return list<array{string, string}>
 */
function besideTheFirst(array $names): array
{
    $rows = [];
    $first = null;
    foreach ($names as $name) {
        if ($first === null) {
            $first = $name;
        }
        $rows[] = [$first, $name];
    }

    return $rows;
}

/** @return list<array{string, string}> */
function besideTheFirstOfTen(): array
{
    return besideTheFirst(['a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j']);
}
