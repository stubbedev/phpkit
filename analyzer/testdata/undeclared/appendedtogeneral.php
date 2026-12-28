<?php

namespace Undeclared\AppendedToGeneral;

function perhapsNoIndex(string $text, bool $write)
{
    $items = [];
    if ($write) {
        $items[5] = 1;
    }
    $items['s' . $text] = 2;
    $items[] = 3;
    $result = $items;

    return $result;
}

/** @param array<1|3|'a', int> $items */
function documented(array $items)
{
    $items[] = 2;
    $result = $items;

    return $result;
}

/** @param non-empty-array<1|3, int> $items */
function surelyAnIndex(array $items)
{
    $items[] = 2;
    $result = $items;

    return $result;
}

/** @param array<string, int> $items */
function noIndex(array $items)
{
    $items[] = 2;
    $result = $items;

    return $result;
}
