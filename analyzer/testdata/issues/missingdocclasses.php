<?php

namespace MissingDocClasses;

/** @param Missing $n */
function number(int $n): int
{
    return $n;
}

/** @param Missing|int $n */
function either(int $n): int
{
    return $n;
}

/** @param Missing|null $n */
function optional(?int $n): int
{
    return $n ?? 0;
}

/** @param Missing $o */
function object(object $o): string
{
    return $o::class;
}

/** @param Missing $i */
function interfaced(\Countable $i): int
{
    return count($i);
}

/** @param Missing $i */
function mixedWithInterface(int|\Countable $i): string
{
    return gettype($i);
}

/** @param Missing $m */
function anything(mixed $m): string
{
    return gettype($m);
}

/** @param Missing $u */
function untyped($u): string
{
    return gettype($u);
}

class Fields
{
    /** @var Missing */
    public int $size = 1;

    /** @var Missing */
    public ?object $made = null;
}
