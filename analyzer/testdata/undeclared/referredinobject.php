<?php

namespace Undeclared\ReferredInObject;

final class Holder
{
    public int|string|null $held = null;
}

function cloneTakesThePlace()
{
    $holder = new Holder();
    $holder->held = 1;
    $held = &$holder->held;
    $first = $holder;
    $holder = clone $holder;
    $held = 'a';
    $first->held = 3;
    $result = $held;

    return $result;
}

function writtenInClone()
{
    $holder = new Holder();
    $holder->held = 1;
    $held = &$holder->held;
    $copy = clone $holder;
    $copy->held = 'a';
    $result = $held;

    return $result;
}

function newTakesThePlace()
{
    $holder = new Holder();
    $holder->held = 1;
    $held = &$holder->held;
    $first = $holder;
    $holder = new Holder();
    $held = 'a';
    $read = $first->held;
    $first->held = 3;
    $result = [$held, $read, $holder->held];

    return $result;
}

function holderUnset()
{
    $holder = new Holder();
    $holder->held = 1;
    $held = &$holder->held;
    $first = $holder;
    unset($holder);
    $held = 'a';
    $read = $first->held;
    $first->held = 3;
    $result = [$held, $read];

    return $result;
}

function holderSetToNull()
{
    $holder = new Holder();
    $holder->held = 1;
    $held = &$holder->held;
    $first = $holder;
    $holder = null;
    $held = 'a';
    $first->held = 3;
    $result = $held;

    return $result;
}

function notReferredTo()
{
    $holder = new Holder();
    $holder->held = 1;
    $copy = clone $holder;
    $copy->held = 'a';
    $result = [$holder->held, $copy->held];

    return $result;
}
