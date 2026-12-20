<?php

namespace Correlation;

function informational(?int $code): int
{
    $info = $code >= 100 && $code < 200;
    if ($info) {
        return $code;
    }
    return 0;
}

function typed(int|string $value): int
{
    $isInt = is_int($value);
    if ($isInt) {
        return $value;
    }
    return strlen($value);
}

/** @param int|array<int>|\Countable $count */
function countable($count): int
{
    if (is_countable($count)) {
        $count = count($count);
    }
    return abs($count);
}

function early(?int $code): int
{
    if ($code >= 1) {
        return $code;
    }
    return 0;
}
