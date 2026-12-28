<?php

namespace Undeclared\CastObjects;

final class Kept
{
    public $held = 1;
}

function castUndeclared($v)
{
    return (object) $v;
}

function castMixed(mixed $v)
{
    return (object) $v;
}

function castIterable(iterable $v)
{
    return (object) $v;
}

function castCallable(callable $v)
{
    return (object) $v;
}

function castNumber(int|Kept $v)
{
    return (object) $v;
}

function casts()
{
    $kept = castUndeclared(new Kept());
    $wrapped = castUndeclared(1);
    $mixed = castMixed(new Kept());
    $iterable = castIterable(new \ArrayObject([1]));
    $callable = castCallable(static fn () => 1);
    $number = castNumber(new Kept());
}
