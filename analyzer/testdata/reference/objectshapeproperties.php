<?php

namespace ObjectShapeProperties;

final class Magic
{
    public function __get(string $name): mixed
    {
        return $name;
    }

    public function __set(string $name, mixed $value): void
    {
    }
}

final class Declared
{
    public int $a = 1;
}

/** @param object{a?: int} $x */
function readOptional(object $x): int
{
    return $x->a;
}

/** @param object{a?: int} $x */
function writeOptional(object $x): void
{
    $x->a = 1;
}

/** @param object{a: int} $x */
function writeAbsent(object $x): void
{
    $x->b = 1;
}

/** @param object{a: int}|Magic $x */
function besideMagic(object $x): void
{
    $x->a = 1;
}

/** @param object{a: int}|Magic $x */
function absentBesideMagic(object $x): void
{
    $x->b = 1;
}

/** @param object{a?: int}|Declared $x */
function besideDeclared(object $x): int
{
    return $x->a;
}

/** @param object{a?: int} $x */
function tested(object $x): ?int
{
    if (isset($x->a)) {
        return $x->a;
    }
    return $x->a ?? null;
}

/** @param object{a?: int} $x */
function exists(object $x): mixed
{
    return property_exists($x, 'a') ? $x->a : null;
}

/** @param object{a?: int} $x */
function emptied(object $x): bool
{
    unset($x->a);
    return empty($x->a);
}

/** @param object{a: int}|Declared $x */
function present(object $x): int
{
    return $x->a;
}
