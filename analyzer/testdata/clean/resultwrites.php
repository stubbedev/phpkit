<?php

namespace ResultWrites;

class Counter
{
    public int $n = 0;

    public function raise(): bool
    {
        $this->n = 2;
        return true;
    }

    public function itself()
    {
        return $this;
    }
}

class Holder
{
    public Counter $held;

    public function __construct(Counter $held)
    {
        $this->held = $held;
    }

    public function untyped()
    {
        return $this->held;
    }

    public function typed(): Counter
    {
        return $this->held;
    }

    public function same(): static
    {
        return $this;
    }

    public function raiseUntyped(): bool
    {
        return $this->untyped()->raise();
    }

    public function raiseTyped(): bool
    {
        return $this->typed()->raise();
    }

    public function raiseSame(): bool
    {
        return $this->same()->same()->typed()->raise();
    }

    public static function of(Holder $holder)
    {
        return $holder->held;
    }
}

function heldOf(Holder $holder)
{
    return $holder->held;
}

function typedOf(Holder $holder): ?Counter
{
    return $holder->held;
}

/** @return list<Counter> */
function listOf(Holder $holder): array
{
    return [$holder->held];
}

function raiseResult(Holder $holder): bool
{
    return heldOf($holder)->raise();
}

function raiseTypedResult(Holder $holder): bool
{
    return (bool) typedOf($holder)?->raise();
}

function raiseMethodResult(Holder $holder): bool
{
    return $holder->untyped()->raise();
}

function raiseStaticResult(Holder $holder): bool
{
    return Holder::of($holder)->raise();
}

function raiseResultOfResult(Holder $holder): bool
{
    return heldOf($holder)->itself()->raise();
}

function raiseKeptResult(Holder $holder): bool
{
    $held = heldOf($holder);
    return $held->raise();
}

function raiseItemOfResult(Holder $holder): bool
{
    return listOf($holder)[0]->raise();
}

function raisePropertyOfResult(Holder $holder): bool
{
    return $holder->same()->held->raise();
}

function result(Counter $counter): bool
{
    $holder = new Holder($counter);
    $counter->n = 1;
    raiseResult($holder);
    return $counter->n === 1;
}

function typedResult(Counter $counter): bool
{
    $holder = new Holder($counter);
    $counter->n = 1;
    raiseTypedResult($holder);
    return $counter->n === 1;
}

function methodResult(Counter $counter): bool
{
    $holder = new Holder($counter);
    $counter->n = 1;
    raiseMethodResult($holder);
    return $counter->n === 1;
}

function staticResult(Counter $counter): bool
{
    $holder = new Holder($counter);
    $counter->n = 1;
    raiseStaticResult($holder);
    return $counter->n === 1;
}

function resultOfResult(Counter $counter): bool
{
    $holder = new Holder($counter);
    $counter->n = 1;
    raiseResultOfResult($holder);
    return $counter->n === 1;
}

function keptResult(Counter $counter): bool
{
    $holder = new Holder($counter);
    $counter->n = 1;
    raiseKeptResult($holder);
    return $counter->n === 1;
}

function itemOfResult(Counter $counter): bool
{
    $holder = new Holder($counter);
    $counter->n = 1;
    raiseItemOfResult($holder);
    return $counter->n === 1;
}

function propertyOfResult(Counter $counter): bool
{
    $holder = new Holder($counter);
    $counter->n = 1;
    raisePropertyOfResult($holder);
    return $counter->n === 1;
}

function ownUntyped(Counter $counter): bool
{
    $holder = new Holder($counter);
    $counter->n = 1;
    $holder->raiseUntyped();
    return $counter->n === 1;
}

function ownTyped(Counter $counter): bool
{
    $holder = new Holder($counter);
    $counter->n = 1;
    $holder->raiseTyped();
    return $counter->n === 1;
}

function ownSame(Counter $counter): bool
{
    $holder = new Holder($counter);
    $counter->n = 1;
    $holder->raiseSame();
    return $counter->n === 1;
}

function mapped(Counter $counter): bool
{
    $holder = new Holder($counter);
    $counter->n = 1;
    array_map(function (Holder $given): bool { return heldOf($given)->raise(); }, [$holder]);
    return $counter->n === 1;
}
