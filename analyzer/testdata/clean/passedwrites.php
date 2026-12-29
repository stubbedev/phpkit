<?php

namespace PassedWrites;

class Counter
{
    public int $n = 0;

    public function raise(): bool
    {
        $this->n = 2;
        return true;
    }

    public function raiseOther(Counter $other): bool
    {
        $other->n = 2;
        return true;
    }
}

function raise(Counter $counter): bool
{
    $counter->n = 2;
    return true;
}

function passOn(Counter $counter): bool
{
    return raise($counter);
}

function callMethod(Counter $counter): bool
{
    return $counter->raise();
}

function byFunction(Counter $counter): bool
{
    $counter->n = 1;
    raise($counter);
    return $counter->n === 1;
}

function throughAnother(Counter $counter): bool
{
    $counter->n = 1;
    passOn($counter);
    return $counter->n === 1;
}

function byItsMethod(Counter $counter): bool
{
    $counter->n = 1;
    callMethod($counter);
    return $counter->n === 1;
}

function byOther(Counter $counter, Counter $other): bool
{
    $counter->n = 1;
    $other->raiseOther($counter);
    return $counter->n === 1;
}

function underAnotherName(Counter $counter): bool
{
    $same = $counter;
    $counter->n = 1;
    raise($same);
    return $counter->n === 1;
}
