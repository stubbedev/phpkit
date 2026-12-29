<?php

namespace CallableArrays;

class Task
{
    public function run(): int
    {
        return 1;
    }
}

/** @param callable&array<int, mixed> $callable */
function added($callable): int
{
    return count($callable + [5 => 1]);
}

function appended(callable $callable): string
{
    if (!is_array($callable)) {
        return 'other';
    }
    $callable[] = 1;
    return count($callable) === 2 ? 'two' : (is_callable($callable) ? 'called' : 'not called');
}

function pushed(callable $callable): string
{
    if (!is_array($callable)) {
        return 'other';
    }
    array_push($callable, 1);
    return count($callable) === 2 ? 'two' : (is_callable($callable) ? 'called' : 'not called');
}

function popped(callable $callable): string
{
    if (!is_array($callable)) {
        return 'other';
    }
    array_pop($callable);
    return is_callable($callable) ? 'called' : 'not called';
}

function removed(callable $callable): string
{
    if (!is_array($callable)) {
        return 'other';
    }
    unset($callable[0]);
    return is_callable($callable) ? 'called' : 'not called';
}

function overwritten(callable $callable): string
{
    if (!is_array($callable)) {
        return 'other';
    }
    foreach ($callable as &$part) {
        $part = 'none';
    }
    return is_callable($callable) ? 'called' : 'not called';
}

function nested(callable $callable): string
{
    if (!is_array($callable)) {
        return 'other';
    }
    $callable['more']['deep'] = 1;
    return is_callable($callable) ? 'called' : 'not called';
}
