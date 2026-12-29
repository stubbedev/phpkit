<?php

namespace ReachedWrites;

class Counter
{
    public int $n = 0;

    public function raise(): bool
    {
        $this->n = 2;
        return true;
    }
}

class Holder
{
    public Counter $held;

    public function __construct(Counter $held)
    {
        $this->held = $held;
    }

    public function raiseHeld(): bool
    {
        $this->held->n = 2;
        return true;
    }
}

/** @param list<Counter> $counters */
function raiseFirst(array $counters): bool
{
    $counters[0]->n = 2;
    return true;
}

/** @param list<Counter> $counters */
function raiseEach(array $counters): bool
{
    foreach ($counters as $counter) {
        $counter->n = 2;
    }
    return true;
}

/** @param list<Counter> $counters */
function callEach(array $counters): bool
{
    foreach ($counters as $counter) {
        $counter->raise();
    }
    return true;
}

/** @param list<Counter> $counters */
function passFirst(array $counters): bool
{
    return raise($counters[0]);
}

function raise(Counter $counter): bool
{
    $counter->n = 2;
    return true;
}

function raiseHeld(Holder $holder): bool
{
    $holder->held->n = 2;
    return true;
}

function raiseNamed(Holder $holder): bool
{
    $held = $holder->held;
    $held->n = 2;
    return true;
}

function passHeld(Holder $holder): bool
{
    return raise($holder->held);
}

function first(Counter $counter): bool
{
    $counter->n = 1;
    raiseFirst([$counter]);
    return $counter->n === 1;
}

function each(Counter $counter): bool
{
    $counter->n = 1;
    $all = [$counter];
    raiseEach($all);
    return $counter->n === 1;
}

function eachCalled(Counter $counter): bool
{
    $counter->n = 1;
    callEach([$counter]);
    return $counter->n === 1;
}

function firstPassed(Counter $counter): bool
{
    $counter->n = 1;
    passFirst([$counter]);
    return $counter->n === 1;
}

function held(Counter $counter, Holder $holder): bool
{
    $holder->held = $counter;
    $counter->n = 1;
    raiseHeld($holder);
    return $counter->n === 1;
}

function heldNamed(Counter $counter, Holder $holder): bool
{
    $holder->held = $counter;
    $counter->n = 1;
    raiseNamed($holder);
    return $counter->n === 1;
}

function heldPassed(Counter $counter, Holder $holder): bool
{
    $holder->held = $counter;
    $counter->n = 1;
    passHeld($holder);
    return $counter->n === 1;
}

function heldMade(Counter $counter): bool
{
    $counter->n = 1;
    raiseHeld(new Holder($counter));
    return $counter->n === 1;
}

function heldByMethod(Counter $counter, Holder $holder): bool
{
    $holder->held = $counter;
    $counter->n = 1;
    $holder->raiseHeld();
    return $counter->n === 1;
}

function mappedUntyped(Counter $counter): bool
{
    $counter->n = 1;
    array_map(function ($given) { $given->raise(); return 1; }, [$counter]);
    return $counter->n === 1;
}

function mappedArrow(Counter $counter): bool
{
    $counter->n = 1;
    array_map(fn($given) => $given->raise(), [$counter]);
    return $counter->n === 1;
}

function mappedNested(Counter $counter): bool
{
    $counter->n = 1;
    array_map(function ($given): void { foreach ($given as $each) { $each->raise(); } }, [[$counter]]);
    return $counter->n === 1;
}

function raiseUntyped($given)
{
    $given->raise();
    return 1;
}

function mappedByName(Counter $counter): bool
{
    $counter->n = 1;
    array_map(raiseUntyped(...), [$counter]);
    return $counter->n === 1;
}
