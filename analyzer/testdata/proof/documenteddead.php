<?php

namespace DocumentedDead;

/** @param int $x */
function afterReturn($x): int
{
    if (is_int($x)) {
        return $x;
    }
    $y = $x->length;
    return strlen($y) + $x;
}

/** @param int $x */
function elseThrows($x): int
{
    if (is_int($x)) {
        return $x;
    } elseif ($x === null) {
        throw new \RuntimeException();
    }
    throw new \LogicException($x->name);
}

/** @param 'a'|'b' $x */
function noReturn(string $x): int
{
    if ($x === 'a') {
        return 1;
    }
    if ($x === 'b') {
        return 2;
    }
}

/** @param 'a'|'b' $x */
function switched(string $x): int
{
    switch ($x) {
        case 'a':
            return 1;
        case 'b':
            return 2;
    }
    return $x->length;
}

/** @return never */
function fail()
{
    throw new \RuntimeException();
}

function calls(?string $x): int
{
    if ($x === null) {
        fail();
    }
    return strlen($x);
}

function nested(bool $b, ?string $s): int
{
    /** @var string $s */
    if ($b) {
        if (is_string($s)) {
            return 1;
        }
        echo $s->foo;
    } else {
        return 2;
    }
    return $s->bar;
}

/** @param int $x */
function looped($x, int $n): int
{
    for ($i = 0; $i < $n; $i++) {
        if (is_int($x)) {
            continue;
        }
        echo $x->foo;
    }
    return 1;
}

// silent from here
function native(int $x): int
{
    if (is_int($x)) {
        return $x;
    }
    return $x->length;
}

/** @param int $x */
function fine($x): int
{
    if (is_int($x)) {
        return $x;
    }
    throw new \InvalidArgumentException(gettype($x));
}

function exits(): never
{
    exit(1);
}

function calls2(?string $x): int
{
    if ($x === null) {
        exits();
    }
    return strlen($x);
}

function straight(string $x): int
{
    fail();
    return $x->length;
}

/**
 * @param int $x
 * @return int|null
 */
function documentedReturn($x)
{
    if (is_int($x)) {
        return $x;
    }
}

$closure = /** @param int $x */ function ($x): int { if (is_int($x)) { return $x; } };
