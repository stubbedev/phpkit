<?php

namespace Undeclared\MaybeArrays;

function mayNotExist(bool $some)
{
    if ($some) {
        $items[-3] = 1;
    }
    $items[] = 'new';

    return $items;
}

function mayNotExistNamed(bool $some)
{
    if ($some) {
        $items['some'] = 1;
    }
    $items['other'] = 2;

    return $items;
}

function groupedByLength(string ...$words)
{
    foreach ($words as $word) {
        $groups[strlen($word)][] = $word;
    }

    return $groups ?? [];
}

function certainlyThere(bool $some)
{
    $items = [];
    if ($some) {
        $items[-3] = 1;
    }
    $items[] = 'new';

    return $items;
}
