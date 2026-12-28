<?php

namespace Undeclared\ItselfReferred;

final class Holder
{
    public int|string|null $held = null;
    public static int|string|null $shared = null;
}

function variable(bool $write)
{
    $value = 1;
    $other = &$value;
    $value = &$value;
    if ($write) {
        $value = $write;
    }
    $result = [$other, $value];

    return $result;
}

function item()
{
    $items = [1];
    $first = &$items[0];
    $items[0] = &$items[0];
    $first = 'a';
    $result = [$first, $items];

    return $result;
}

function property()
{
    $holder = new Holder();
    $held = &$holder->held;
    $holder->held = &$holder->held;
    $held = 'a';
    $result = $holder->held;

    return $result;
}

function shared()
{
    $shared = &Holder::$shared;
    Holder::$shared = &Holder::$shared;
    $shared = 'a';
    $result = Holder::$shared;

    return $result;
}

function anotherItem()
{
    $items = [1, 2];
    $first = &$items[0];
    $items[0] = &$items[1];
    $first = 'a';
    $result = [$first, $items];

    return $result;
}
