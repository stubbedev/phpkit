<?php

namespace CallableArrayReads;

/** @param string|string[]|callable $callable */
function named(array|string|callable|null $callable): void
{
    if (is_array($callable) && isset($callable['value'])) {
        echo intdiv($callable['value'], 3);
    }
}

function parts(callable $callable): void
{
    if (is_array($callable)) {
        var_dump($callable[0], $callable[1]);
    }
}

function part(callable $callable, int $at): mixed
{
    return is_array($callable) ? $callable[$at] : null;
}

function written(callable $callable): mixed
{
    if (!is_array($callable)) {
        return null;
    }
    $callable['value'] = 1;
    return $callable['value'];
}
