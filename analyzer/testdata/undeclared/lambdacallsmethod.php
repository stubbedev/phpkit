<?php

namespace LambdaCallsMethod;

final class Counter
{
    public int|string $n = 5;
    public int|string $kept = 5;

    public function bump(int $by): void
    {
        $this->n = 'x' . $by;
    }

    public function read(): int|string
    {
        return $this->kept;
    }
}

function atOnce(Counter $counter)
{
    $counter->n = 5;
    (function () use ($counter) {
        $counter->bump(1);
    })();
    $result = $counter->n;

    return $result;
}

function arrow(Counter $counter)
{
    $counter->n = 5;
    $bump = fn () => $counter->bump(1);
    $bump();
    $result = $counter->n;

    return $result;
}

function reads(Counter $counter)
{
    $counter->kept = 5;
    $read = fn () => $counter->read();
    $read();
    $result = $counter->kept;

    return $result;
}

class Base
{
    public int|string $n = 5;
}

final class Extended extends Base
{
    public function bump(): void
    {
        $this->n = 'x';
    }
}

final class Magic
{
    public int|string $n = 5;

    public function __call(string $name, array $arguments): mixed
    {
        $this->n = $name;

        return null;
    }
}

final class Owner
{
    public int|string $n = 5;

    public function bump(): void
    {
        $this->n = 'x';
    }

    public function own()
    {
        $me = $this;
        $me->n = 5;
        (fn () => $me->bump())();
        $result = $me->n;

        return $result;
    }
}

function anyObject(object $given)
{
    $given->n = 5;
    (fn () => $given->bump())();
    $result = $given->n;

    return $result;
}

function anything(mixed $given)
{
    $given->n = 5;
    (fn () => $given->bump())();
    $result = $given->n;

    return $result;
}

function untyped($given)
{
    $given->n = 5;
    (fn () => $given->bump())();
    $result = $given->n;

    return $result;
}

function unknownClass(Absent $given)
{
    $given->n = 5;
    (fn () => $given->bump())();
    $result = $given->n;

    return $result;
}

function onlyBelow(Base $given)
{
    $given->n = 5;
    (fn () => $given->bump())();
    $result = $given->n;

    return $result;
}

function magic(Magic $given)
{
    $given->n = 5;
    (fn () => $given->bump())();
    $result = $given->n;

    return $result;
}

/** @template T of Owner
 * @param T $given */
function bounded($given)
{
    $given->n = 5;
    (fn () => $given->bump())();
    $result = $given->n;

    return $result;
}

/** @template T of object
 * @param T $given */
function unbounded(object $given)
{
    $given->n = 5;
    (fn () => $given->bump())();
    $result = $given->n;

    return $result;
}

function oneOfTwo(Owner|Base $given)
{
    $given->n = 5;
    (fn () => $given->bump())();
    $result = $given->n;

    return $result;
}

function namedLater(Owner $given, string $name)
{
    $given->n = 5;
    (fn () => $given->$name())();
    $result = $given->n;

    return $result;
}
