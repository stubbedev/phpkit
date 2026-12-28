<?php

namespace Undeclared\ClosuresMade;

function setters()
{
    static $set;
    if (null === $set) {
        $set = [
            new \ReflectionProperty(\Error::class, 'line'),
            new \ReflectionProperty(\Exception::class, 'line'),
        ];
        $set[0] = $set[0]->setValue(...);
        $set[1] = $set[1]->setValue(...);
    }
    $first = $set[0];
    return $first;
}

final class Counter
{
    public function next()
    {
        return counted();
    }

    public static function last()
    {
        return counted();
    }
}

function counted()
{
    static $n = 0;
    $n = $n === 0 ? 'x' : 0;
    return $n;
}

function made(bool $again)
{
    static $n = 0;
    if ($again) {
        $n = 'x';
        return $n;
    }
    $n = 1;
    $method = (new Counter())->next(...);
    $static = Counter::last(...);
    $function = counted(...);
    $kept = $n;
    $recursive = made(...);
    $recursive(true);
    $changed = $n;
    return [$kept, $changed];
}

setters();
setters();
made(false);
made(false);
