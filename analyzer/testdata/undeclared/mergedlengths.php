<?php

namespace Undeclared\MergedLengths;

/** @param list<int> $given */
function twice(array $given)
{
    if (count($given) > 2) {
        return [];
    }
    $merged = array_merge($given, $given, ['a']);
    $result = [$merged, count($merged)];

    return $result;
}

/** @param list<int> $given */
function withAnyLength(array $given)
{
    $result = array_merge($given, [1]);

    return $result;
}
